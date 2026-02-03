package config

import (
	"time"

	sharedConfig "github.com/liveevent-platform/shared/config"
	"github.com/liveevent-platform/shared/database"
)

// LoadDatabaseConfig loads PostgreSQL database configuration from environment
func LoadDatabaseConfig() database.PgxConfig {
	return database.PgxConfig{
		Host:              sharedConfig.GetEnv("DB_HOST", "localhost"),
		Port:              sharedConfig.GetEnvInt("DB_PORT", 5432),
		User:              sharedConfig.GetEnv("DB_USER", "postgres"),
		Password:          sharedConfig.GetEnv("DB_PASSWORD", "postgres"),
		Database:          sharedConfig.GetEnv("DB_NAME", "liveevent"),
		SSLMode:           sharedConfig.GetEnv("DB_SSLMODE", "disable"),
		MaxConns:          sharedConfig.GetEnvInt("DB_MAX_CONNS", 25),
		MinConns:          sharedConfig.GetEnvInt("DB_MIN_CONNS", 5),
		MaxConnLifetime:   time.Duration(sharedConfig.GetEnvInt("DB_CONN_MAX_LIFETIME_MINUTES", 5)) * time.Minute,
		MaxConnIdleTime:   time.Duration(sharedConfig.GetEnvInt("DB_CONN_MAX_IDLE_TIME_MINUTES", 10)) * time.Minute,
		HealthCheckPeriod: time.Duration(sharedConfig.GetEnvInt("DB_HEALTH_CHECK_PERIOD_SECONDS", 30)) * time.Second,
	}
}
