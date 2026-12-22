package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type igdbClient struct {
	auth       *igdbAuth
	db         *sql.DB
	httpClient *http.Client
	apiURL     string
	mu         sync.Mutex
	last       time.Time
}
type igdbNamed struct {
	Name string `json:"name"`
}
type igdbCover struct {
	ImageID string `json:"image_id"`
}
type igdbGame struct {
	ID               int64       `json:"id"`
	Name             string      `json:"name"`
	Summary          string      `json:"summary"`
	FirstReleaseDate int64       `json:"first_release_date"`
	Cover            *igdbCover  `json:"cover"`
	Genres           []igdbNamed `json:"genres"`
	Platforms        []igdbNamed `json:"platforms"`
}

func newIGDB(database *sql.DB) *igdbClient {
	client := &http.Client{Timeout: 10 * time.Second}
	return &igdbClient{db: database, httpClient: client, apiURL: "https://api.igdb.com/v4", auth: &igdbAuth{clientID: os.Getenv("IGDB_CLIENT_ID"), clientSecret: os.Getenv("IGDB_CLIENT_SECRET"), tokenURL: "https://id.twitch.tv/oauth2/token", httpClient: client}}
}
func (g *igdbClient) request(ctx context.Context, endpoint, query string) ([]byte, bool, error) {
	key := endpoint + ":" + query
	var cached []byte
	var expiry int64
	err := g.db.QueryRowContext(ctx, "SELECT payload, expires_at FROM igdb_cache WHERE cache_key=?", key).Scan(&cached, &expiry)
	if err == nil && time.Now().Unix() < expiry {
		return cached, false, nil
	}
	// Serialize cache misses: this also bounds provider concurrency and request rate.
	g.mu.Lock()
	defer g.mu.Unlock()
	err = g.db.QueryRowContext(ctx, "SELECT payload, expires_at FROM igdb_cache WHERE cache_key=?", key).Scan(&cached, &expiry)
	if err == nil && time.Now().Unix() < expiry {
		return cached, false, nil
	}
	fallback := func(err error) ([]byte, bool, error) {
		if len(cached) > 0 {
			return cached, true, nil
		}
		return nil, false, err
	}
	token, err := g.auth.accessToken(ctx)
	if err != nil {
		return fallback(err)
	}
	if delay := time.Until(g.last.Add(300 * time.Millisecond)); delay > 0 {
		timer := time.NewTimer(delay)
		defer timer.Stop()
		select {
		case <-ctx.Done():
			return fallback(ctx.Err())
		case <-timer.C:
		}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, g.apiURL+"/"+endpoint, strings.NewReader(query))
	if err != nil {
		return fallback(errors.New("IGDB request unavailable"))
	}
	req.Header.Set("Client-ID", g.auth.clientID)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "text/plain")
	g.last = time.Now()
	resp, err := g.httpClient.Do(req)
	if err != nil {
		return fallback(errors.New("IGDB unavailable"))
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized {
		g.auth.mu.Lock()
		g.auth.token = ""
		g.auth.expires = time.Time{}
		g.auth.mu.Unlock()
	}
	if resp.StatusCode != http.StatusOK {
		return fallback(errors.New("IGDB unavailable or rate limited"))
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil || !json.Valid(body) {
		return fallback(errors.New("invalid IGDB response"))
	}
	_, err = g.db.ExecContext(ctx, `INSERT INTO igdb_cache(cache_key,payload,expires_at) VALUES(?,?,?) ON CONFLICT(cache_key) DO UPDATE SET payload=excluded.payload,expires_at=excluded.expires_at`, key, body, time.Now().Add(6*time.Hour).Unix())
	if err != nil {
		return nil, false, err
	}
	return body, false, nil
}

const gameFields = "fields name,summary,first_release_date,cover.image_id,genres.name,platforms.name; "

var safeSearch = regexp.MustCompile(`[\x00-\x1f\\"]`)

func (g *igdbClient) games(c *gin.Context) {
	page, err := numberParam(c, "page", 1, 1, 100)
	if err != nil {
		badRequest(c, err.Error())
		return
	}
	q := strings.TrimSpace(c.Query("q"))
	if len([]rune(q)) > 64 || safeSearch.MatchString(q) {
		badRequest(c, "invalid search")
		return
	}
	mode := c.DefaultQuery("section", "popular")
	now := time.Now().UTC().Truncate(24 * time.Hour).Unix()
	query := gameFields
	conditions := []string{}
	sorting := ""
	if q != "" {
		query += fmt.Sprintf("search %q; ", q)
	} else {
		switch mode {
		case "popular":
			conditions = append(conditions, "rating_count > 20", "cover != null")
			sorting = "sort rating_count desc; "
		case "upcoming":
			conditions = append(conditions, fmt.Sprintf("first_release_date > %d", now), "cover != null")
			sorting = "sort first_release_date asc; "
		case "recent":
			conditions = append(conditions, fmt.Sprintf("first_release_date < %d", now), fmt.Sprintf("first_release_date > %d", now-90*86400), "cover != null")
			sorting = "sort first_release_date desc; "
		default:
			badRequest(c, "invalid section")
			return
		}
	}
	if value := c.Query("genre"); value != "" {
		id, err := strconv.ParseInt(value, 10, 64)
		if err != nil || id < 1 {
			badRequest(c, "invalid genre")
			return
		}
		conditions = append(conditions, fmt.Sprintf("genres = (%d)", id))
	}
	if len(conditions) > 0 {
		query += "where " + strings.Join(conditions, " & ") + "; "
	}
	query += sorting
	query += fmt.Sprintf("limit 21; offset %d;", (page-1)*20)
	data, stale, err := g.request(c.Request.Context(), "games", query)
	if err != nil {
		c.JSON(503, gin.H{"error": "Game catalogue temporarily unavailable"})
		return
	}
	var games []igdbGame
	if json.Unmarshal(data, &games) != nil {
		serverError(c)
		return
	}
	more := len(games) > 20
	if more {
		games = games[:20]
	}
	if games == nil {
		games = []igdbGame{}
	}
	c.JSON(200, gin.H{"items": games, "page": page, "has_more": more, "stale": stale})
}
func (g *igdbClient) details(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id < 1 {
		badRequest(c, "invalid game id")
		return
	}
	data, stale, err := g.request(c.Request.Context(), "games", gameFields+fmt.Sprintf("where id = %d; limit 1;", id))
	if err != nil {
		c.JSON(503, gin.H{"error": "Game catalogue temporarily unavailable"})
		return
	}
	var games []igdbGame
	if json.Unmarshal(data, &games) != nil {
		serverError(c)
		return
	}
	if len(games) == 0 {
		c.JSON(404, gin.H{"error": "game not found"})
		return
	}
	c.JSON(200, gin.H{"game": games[0], "stale": stale})
}

func (g *igdbClient) genres(c *gin.Context) {
	data, stale, err := g.request(c.Request.Context(), "genres", "fields name,slug; sort name asc; limit 100;")
	if err != nil {
		c.JSON(503, gin.H{"error": "Game categories temporarily unavailable"})
		return
	}
	var genres []struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
		Slug string `json:"slug"`
	}
	if json.Unmarshal(data, &genres) != nil {
		serverError(c)
		return
	}
	if genres == nil {
		genres = []struct {
			ID   int64  `json:"id"`
			Name string `json:"name"`
			Slug string `json:"slug"`
		}{}
	}
	c.JSON(200, gin.H{"items": genres, "stale": stale})
}
