package database

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ostrovok-hackathon-2025/gofer-kupil-goban/backend/internal/database/sqlc"
)

type Database struct {
	*sqlc.Queries
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Database {
	return &Database{
		pool:    pool,
		Queries: sqlc.New(pool),
	}
}

func (db *Database) ExecTx(ctx context.Context, fn func(*sqlc.Queries) error) error {
	tx, err := db.pool.Begin(ctx)
	if err != nil {
		return err
	}

	q := sqlc.New(tx)

	err = fn(q)
	if err != nil {
		if rbErr := tx.Rollback(ctx); rbErr != nil {
			return fmt.Errorf("tx err: %w, rb err: %w", err, rbErr)
		}
		return err
	}

	return tx.Commit(ctx)
}
