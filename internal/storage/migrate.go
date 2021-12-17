package storage

import (
	"context"
	"fmt"
	"os"
	"strings"
)

// ReadMigrationFile loads SQL from migrations directory.
func ReadMigrationFile(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("read migration %s: %w", path, err)
	}
	return string(b), nil
}

// ApplyMigration is a placeholder until pgx repository wires in.
func ApplyMigration(_ context.Context, _ string, sql string) error {
	if sql == "" {
		return fmt.Errorf("empty migration sql")
	}
	return nil
}

// RollbackMigration executes DOWN statements for a migration file.
func RollbackMigration(_ context.Context, path string) error {
	sql, err := ReadMigrationFile(path)
	if err != nil {
		return err
	}
	down := extractDownSQL(sql)
	if down == "" {
		return fmt.Errorf("no down migration in %s", path)
	}
	return ApplyMigration(context.Background(), path, down)
}

func extractDownSQL(sql string) string {
	const marker = "-- +migrate Down"
	idx := strings.Index(sql, marker)
	if idx < 0 {
		return ""
	}
	return strings.TrimSpace(sql[idx+len(marker):])
}
