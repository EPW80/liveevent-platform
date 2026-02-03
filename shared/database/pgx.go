package database

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PgxDB wraps pgxpool.Pool with additional functionality
type PgxDB struct {
	*pgxpool.Pool
}

// PgxConfig holds PostgreSQL connection configuration for pgx
type PgxConfig struct {
	Host            string
	Port            int
	User            string
	Password        string
	Database        string
	SSLMode         string
	MaxConns        int
	MinConns        int
	MaxConnLifetime time.Duration
	MaxConnIdleTime time.Duration
	HealthCheckPeriod time.Duration
}

// NewPgxConnection creates a new PostgreSQL connection pool using pgx
func NewPgxConnection(ctx context.Context, cfg PgxConfig) (*PgxDB, error) {
	// Build connection string
	connString := fmt.Sprintf(
		"postgres://%s:%s@%s:%d/%s?sslmode=%s",
		cfg.User,
		cfg.Password,
		cfg.Host,
		cfg.Port,
		cfg.Database,
		cfg.SSLMode,
	)

	// Parse config
	poolConfig, err := pgxpool.ParseConfig(connString)
	if err != nil {
		return nil, fmt.Errorf("failed to parse pgx config: %w", err)
	}

	// Set pool configuration
	poolConfig.MaxConns = int32(cfg.MaxConns)
	poolConfig.MinConns = int32(cfg.MinConns)
	poolConfig.MaxConnLifetime = cfg.MaxConnLifetime
	poolConfig.MaxConnIdleTime = cfg.MaxConnIdleTime
	poolConfig.HealthCheckPeriod = cfg.HealthCheckPeriod

	// Create connection pool
	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create connection pool: %w", err)
	}

	// Verify connection
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return &PgxDB{Pool: pool}, nil
}

// HealthCheck performs a health check on the database
func (db *PgxDB) HealthCheck(ctx context.Context) error {
	return db.Ping(ctx)
}

// GetStats returns connection pool statistics
func (db *PgxDB) GetStats() *pgxpool.Stat {
	return db.Stat()
}

// WithTransaction executes a function within a transaction
func (db *PgxDB) WithTransaction(ctx context.Context, fn func(pgx.Tx) error) error {
	tx, err := db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}

	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback(ctx)
			panic(p)
		}
	}()

	if err := fn(tx); err != nil {
		if rbErr := tx.Rollback(ctx); rbErr != nil {
			return fmt.Errorf("error: %w, rollback error: %v", err, rbErr)
		}
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// QueryBuilder provides a fluent interface for building queries
type QueryBuilder struct {
	query string
	args  []interface{}
}

// NewQueryBuilder creates a new query builder
func NewQueryBuilder() *QueryBuilder {
	return &QueryBuilder{
		args: make([]interface{}, 0),
	}
}

// Select starts a SELECT query
func (qb *QueryBuilder) Select(columns ...string) *QueryBuilder {
	qb.query = "SELECT "
	for i, col := range columns {
		if i > 0 {
			qb.query += ", "
		}
		qb.query += col
	}
	return qb
}

// From adds a FROM clause
func (qb *QueryBuilder) From(table string) *QueryBuilder {
	qb.query += " FROM " + table
	return qb
}

// Where adds a WHERE clause
func (qb *QueryBuilder) Where(condition string, args ...interface{}) *QueryBuilder {
	if len(args) > 0 {
		qb.query += " WHERE " + condition
		qb.args = append(qb.args, args...)
	}
	return qb
}

// And adds an AND condition
func (qb *QueryBuilder) And(condition string, args ...interface{}) *QueryBuilder {
	qb.query += " AND " + condition
	qb.args = append(qb.args, args...)
	return qb
}

// Or adds an OR condition
func (qb *QueryBuilder) Or(condition string, args ...interface{}) *QueryBuilder {
	qb.query += " OR " + condition
	qb.args = append(qb.args, args...)
	return qb
}

// OrderBy adds an ORDER BY clause
func (qb *QueryBuilder) OrderBy(column string, direction string) *QueryBuilder {
	qb.query += fmt.Sprintf(" ORDER BY %s %s", column, direction)
	return qb
}

// Limit adds a LIMIT clause
func (qb *QueryBuilder) Limit(limit int) *QueryBuilder {
	qb.query += fmt.Sprintf(" LIMIT %d", limit)
	return qb
}

// Offset adds an OFFSET clause
func (qb *QueryBuilder) Offset(offset int) *QueryBuilder {
	qb.query += fmt.Sprintf(" OFFSET %d", offset)
	return qb
}

// Insert starts an INSERT query
func (qb *QueryBuilder) Insert(table string, columns ...string) *QueryBuilder {
	qb.query = fmt.Sprintf("INSERT INTO %s (", table)
	for i, col := range columns {
		if i > 0 {
			qb.query += ", "
		}
		qb.query += col
	}
	qb.query += ") VALUES ("
	for i := range columns {
		if i > 0 {
			qb.query += ", "
		}
		qb.query += fmt.Sprintf("$%d", i+1)
	}
	qb.query += ")"
	return qb
}

// Update starts an UPDATE query
func (qb *QueryBuilder) Update(table string) *QueryBuilder {
	qb.query = "UPDATE " + table
	return qb
}

// Set adds a SET clause
func (qb *QueryBuilder) Set(assignments map[string]interface{}) *QueryBuilder {
	qb.query += " SET "
	i := len(qb.args)
	first := true
	for col, val := range assignments {
		if !first {
			qb.query += ", "
		}
		i++
		qb.query += fmt.Sprintf("%s = $%d", col, i)
		qb.args = append(qb.args, val)
		first = false
	}
	return qb
}

// Delete starts a DELETE query
func (qb *QueryBuilder) Delete(table string) *QueryBuilder {
	qb.query = "DELETE FROM " + table
	return qb
}

// Returning adds a RETURNING clause
func (qb *QueryBuilder) Returning(columns ...string) *QueryBuilder {
	qb.query += " RETURNING "
	for i, col := range columns {
		if i > 0 {
			qb.query += ", "
		}
		qb.query += col
	}
	return qb
}

// Build returns the final query and arguments
func (qb *QueryBuilder) Build() (string, []interface{}) {
	return qb.query, qb.args
}

// Executor interface for executing queries (works with both *pgxpool.Pool and pgx.Tx)
type Executor interface {
	Exec(ctx context.Context, sql string, arguments ...interface{}) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...interface{}) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...interface{}) pgx.Row
}

// Ensure Pool and Tx implement Executor
var _ Executor = (*pgxpool.Pool)(nil)
var _ Executor = (pgx.Tx)(nil)
