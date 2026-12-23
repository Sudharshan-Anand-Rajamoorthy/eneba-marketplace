package main

import (
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	"eneba-assignment/backend/db"
)

func TestWordSearch(t *testing.T) {
	database, err := db.Open(filepath.Join(t.TempDir(), "search.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	for i, name := range []string{"The Witcher 3: Wild Hunt", "Marvel's Spider-Man", "Cyberpunk 2077", "Red Dead Redemption 2", "Portal", "Portal 2", "Wicher"} {
		_, err = database.Exec("INSERT INTO products(name,slug,description,platform,region) VALUES(?,?, 'test','PC','Global')", name, "search-fixture-"+string(rune('a'+i)))
		if err != nil {
			t.Fatal(err)
		}
	}
	app := router(database, []byte("test-secret-at-least-32-characters"), "")
	for _, tc := range []struct{ q, want string }{{"elden rng", "ELDEN RING"}, {"rng", ""}, {"witchr 3", "The Witcher 3: Wild Hunt"}, {"spiderman", "Marvel's Spider-Man"}, {"spider man", "Marvel's Spider-Man"}, {"wicher", "Wicher"}, {"cyberpnk", "Cyberpunk 2077"}, {"red dead 2", "Red Dead Redemption 2"}, {"zzzz", ""}} {
		t.Run(tc.q, func(t *testing.T) {
			w := httptest.NewRecorder()
			app.ServeHTTP(w, httptest.NewRequest("GET", "/api/products?q="+url.QueryEscape(tc.q)+"&page_size=100", nil))
			var body struct {
				Items []product `json:"items"`
			}
			if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &body) != nil {
				t.Fatalf("invalid response %d", w.Code)
			}
			found := false
			for _, p := range body.Items {
				if p.Name == tc.want {
					found = true
				}
			}
			if tc.want == "" {
				if len(body.Items) != 0 {
					t.Fatal("unexpected results")
				}
			} else if !found {
				t.Fatalf("missing %q", tc.want)
			}
		})
	}
	for _, path := range []string{"/api/products?q=portal+2", "/api/products?q=portal+2&platform=PC"} {
		w := httptest.NewRecorder()
		app.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		var body struct {
			Items []product `json:"items"`
		}
		json.Unmarshal(w.Body.Bytes(), &body)
		for _, p := range body.Items {
			if strings.EqualFold(p.Name, "Portal") {
				t.Fatal("Portal matched Portal 2")
			}
		}
	}
	w := httptest.NewRecorder()
	app.ServeHTTP(w, httptest.NewRequest("GET", "/api/products?q=wicher&page_size=100", nil))
	var ranked struct {
		Items []product `json:"items"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &ranked); err != nil || len(ranked.Items) < 2 || ranked.Items[0].Name != "Wicher" {
		t.Fatal("exact result should precede fuzzy matches")
	}
	foundWitcher := false
	for _, p := range ranked.Items {
		if p.Name == "The Witcher 3: Wild Hunt" {
			foundWitcher = true
		}
	}
	if !foundWitcher {
		t.Fatal("wicher should also find the Witcher")
	}
	w = httptest.NewRecorder()
	app.ServeHTTP(w, httptest.NewRequest("GET", "/api/products?q=witchr+3&platform=Xbox+One", nil))
	var filtered struct {
		Items []product `json:"items"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &filtered); err != nil {
		t.Fatal(err)
	}
	if len(filtered.Items) == 0 {
		t.Fatal("expected an Xbox One match")
	}
	for _, p := range filtered.Items {
		if p.Platform != "Xbox One" {
			t.Fatal("platform filter was ignored")
		}
	}
}
