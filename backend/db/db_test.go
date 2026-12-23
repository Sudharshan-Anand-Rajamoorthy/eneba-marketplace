package db

import (
	"database/sql"
	"path/filepath"
	"testing"
)

func TestGoogleSubjectMigrationPreservesLegacyUsers(t *testing.T) {
	path := filepath.Join(t.TempDir(), "legacy.db")
	legacy, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = legacy.Exec(`CREATE TABLE users (id INTEGER PRIMARY KEY,email TEXT NOT NULL UNIQUE,password_hash TEXT NOT NULL,created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP); INSERT INTO users(id,email,password_hash) VALUES(5,'legacy@example.test','legacy-hash')`); err != nil {
		t.Fatal(err)
	}
	legacy.Close()
	for i := 0; i < 2; i++ {
		database, err := Open(path)
		if err != nil {
			t.Fatal(err)
		}
		var email, hash string
		var sub sql.NullString
		if err = database.QueryRow(`SELECT email,password_hash,google_sub FROM users WHERE id=5`).Scan(&email, &hash, &sub); err != nil || email != "legacy@example.test" || hash != "legacy-hash" || sub.Valid {
			t.Fatalf("legacy user changed: %v", err)
		}
		database.Close()
	}
}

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

func TestPlatformMigrationPreservesRecords(t *testing.T) {
	path := filepath.Join(t.TempDir(), "migration.db")
	database, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := database.Exec(`UPDATE products SET platform='Steam',launcher='' WHERE id=1; INSERT INTO products(name,slug,description,platform,region) VALUES('Old console game','old-console','test','PlayStation 3','Global'); INSERT INTO offers(product_id,seller_id,price_cents,stock) SELECT id,1,1234,7 FROM products WHERE slug='old-console'; INSERT INTO users(id,email,password_hash) VALUES(99,'test@example.invalid','test-hash'); INSERT INTO orders(id,user_id,status,total_cents,idempotency_key,request_fingerprint) VALUES(99,99,'paid',1234,'test-idempotency','test-fingerprint'); INSERT INTO order_items(id,order_id,offer_id,product_name,seller_name,unit_price_cents,quantity) VALUES(99,99,1,'test','test',1234,1); INSERT INTO digital_keys(id,order_item_id,key_value) VALUES(99,99,'test-key')`); err != nil {
		t.Fatal(err)
	}
	database.Close()
	for i := 0; i < 2; i++ {
		database, err = Open(path)
		if err != nil {
			t.Fatal(err)
		}
		var platform, launcher string
		if err = database.QueryRow(`SELECT platform,launcher FROM products WHERE id=1`).Scan(&platform, &launcher); err != nil || platform != "PC" || launcher != "Steam" {
			t.Fatalf("Steam migration failed: %s %s %v", platform, launcher, err)
		}
		var count int
		if err = database.QueryRow(`SELECT COUNT(*) FROM products WHERE platform NOT IN ('PC','PlayStation 4','Xbox One','Nintendo Switch','PlayStation 3')`).Scan(&count); err != nil || count != 0 {
			t.Fatalf("unexpected platform values: %d %v", count, err)
		}
		var price, stock int
		if err = database.QueryRow(`SELECT price_cents,stock FROM offers JOIN products ON products.id=offers.product_id WHERE slug='old-console' AND platform='PlayStation 3'`).Scan(&price, &stock); err != nil || price != 1234 || stock != 7 {
			t.Fatalf("PS3 record changed: %d %d %v", price, stock, err)
		}
		if err = database.QueryRow(`SELECT COUNT(*) FROM users u JOIN orders o ON o.user_id=u.id JOIN order_items i ON i.order_id=o.id JOIN digital_keys k ON k.order_item_id=i.id WHERE u.id=99 AND o.id=99 AND k.key_value='test-key'`).Scan(&count); err != nil || count != 1 {
			t.Fatalf("existing order or key changed: %d %v", count, err)
		}
		database.Close()
	}
}
