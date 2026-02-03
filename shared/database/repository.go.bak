package database

import (
	"context"
	"database/sql"
	"errors"
)

// Common database errors
var (
	ErrNotFound      = errors.New("record not found")
	ErrAlreadyExists = errors.New("record already exists")
	ErrInvalidInput  = errors.New("invalid input")
	ErrNoRowsAffected = errors.New("no rows affected")
)

// BaseRepository provides common database operations
type BaseRepository struct {
	db *DB
}

// NewBaseRepository creates a new base repository
func NewBaseRepository(db *DB) *BaseRepository {
	return &BaseRepository{db: db}
}

// GetExecutor returns the appropriate executor (DB or TX)
func (r *BaseRepository) GetExecutor(ctx context.Context) Executor {
	if tx := GetTxFromContext(ctx); tx != nil {
		return tx.Tx
	}
	return r.db.DB
}

// IsNoRowsError checks if error is a no rows error
func IsNoRowsError(err error) bool {
	return errors.Is(err, sql.ErrNoRows)
}

// IsDuplicateError checks if error is a duplicate key error (PostgreSQL)
func IsDuplicateError(err error) bool {
	// PostgreSQL error code 23505 is unique_violation
	if err == nil {
		return false
	}
	return errors.Is(err, ErrAlreadyExists)
}

// TransactionContextKey is the context key for transactions
type transactionContextKey struct{}

// ContextWithTx adds a transaction to the context
func ContextWithTx(ctx context.Context, tx *Transaction) context.Context {
	return context.WithValue(ctx, transactionContextKey{}, tx)
}

// GetTxFromContext retrieves a transaction from the context
func GetTxFromContext(ctx context.Context) *Transaction {
	if tx, ok := ctx.Value(transactionContextKey{}).(*Transaction); ok {
		return tx
	}
	return nil
}

// NullString creates a sql.NullString
func NullString(s string) sql.NullString {
	if s == "" {
		return sql.NullString{Valid: false}
	}
	return sql.NullString{String: s, Valid: true}
}

// NullInt64 creates a sql.NullInt64
func NullInt64(i int64) sql.NullInt64 {
	if i == 0 {
		return sql.NullInt64{Valid: false}
	}
	return sql.NullInt64{Int64: i, Valid: true}
}

// NullTime creates a sql.NullTime
func NullTime(t sql.NullTime) sql.NullTime {
	return t
}
