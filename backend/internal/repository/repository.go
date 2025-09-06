package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	db "github.com/pratikab/athena/backend/db/sqlc"
)

type Repository struct {
	db      *pgxpool.Pool
	queries *db.Queries
}

func NewRepository(dbPool *pgxpool.Pool) *Repository {
	return &Repository{
		db:      dbPool,
		queries: db.New(dbPool),
	}
}

// Transaction wrapper
func (r *Repository) WithTx(ctx context.Context, fn func(*db.Queries) error) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	qtx := r.queries.WithTx(tx)
	if err := fn(qtx); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

// GetQueries returns the queries instance for direct access
func (r *Repository) GetQueries() *db.Queries {
	return r.queries
}

// GetDB returns the database pool for direct access
func (r *Repository) GetDB() *pgxpool.Pool {
	return r.db
}
