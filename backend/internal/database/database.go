package database

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ostrovok-hackathon-2025/gofer-kupil-goban/backend/internal/database/sqlc"
)

type Database interface {
	sqlc.Querier
	ExecTx(ctx context.Context, fn func(sqlc.Querier) error) error
}

var _ Database = (*PGDatabase)(nil)

type PGDatabase struct {
	*sqlc.Queries
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *PGDatabase {
	return &PGDatabase{
		pool:    pool,
		Queries: sqlc.New(pool),
	}
}

func (db *PGDatabase) ExecTx(ctx context.Context, fn func(sqlc.Querier) error) error {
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
