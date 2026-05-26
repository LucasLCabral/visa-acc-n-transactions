package db

import (
	"os"
	"testing"
)

// TestInitDB ensures migrations run and tables exist. Requires Postgres running (see docker-compose.yml).
func TestInitDB(t *testing.T) {
	os.Setenv("DB_HOST", "localhost")
	os.Setenv("DB_PORT", "5432")
	os.Setenv("DB_USER", "visa")
	os.Setenv("DB_PASSWORD", "secret")
	os.Setenv("DB_NAME", "visa")

	dbConn, err := InitDB()
	if err != nil {
		t.Fatalf("InitDB failed: %v", err)
	}
	defer dbConn.Close()

	var exists bool
	err = dbConn.QueryRow("SELECT EXISTS (SELECT 1 FROM information_schema.tables WHERE table_schema='public' AND table_name='accounts')").Scan(&exists)
	if err != nil {
		t.Fatalf("check accounts table: %v", err)
	}
	if !exists {
		t.Fatalf("expected accounts table to exist after migration")
	}
}
