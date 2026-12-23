package main

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"eneba-assignment/backend/db"
)

func TestExcludedPlatformCannotBeBrowsedOrPurchased(t *testing.T) {
	database, err := db.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	result, err := database.Exec(`INSERT INTO products(name,slug,description,platform,region) VALUES('Hidden PS3 Game','hidden-ps3','test','PlayStation 3','Global')`)
	if err != nil {
		t.Fatal(err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}
	result, err = database.Exec(`INSERT INTO offers(product_id,seller_id,price_cents,stock) VALUES(?,1,1000,3)`, id)
	if err != nil {
		t.Fatal(err)
	}
	offerID, err := result.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}
	app := router(database, []byte("test-secret-at-least-32-characters"), "")
	list := httptest.NewRecorder()
	app.ServeHTTP(list, httptest.NewRequest("GET", "/api/products?page_size=100", nil))
	var response struct {
		Items []product `json:"items"`
	}
	if list.Code != 200 || json.Unmarshal(list.Body.Bytes(), &response) != nil {
		t.Fatal("could not read marketplace products")
	}
	for _, p := range response.Items {
		switch p.Platform {
		case "PC", "PlayStation 4", "Xbox One", "Nintendo Switch":
		default:
			t.Fatalf("unexpected visible platform %q", p.Platform)
		}
	}
	for _, path := range []string{"/api/products?q=Hidden%20PS3%20Game", "/api/filters", "/api/home"} {
		w := httptest.NewRecorder()
		app.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 200 || strings.Contains(w.Body.String(), "Hidden PS3 Game") || strings.Contains(w.Body.String(), "PlayStation 3") {
			t.Fatalf("excluded product appeared in %s", path)
		}
	}
	w := httptest.NewRecorder()
	app.ServeHTTP(w, httptest.NewRequest("GET", fmt.Sprintf("/api/products/%d", id), nil))
	if w.Code != 404 {
		t.Fatalf("excluded product detail status: %d", w.Code)
	}
	if _, err := quote(database, []cartLine{{OfferID: offerID, Quantity: 1}}, false); err != errUnavailable {
		t.Fatalf("excluded offer was purchasable: %v", err)
	}
}
