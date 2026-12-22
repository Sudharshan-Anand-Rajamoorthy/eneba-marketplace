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
	var count int
	if err = tx.QueryRow("SELECT COUNT(*) FROM products").Scan(&count); err != nil {
		return err
	}
	if count == 0 {
		if _, err = tx.Exec(seed); err != nil {
			return fmt.Errorf("seed database: %w", err)
		}
	}
	return tx.Commit()
}
