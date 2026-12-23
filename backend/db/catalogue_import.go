package db

import (
	"database/sql"
	_ "embed"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

//go:embed catalogue_seed.json
var catalogueSnapshot []byte

type catalogueOffer struct {
	Seller string `json:"seller"`
	Price  int64  `json:"price_cents"`
	Stock  int    `json:"stock"`
}
type catalogueEntry struct {
	ID        int64            `json:"igdb_id"`
	Name      string           `json:"name"`
	Platform  string           `json:"platform"`
	Summary   string           `json:"summary"`
	CoverID   string           `json:"cover_id"`
	Genres    []string         `json:"genres"`
	Platforms []string         `json:"platforms"`
	Release   int64            `json:"release_date"`
	Reference int64            `json:"reference_price_cents"`
	Offers    []catalogueOffer `json:"offers"`
}

var coverIDPattern = regexp.MustCompile(`^[a-zA-Z0-9]+$`)

// importCatalogue inserts only new products and offers; it never updates existing rows.
// Each import is part of the caller's transaction.
func importCatalogue(tx *sql.Tx, snapshot []byte) error {
	var entries []catalogueEntry
	if err := json.Unmarshal(snapshot, &entries); err != nil {
		return fmt.Errorf("invalid catalogue snapshot: %w", err)
	}
	for _, e := range entries {
		validPlatform := false
		for _, p := range e.Platforms {
			if p == e.Platform || (e.Platform == "PC" && p == "PC (Microsoft Windows)") {
				validPlatform = true
			}
		}
		if e.ID <= 0 || strings.TrimSpace(e.Name) == "" || !validPlatform || !coverIDPattern.MatchString(e.CoverID) || len(e.Genres) == 0 || e.Release <= 0 || e.Reference <= 0 || len(e.Offers) < 2 || len(e.Offers) > 3 {
			continue
		}
		validOffers := map[string]bool{}
		for _, o := range e.Offers {
			if strings.HasPrefix(o.Seller, "Demo Seller ") && o.Price > 0 && o.Price <= e.Reference && o.Stock > 0 {
				validOffers[o.Seller] = true
			}
		}
		if len(validOffers) != len(e.Offers) {
			continue
		}
		var exists int
		if err := tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM products WHERE name = ? COLLATE NOCASE) OR EXISTS(SELECT 1 FROM catalogue_metadata WHERE igdb_id=?)`, e.Name, e.ID).Scan(&exists); err != nil {
			return err
		}
		if exists != 0 {
			continue
		}
		slug := fmt.Sprintf("igdb-%d", e.ID)
		description := e.Summary
		if description == "" {
			description = "Description unavailable."
		}
		image := "https://images.igdb.com/igdb/image/upload/t_cover_big/" + url.PathEscape(e.CoverID) + ".jpg"
		result, err := tx.Exec(`INSERT INTO products(name,slug,description,image_url,platform,region,original_price_cents) VALUES(?,?,?,?,?,'Global',?) ON CONFLICT(slug) DO NOTHING`, e.Name, slug, description, image, e.Platform, e.Reference)
		if err != nil {
			return err
		}
		count, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if count == 0 {
			continue
		}
		id, err := result.LastInsertId()
		if err != nil {
			return err
		}
		genres, err := json.Marshal(e.Genres)
		if err != nil {
			return err
		}
		platforms, err := json.Marshal(e.Platforms)
		if err != nil {
			return err
		}
		if _, err = tx.Exec(`INSERT INTO catalogue_metadata(product_id,igdb_id,genres,platforms,release_date) VALUES(?,?,?,?,?)`, id, e.ID, string(genres), string(platforms), e.Release); err != nil {
			return err
		}
		for _, o := range e.Offers {
			if _, err = tx.Exec(`INSERT INTO sellers(name) VALUES(?) ON CONFLICT(name) DO NOTHING`, o.Seller); err != nil {
				return err
			}
			if _, err = tx.Exec(`INSERT INTO offers(product_id,seller_id,price_cents,stock) SELECT ?,id,?,? FROM sellers WHERE name=?`, id, o.Price, o.Stock, o.Seller); err != nil {
				return err
			}
		}
	}
	return nil
}
