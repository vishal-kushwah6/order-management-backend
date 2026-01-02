package database

import (
	"context"
	"database/sql"

	"github.com/jmoiron/sqlx"
)

type DBTX interface {
	// ExecContext is for INSERT, UPDATE, DELETE without returning rows
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)

	// QueryRowxContext is like QueryRowContext but returns *sqlx.Row
	QueryRowxContext(ctx context.Context, query string, args ...any) *sqlx.Row

	// GetContext loads a single row into a struct
	GetContext(ctx context.Context, dest any, query string, args ...any) error

	// SelectContext loads multiple rows into a slice
	SelectContext(ctx context.Context, dest any, query string, args ...any) error
}

type Postgres struct {
	DB *sqlx.DB
}

func NewPostgres(db *sqlx.DB) *Postgres {
	return &Postgres{DB: db}
}

// For NON-transaction queries
func (p *Postgres) DBTX() DBTX {
	return p.DB
}

// Transaction wrapper
func (p *Postgres) WithTx(
	ctx context.Context,
	fn func(tx DBTX) error,
) error {
	tx, err := p.DB.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}

	if err := fn(tx); err != nil {
		_ = tx.Rollback()
		return err
	}

	return tx.Commit()
}
