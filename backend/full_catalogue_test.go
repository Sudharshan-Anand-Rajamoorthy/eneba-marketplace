package main

import (
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"eneba-assignment/backend/db"
)

func TestFullCatalogue(t *testing.T) {
	database, err := db.Open(filepath.Join(t.TempDir(), "full.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	app := router(database, []byte("test-only"), "")
	get := func(path string, target any) {
		t.Helper()
		w := httptest.NewRecorder()
		app.ServeHTTP(w, httptest.NewRequest("GET", "/api/"+path, nil))
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), target) != nil {
			t.Fatalf("%s: %s", path, w.Body.String())
		}
	}
	list := func(params string) []product {
		var body struct{ Items []product }
		get("products?page_size=100&"+params, &body)
		return body.Items
	}
	all := list("")
	if len(all) != 42 {
		t.Fatalf("expected full catalogue, got %d", len(all))
	}
	ps4 := list("platform=PlayStation+4")
	if len(ps4) == 0 || len(list("platform=PS4")) != len(ps4) {
		t.Fatal("PS4 filter")
	}
	for _, q := range []string{"PS4", "PlayStation 4", "ps 4", "PlayStation4"} {
		got := list("q=" + url.QueryEscape(q))
		if len(got) != len(ps4) {
			t.Fatalf("%s: %d", q, len(got))
		}
		for _, p := range got {
			if p.Platform != "PlayStation 4" {
				t.Fatal(p.Name)
			}
		}
	}
	for q, want := range map[string]string{
		"Bloodborne PS4": "Bloodborne", "PlayStation 4 Bloodborne": "Bloodborne", "bloodbrne ps4": "Bloodborne",
		"Bloodborne 4": "", "Portal 2": "Portal 2", "Hades 2": "Hades II", "Cyberpunk 2": "",
		"207": "Cyberpunk 2077", "cyberpnk 20": "Cyberpunk 2077", "cyberpunk 77": "Cyberpunk 2077",
	} {
		got := list("q=" + url.QueryEscape(q))
		if (want == "" && len(got) != 0) || (want != "" && (len(got) != 1 || got[0].Name != want)) {
			t.Errorf("%s: %+v", q, got)
		}
	}
	for _, p := range all {
		if p.Genres == "" || p.Genres == "[]" {
			t.Errorf("missing genres: %s", p.Name)
		}
	}
	var facets struct{ Categories []filterOption }
	get("filters", &facets)
	if len(facets.Categories) == 0 || len(list("category=Role-playing")) != 0 {
		t.Fatal("partial category matched or missing facets")
	}
	for _, f := range facets.Categories {
		got := list("category=" + url.QueryEscape(strings.ToLower(f.Value)))
		if len(got) != f.Count {
			t.Errorf("%s got %d want %d", f.Value, len(got), f.Count)
		}
		for _, p := range got {
			var genres []string
			if json.Unmarshal([]byte(p.Genres), &genres) != nil || !slices.Contains(genres, f.Value) {
				t.Errorf("%s lacks %s", p.Name, f.Value)
			}
		}
	}
}
