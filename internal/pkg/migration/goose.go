package migration

import (
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

// Migrate runs all pending goose migrations using the pgxpool connection.
func Migrate(pool *pgxpool.Pool) error {
	db := stdlib.OpenDBFromPool(pool)

	if err := db.Ping(); err != nil {
		return fmt.Errorf("migration db ping failed: %w", err)
	}

	goose.SetDialect("postgres")

	if err := goose.Up(db, "sql/migrations/"); err != nil {
		return fmt.Errorf("goose.Up: %w", err)
	}

	slog.Info("goose migrations applied successfully")
	return nil
}
