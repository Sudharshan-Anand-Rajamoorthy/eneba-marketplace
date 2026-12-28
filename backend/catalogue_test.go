package main

import (
	"encoding/json"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"eneba-assignment/backend/db"
)

func TestCatalogueEndpoints(t *testing.T) {
	database, err := db.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	// This suite checks the original six-product fixture. Imported products are
	// exercised separately; remove them only from this temporary test database.
	if _, err := database.Exec(`DELETE FROM offers WHERE product_id IN (SELECT id FROM products WHERE slug LIKE 'igdb-%'); DELETE FROM catalogue_metadata; DELETE FROM products WHERE slug LIKE 'igdb-%'`); err != nil {
		t.Fatal(err)
	}
	app := router(database, []byte("test-secret-at-least-32-characters"), "")
	get := func(path string, status int) map[string]json.RawMessage {
		t.Helper()
		response := httptest.NewRecorder()
		app.ServeHTTP(response, httptest.NewRequest("GET", path, nil))
		if response.Code != status {
			t.Fatalf("%s: status %d, want %d: %s", path, response.Code, status, response.Body.String())
		}
		var body map[string]json.RawMessage
		if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		return body
	}
	list := func(path string, want int) []product {
		t.Helper()
		body := get(path, 200)
		var total int
		var items []product
		if err := json.Unmarshal(body["total"], &total); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(body["items"], &items); err != nil {
			t.Fatal(err)
		}
		if total != want {
			t.Fatalf("%s: total %d, want %d", path, total, want)
		}
		return items
	}
	t.Run("listing and pagination", func(t *testing.T) {
		items := list("/api/products?page=2&page_size=2", 6)
		if len(items) != 2 || items[0].Name != "Hades II" {
			t.Fatalf("unexpected page: %+v", items)
		}
		if got := list("/api/products?page=20&page_size=2", 6); len(got) != 0 {
			t.Fatal(got)
		}
	})
	t.Run("filters and sorting", func(t *testing.T) {
		items := list("/api/products?platform=pc&region=global&min_price=800&max_price=2500&sort=price_desc", 2)
		if items[0].Name != "Hades II" || items[1].Name != "Stardew Valley" {
			t.Fatal(items)
		}
		items = list("/api/products?sort=price_asc", 6)
		if items[0].Name != "Hollow Knight" {
			t.Fatal(items)
		}
	})
	t.Run("search", func(t *testing.T) {
		if got := list("/api/products?q=VAL", 1); got[0].Name != "Stardew Valley" {
			t.Fatal(got)
		}
		if got := list("/api/products?q=stardeww", 1); got[0].Name != "Stardew Valley" {
			t.Fatal(got)
		}
		list("/api/products?q=nothingmatches", 0)
	})
	t.Run("search ordering", func(t *testing.T) {
		if _, err := database.Exec("UPDATE products SET name='A Hades Story' WHERE id=2"); err != nil {
			t.Fatal(err)
		}
		defer database.Exec("UPDATE products SET name='Stardew Valley' WHERE id=2")
		for _, suffix := range []string{"", "&sort=relevance"} {
			if got := list("/api/products?q=hades"+suffix, 2); got[0].ID != 1 {
				t.Fatal(got)
			}
		}
		if got := list("/api/products?q=hades&sort=name_asc&page_size=1", 2); got[0].ID != 2 {
			t.Fatal(got)
		}
	})
	t.Run("product and offers", func(t *testing.T) {
		body := get("/api/products/1", 200)
		var p product
		var offers []offer
		if err := json.Unmarshal(body["product"], &p); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(body["offers"], &offers); err != nil {
			t.Fatal(err)
		}
		if p.Name != "Hades II" || p.PriceCents == nil || *p.PriceCents != 2199 || len(offers) != 2 || offers[0].SellerName != "Gameverse" {
			t.Fatalf("%+v %+v", p, offers)
		}
		get("/api/products/999", 404)
	})
	t.Run("homepage from database", func(t *testing.T) {
		if _, err := database.Exec("UPDATE homepage_blocks SET title='Changed in database' WHERE id=2"); err != nil {
			t.Fatal(err)
		}
		if _, err := database.Exec("UPDATE homepage_banner_content SET description='Database banner' WHERE block_id=1; UPDATE homepage_platform_tiles SET label='Database PC' WHERE platform='PC'"); err != nil {
			t.Fatal(err)
		}
		if _, err := database.Exec("UPDATE homepage_promotion SET tagline='Updated'; UPDATE trending_searches SET term='Hades' WHERE position=1"); err != nil {
			t.Fatal(err)
		}
		body := get("/api/home", 200)
		var promo map[string]string
		var terms []string
		if json.Unmarshal(body["promotion"], &promo) != nil || promo["tagline"] != "Updated" || promo["secondary_url"] == "" {
			t.Fatal(promo)
		}
		if json.Unmarshal(get("/api/trending-searches", 200)["items"], &terms) != nil || len(terms) != 6 || terms[0] != "Hades" {
			t.Fatal(terms)
		}
		var blocks []homeBlock
		if err := json.Unmarshal(body["items"], &blocks); err != nil {
			t.Fatal(err)
		}
		if len(blocks) != 3 || blocks[1].Title != "Changed in database" || len(blocks[1].Products) != 3 {
			t.Fatalf("%+v", blocks)
		}
		var tiles []struct {
			Label string `json:"label"`
		}
		if err := json.Unmarshal(body["platforms"], &tiles); err != nil || len(tiles) != 4 || tiles[0].Label != "Database PC" || blocks[0].Description != "Database banner" {
			t.Fatalf("homepage content not read from database: %+v %+v %v", blocks, tiles, err)
		}
	})
	t.Run("invalid requests", func(t *testing.T) {
		for _, path := range []string{"/api/products/abc", "/api/products/0", "/api/products?page=0", "/api/products?page_size=101", "/api/products?min_price=-1", "/api/products?min_price=10&max_price=9", "/api/products?sort=bad"} {
			get(path, 400)
		}
	})
	t.Run("unavailable offers", func(t *testing.T) {
		if _, err := database.Exec("UPDATE offers SET stock=0 WHERE product_id=1"); err != nil {
			t.Fatal(err)
		}
		items := list("/api/products?q=hades", 1)
		if items[0].PriceCents != nil {
			t.Fatal(items)
		}
		list("/api/products?q=hades&sort=price_asc", 0)
	})
}
