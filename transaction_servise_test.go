package main

import (
	"database/sql"
	"path/filepath"
	"testing"
)

func TestTransfaer(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test.db")

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := CreateDBData(db); err != nil {
		t.Fatal(err)
	}
}
