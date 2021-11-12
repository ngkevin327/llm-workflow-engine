package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v4"
)

// Connect opens a pgx connection pool handle.
func Connect(ctx context.Context, dsn string) (*pgx.Conn, error) {
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("pgx connect: %w", err)
	}
	return conn, nil
}
