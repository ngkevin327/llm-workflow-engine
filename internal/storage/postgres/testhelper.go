package postgres

import (
	"os"
	"testing"
)

// SkipIfNoPostgres skips integration tests when DATABASE_URL unset.
func SkipIfNoPostgres(t *testing.T) string {
	t.Helper()
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Skip("DATABASE_URL not set")
	}
	return dsn
}
