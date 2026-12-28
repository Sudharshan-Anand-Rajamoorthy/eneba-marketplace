package db

import (
	"database/sql"
	"fmt"
	_ "modernc.org/sqlite"
)

// Open initializes one SQLite connection, ensuring foreign keys apply to every query.
func Open(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if _, err = db.Exec("PRAGMA foreign_keys = ON"); err != nil {
		db.Close()
		return nil, err
	}
	if err = initialize(db); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func initialize(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	_, err = tx.Exec(schema)
	if err != nil {
		return fmt.Errorf("initialize schema: %w", err)
	}
	userRows, err := tx.Query("PRAGMA table_info(users)")
	if err != nil {
		return err
	}
	hasGoogleSub := false
	for userRows.Next() {
		var cid, notnull, pk int
		var name, typ string
		var defaultValue any
		if err = userRows.Scan(&cid, &name, &typ, &notnull, &defaultValue, &pk); err != nil {
			userRows.Close()
			return err
		}
		if name == "google_sub" {
			hasGoogleSub = true
		}
	}
	if err = userRows.Err(); err != nil {
		userRows.Close()
		return err
	}
	userRows.Close()
	if !hasGoogleSub {
		if _, err = tx.Exec("ALTER TABLE users ADD COLUMN google_sub TEXT"); err != nil {
			return err
		}
	}
	if _, err = tx.Exec("CREATE UNIQUE INDEX IF NOT EXISTS users_google_sub_unique ON users(google_sub) WHERE google_sub IS NOT NULL"); err != nil {
		return err
	}
	// Add the optional reference price to databases created before discounts were introduced.
	rows, err := tx.Query("PRAGMA table_info(products)")
	if err != nil {
		return err
	}
	hasOriginal := false
	hasLauncher := false
	for rows.Next() {
		var cid, notnull, pk int
		var name, typ string
		var defaultValue any
		if err := rows.Scan(&cid, &name, &typ, &notnull, &defaultValue, &pk); err != nil {
			rows.Close()
			return err
		}
		if name == "launcher" {
			hasLauncher = true
		}
		if name == "original_price_cents" {
			hasOriginal = true
		}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()
	if !hasOriginal {
		if _, err = tx.Exec("ALTER TABLE products ADD COLUMN original_price_cents INTEGER"); err != nil {
			return err
		}
	}
	if !hasLauncher {
		if _, err = tx.Exec("ALTER TABLE products ADD COLUMN launcher TEXT NOT NULL DEFAULT ''"); err != nil {
			return err
		}
	}
	var count int
	if err = tx.QueryRow("SELECT COUNT(*) FROM products").Scan(&count); err != nil {
		return err
	}
	if count == 0 {
		if _, err = tx.Exec(seed); err != nil {
			return fmt.Errorf("seed database: %w", err)
		}
	}
	// Genre sources and label mappings are documented in CATALOGUE_QA_REPORT.md.
	if _, err = tx.Exec(`INSERT OR IGNORE INTO original_genres(slug,genres) VALUES
 ('hades-ii','["Action","Indie","Role-playing (RPG)"]'),
 ('stardew-valley','["Indie","Role-playing (RPG)","Simulator"]'),
 ('hollow-knight','["Action","Adventure","Indie"]'),
 ('minecraft-java-bedrock','["Sandbox"]'),
 ('elden-ring','["Action","Role-playing (RPG)"]'),
 ('forza-horizon-5','["Action","Adventure","Racing","Simulator","Sports"]')`); err != nil {
		return err
	}
	// Seed homepage copy separately so existing databases receive it without
	// modifying their homepage blocks or overwriting edited content.
	if _, err = tx.Exec(`INSERT OR IGNORE INTO homepage_banner_content(block_id,description)
 SELECT id,'Compare simulated seller offers across PC, PlayStation, Xbox and Nintendo Switch with instant demonstration key delivery.' FROM homepage_blocks WHERE id=1 AND type='banner';
 INSERT OR IGNORE INTO homepage_promotion(id,tagline,primary_label,secondary_label,secondary_url)
 VALUES (1,'Discover more for less','Explore store →','Best value offers','/store?sort=price_asc');
 INSERT OR IGNORE INTO trending_searches(position,term) VALUES
 (1,'The Witcher 3'),(2,'Bloodborne'),(3,'Baldur''s Gate III'),(4,'Cyberpunk 2077'),(5,'Red Dead Redemption 2'),(6,'Minecraft');
 INSERT OR IGNORE INTO homepage_platform_tiles(platform,label,description,position) VALUES
 ('PC','PC Games','Windows digital keys',1),('PlayStation 4','PlayStation','PS4 favourites',2),
 ('Xbox One','Xbox','Xbox One classics',3),('Nintendo Switch','Nintendo Switch','Portable adventures',4)`); err != nil {
		return err
	}
	// Reference prices are demonstration data, independent of seller offer prices.
	if _, err = tx.Exec(`UPDATE products SET original_price_cents = CASE slug
 WHEN 'hades-ii' THEN 2999 WHEN 'stardew-valley' THEN 1499 WHEN 'hollow-knight' THEN 1499
 WHEN 'minecraft-java-bedrock' THEN 2999 WHEN 'elden-ring' THEN 5999 WHEN 'forza-horizon-5' THEN 5999 END
 WHERE original_price_cents IS NULL AND slug IN ('hades-ii','stardew-valley','hollow-knight','minecraft-java-bedrock','elden-ring','forza-horizon-5')`); err != nil {
		return err
	}
	if _, err = tx.Exec(`UPDATE products SET launcher=CASE WHEN lower(trim(platform))='steam' AND launcher='' THEN 'Steam' ELSE launcher END, platform=CASE lower(trim(platform)) WHEN 'steam' THEN 'PC' WHEN 'pc (microsoft windows)' THEN 'PC' WHEN 'xbox' THEN 'Xbox One' ELSE platform END WHERE lower(trim(platform)) IN ('steam','pc (microsoft windows)','xbox')`); err != nil {
		return err
	}
	if err = importCatalogue(tx, catalogueSnapshot); err != nil {
		return fmt.Errorf("import catalogue: %w", err)
	}
	return tx.Commit()
}
