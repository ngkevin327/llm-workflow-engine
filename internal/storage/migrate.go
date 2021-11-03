package storage

import (
	"context"
	"fmt"
	"os"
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
