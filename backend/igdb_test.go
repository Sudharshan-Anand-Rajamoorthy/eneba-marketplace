package main

import (
	"context"
	"eneba-assignment/backend/db"
	"fmt"
	"github.com/gin-gonic/gin"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestIGDBCatalogueCacheAndFallback(t *testing.T) {
	database, err := db.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	calls := 0
	fail := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/token" {
			fmt.Fprint(w, `{"access_token":"test","expires_in":3600,"token_type":"bearer"}`)
			return
		}
		calls++
		if fail {
			w.WriteHeader(429)
			return
		}
		if r.Header.Get("Client-ID") != "id" || r.Header.Get("Authorization") != "Bearer test" {
			t.Error("missing authentication")
		}
		fmt.Fprint(w, `[{"id":42,"name":"Example","cover":{"image_id":"cover"},"genres":[{"name":"Action"}],"platforms":[{"name":"PC"}]}]`)
	}))
	defer server.Close()
	client := &igdbClient{db: database, httpClient: server.Client(), apiURL: server.URL, auth: &igdbAuth{clientID: "id", clientSecret: "secret", tokenURL: server.URL + "/token", httpClient: server.Client()}}
	body, stale, err := client.request(context.Background(), "games", "test")
	if err != nil || stale || len(body) == 0 {
		t.Fatal(err)
	}
	_, _, err = client.request(context.Background(), "games", "test")
	if err != nil || calls != 1 {
		t.Fatal(err, calls)
	}
	_, err = database.Exec("UPDATE igdb_cache SET expires_at=?", time.Now().Add(-time.Hour).Unix())
	if err != nil {
		t.Fatal(err)
	}
	fail = true
	_, stale, err = client.request(context.Background(), "games", "test")
	if err != nil || !stale || calls != 2 {
		t.Fatal(err, stale, calls)
	}
}
func TestIGDBHandlers(t *testing.T) {
	database, err := db.Open(filepath.Join(t.TempDir(), "api.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/token" {
			fmt.Fprint(w, `{"access_token":"test","expires_in":3600,"token_type":"bearer"}`)
			return
		}
		fmt.Fprint(w, `[{"id":42,"name":"Example","summary":"Description","first_release_date":1700000000,"cover":{"image_id":"cover"},"genres":[{"name":"Action"}],"platforms":[{"name":"PC"}]}]`)
	}))
	defer provider.Close()
	client := &igdbClient{db: database, httpClient: provider.Client(), apiURL: provider.URL, auth: &igdbAuth{clientID: "id", clientSecret: "secret", tokenURL: provider.URL + "/token", httpClient: provider.Client()}}
	app := gin.New()
	app.GET("/games", client.games)
	app.GET("/games/:id", client.details)
	for _, path := range []string{"/games?q=example&page=2", "/games?section=upcoming", "/games?section=recent", "/games/42"} {
		resp := httptest.NewRecorder()
		app.ServeHTTP(resp, httptest.NewRequest("GET", path, nil))
		if resp.Code != 200 || !strings.Contains(resp.Body.String(), "Example") {
			t.Fatalf("%s: %d %s", path, resp.Code, resp.Body.String())
		}
	}
	for _, path := range []string{"/games?page=0", "/games?section=wrong", "/games/invalid"} {
		resp := httptest.NewRecorder()
		app.ServeHTTP(resp, httptest.NewRequest("GET", path, nil))
		if resp.Code != 400 {
			t.Fatalf("%s: %d", path, resp.Code)
		}
	}
}
func TestIGDBUnavailablePreservesMarketplace(t *testing.T) {
	t.Setenv("IGDB_CLIENT_ID", "")
	t.Setenv("IGDB_CLIENT_SECRET", "")
	database, err := db.Open(filepath.Join(t.TempDir(), "fallback.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	app := router(database, []byte("test-secret-at-least-32-characters"), "")
	for _, check := range []struct {
		path   string
		status int
	}{{"/api/games?q=example", 503}, {"/api/products", 200}, {"/api/home", 200}, {"/api/products/1", 200}} {
		response := httptest.NewRecorder()
		app.ServeHTTP(response, httptest.NewRequest("GET", check.path, nil))
		if response.Code != check.status {
			t.Fatalf("%s: %d %s", check.path, response.Code, response.Body.String())
		}
	}
}
