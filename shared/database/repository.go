package database

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrNotFound is returned when a record is not found
var ErrNotFound = errors.New("record not found")

// ErrNoRowsAffected is returned when an update/delete affects no rows
var ErrNoRowsAffected = errors.New("no rows affected")

// DB wraps pgxpool.Pool to provide a unified database interface
type DB struct {
	*pgxpool.Pool
}

// NewDB creates a new DB wrapper from a PgxDB instance
func NewDB(pgxDB *PgxDB) *DB {
	return &DB{Pool: pgxDB.Pool}
}

// NewDBFromPool creates a new DB wrapper from a pgxpool.Pool
func NewDBFromPool(pool *pgxpool.Pool) *DB {
	return &DB{Pool: pool}
}

// SQLExecutor provides a database/sql-like interface for pgx
// This allows repositories to use familiar QueryRowContext, QueryContext, ExecContext patterns
type SQLExecutor interface {
	QueryRowContext(ctx context.Context, query string, args ...interface{}) *Row
	QueryContext(ctx context.Context, query string, args ...interface{}) (*Rows, error)
	ExecContext(ctx context.Context, query string, args ...interface{}) (sql.Result, error)
}

// Row wraps pgx.Row to provide Scan functionality
type Row struct {
	row pgx.Row
}

// Scan wraps pgx.Row.Scan
func (r *Row) Scan(dest ...interface{}) error {
	return r.row.Scan(dest...)
}

// Rows wraps pgx.Rows to provide iteration functionality
type Rows struct {
	rows pgx.Rows
}

// Next advances to the next row
func (r *Rows) Next() bool {
	return r.rows.Next()
}

// Scan reads the current row
func (r *Rows) Scan(dest ...interface{}) error {
	return r.rows.Scan(dest...)
}

// Close closes the rows
func (r *Rows) Close() error {
	r.rows.Close()
	return nil
}

// Err returns any error that occurred during iteration
func (r *Rows) Err() error {
	return r.rows.Err()
}

// PoolExecutor wraps pgxpool.Pool to implement SQLExecutor
type PoolExecutor struct {
	pool *pgxpool.Pool
}

// QueryRowContext executes a query that returns a single row
func (e *PoolExecutor) QueryRowContext(ctx context.Context, query string, args ...interface{}) *Row {
	return &Row{row: e.pool.QueryRow(ctx, query, args...)}
}

// QueryContext executes a query that returns multiple rows
func (e *PoolExecutor) QueryContext(ctx context.Context, query string, args ...interface{}) (*Rows, error) {
	rows, err := e.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	return &Rows{rows: rows}, nil
}

// ExecContext executes a query that doesn't return rows
func (e *PoolExecutor) ExecContext(ctx context.Context, query string, args ...interface{}) (sql.Result, error) {
	tag, err := e.pool.Exec(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	return &commandTag{tag: tag}, nil
}

// TxExecutor wraps pgx.Tx to implement SQLExecutor
type TxExecutor struct {
	tx pgx.Tx
}

// QueryRowContext executes a query that returns a single row within a transaction
func (e *TxExecutor) QueryRowContext(ctx context.Context, query string, args ...interface{}) *Row {
	return &Row{row: e.tx.QueryRow(ctx, query, args...)}
}

// QueryContext executes a query that returns multiple rows within a transaction
func (e *TxExecutor) QueryContext(ctx context.Context, query string, args ...interface{}) (*Rows, error) {
	rows, err := e.tx.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	return &Rows{rows: rows}, nil
}

// ExecContext executes a query that doesn't return rows within a transaction
func (e *TxExecutor) ExecContext(ctx context.Context, query string, args ...interface{}) (sql.Result, error) {
	tag, err := e.tx.Exec(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	return &commandTag{tag: tag}, nil
}

// commandTag wraps pgconn.CommandTag to implement sql.Result
type commandTag struct {
	tag pgconn.CommandTag
}

func (c *commandTag) LastInsertId() (int64, error) {
	return 0, errors.New("LastInsertId is not supported by PostgreSQL")
}

func (c *commandTag) RowsAffected() (int64, error) {
	return c.tag.RowsAffected(), nil
}

// Context key for transaction
type txKey struct{}

// BaseRepository provides common repository functionality
type BaseRepository struct {
	db *DB
}

// NewBaseRepository creates a new BaseRepository
func NewBaseRepository(db *DB) *BaseRepository {
	return &BaseRepository{db: db}
}

// GetExecutor returns the appropriate executor (transaction or pool)
func (r *BaseRepository) GetExecutor(ctx context.Context) SQLExecutor {
	if tx, ok := ctx.Value(txKey{}).(pgx.Tx); ok {
		return &TxExecutor{tx: tx}
	}
	return &PoolExecutor{pool: r.db.Pool}
}

// GetDB returns the underlying database connection
func (r *BaseRepository) GetDB() *DB {
	return r.db
}

// WithTransaction executes a function within a transaction
func (r *BaseRepository) WithTransaction(ctx context.Context, fn func(context.Context) error) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}

	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback(ctx)
			panic(p)
		}
	}()

	// Add transaction to context
	txCtx := context.WithValue(ctx, txKey{}, tx)

	if err := fn(txCtx); err != nil {
		if rbErr := tx.Rollback(ctx); rbErr != nil {
			return errors.Join(err, rbErr)
		}
		return err
	}

	return tx.Commit(ctx)
}

// IsNoRowsError checks if an error is a "no rows" error
func IsNoRowsError(err error) bool {
	return errors.Is(err, pgx.ErrNoRows) || errors.Is(err, sql.ErrNoRows)
}

// NullString converts a string to sql.NullString
// Empty strings are treated as NULL
func NullString(s string) sql.NullString {
	if s == "" {
		return sql.NullString{Valid: false}
	}
	return sql.NullString{String: s, Valid: true}
}

// NullInt64 converts an int64 to sql.NullInt64
// Zero values are treated as NULL
func NullInt64(i int64) sql.NullInt64 {
	if i == 0 {
		return sql.NullInt64{Valid: false}
	}
	return sql.NullInt64{Int64: i, Valid: true}
}

// NullFloat64 converts a float64 to sql.NullFloat64
// Zero values are treated as NULL
func NullFloat64(f float64) sql.NullFloat64 {
	if f == 0 {
		return sql.NullFloat64{Valid: false}
	}
	return sql.NullFloat64{Float64: f, Valid: true}
}
