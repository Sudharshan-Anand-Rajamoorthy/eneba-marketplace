package db

import (
	"path/filepath"
	"testing"
)

func TestInitializationIsRepeatableAndKeepsData(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.db")
	first, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = first.Exec("UPDATE offers SET stock = 3 WHERE id = 1"); err != nil {
		t.Fatal(err)
	}
	if _, err = first.Exec("UPDATE offers SET stock = 2 WHERE id = (SELECT MIN(id) FROM offers WHERE product_id IN (SELECT product_id FROM catalogue_metadata))"); err != nil {
		t.Fatal(err)
	}
	var importedPrice int
	if err = first.QueryRow("SELECT price_cents FROM offers WHERE product_id IN (SELECT product_id FROM catalogue_metadata) ORDER BY id LIMIT 1").Scan(&importedPrice); err != nil {
		t.Fatal(err)
	}
	first.Close()
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	for table, want := range map[string]int{"products": 42, "sellers": 6, "offers": 84, "homepage_blocks": 3, "homepage_block_products": 6} {
		var got int
		if err := second.QueryRow("SELECT COUNT(*) FROM " + table).Scan(&got); err != nil || got != want {
			t.Errorf("%s: got %d, want %d (error %v)", table, got, want, err)
		}
	}
	var stock int
	if err := second.QueryRow("SELECT stock FROM offers WHERE id = 1").Scan(&stock); err != nil || stock != 3 {
		t.Fatalf("stock reset: %d, %v", stock, err)
	}
	var price int
	if err := second.QueryRow("SELECT price_cents,stock FROM offers WHERE product_id IN (SELECT product_id FROM catalogue_metadata) ORDER BY id LIMIT 1").Scan(&price, &stock); err != nil || price != importedPrice || stock != 2 {
		t.Fatalf("imported offer changed across restart")
	}
	var missing int
	if err := second.QueryRow(`SELECT COUNT(*) FROM catalogue_metadata m WHERE (SELECT COUNT(*) FROM offers WHERE product_id=m.product_id) != 2`).Scan(&missing); err != nil || missing != 0 {
		t.Fatalf("invalid imported offer count: %d", missing)
	}
	if _, err := second.Exec("INSERT INTO offers (product_id,seller_id,price_cents,stock) VALUES (999,1,100,1)"); err == nil {
		t.Fatal("foreign key was not enforced")
	}
}

func TestCatalogueRejectsInvalidMetadata(t *testing.T) {
	database, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	var before, after int
	if err := database.QueryRow("SELECT COUNT(*) FROM products").Scan(&before); err != nil {
		t.Fatal(err)
	}
	tx, err := database.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if err := importCatalogue(tx, []byte(`[{"igdb_id":987654321,"name":"Invalid cover","platform":"PC","platforms":["PC"],"cover_id":"../bad","genres":["Adventure"],"release_date":1,"reference_price_cents":1000,"offers":[{"seller":"Demo Seller 1","price_cents":500,"stock":1},{"seller":"Demo Seller 2","price_cents":600,"stock":1}]}]`)); err != nil {
		t.Fatal(err)
	}
	if err := tx.QueryRow("SELECT COUNT(*) FROM products").Scan(&after); err != nil || after != before {
		t.Fatalf("invalid entry was imported")
	}
	if err := importCatalogue(tx, []byte(`{`)); err == nil {
		t.Fatal("malformed snapshot accepted")
	}
}
