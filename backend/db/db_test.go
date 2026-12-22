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
	first.Close()
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	for table, want := range map[string]int{"products": 6, "sellers": 3, "offers": 12, "homepage_blocks": 3, "homepage_block_products": 6} {
		var got int
		if err := second.QueryRow("SELECT COUNT(*) FROM " + table).Scan(&got); err != nil || got != want {
			t.Errorf("%s: got %d, want %d (error %v)", table, got, want, err)
		}
	}
	var stock int
	if err := second.QueryRow("SELECT stock FROM offers WHERE id = 1").Scan(&stock); err != nil || stock != 3 {
		t.Fatalf("stock reset: %d, %v", stock, err)
	}
	if _, err := second.Exec("INSERT INTO offers (product_id,seller_id,price_cents,stock) VALUES (999,1,100,1)"); err == nil {
		t.Fatal("foreign key was not enforced")
	}
}
