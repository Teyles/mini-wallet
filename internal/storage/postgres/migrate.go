package postgres

import (
	"context"
	"embed"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

func Migrate(ctx context.Context, pool *pgxpool.Pool) error {
	goose.SetBaseFS(migrationsFS)
	goose.SetDialect("postgres")
	db := stdlib.OpenDBFromPool(pool)
	defer db.Close()
	err := goose.UpContext(ctx, db, "migrations")
	if err != nil {
		err = fmt.Errorf("apply migrations: %v", db)
		return err
	}
	return nil
}
