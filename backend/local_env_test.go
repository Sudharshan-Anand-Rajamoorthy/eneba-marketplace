package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadIGDBEnv(t *testing.T) {
	t.Setenv("IGDB_CLIENT_ID", "existing")
	t.Setenv("IGDB_CLIENT_SECRET", "")
	if err := os.Unsetenv("IGDB_CLIENT_SECRET"); err != nil {
		t.Fatal(err)
	}
	t.Setenv("UNRELATED_SETTING", "original")
	path := filepath.Join(t.TempDir(), ".env")
	content := "# local settings\nIGDB_CLIENT_ID=from-file\nexport IGDB_CLIENT_SECRET='from-file'\nUNRELATED_SETTING=changed\n"
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	if err := loadIGDBEnv(path); err != nil {
		t.Fatal(err)
	}
	if os.Getenv("IGDB_CLIENT_ID") != "existing" || os.Getenv("IGDB_CLIENT_SECRET") != "from-file" || os.Getenv("UNRELATED_SETTING") != "original" {
		t.Fatal("local environment was not loaded with the expected precedence")
	}
	if err := loadIGDBEnv(filepath.Join(t.TempDir(), "missing")); err != nil {
		t.Fatal("missing optional .env should be accepted")
	}
}
