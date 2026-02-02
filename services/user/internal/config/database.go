package config

import (
	"time"

	sharedConfig "github.com/liveevent-platform/shared/config"
	"github.com/liveevent-platform/shared/database"
)

// LoadDatabaseConfig loads PostgreSQL database configuration from environment
func LoadDatabaseConfig() database.PostgresConfig {
	return database.PostgresConfig{
		Host:            sharedConfig.GetEnv("DB_HOST", "localhost"),
		Port:            sharedConfig.GetEnvInt("DB_PORT", 5432),
		User:            sharedConfig.GetEnv("DB_USER", "postgres"),
		Password:        sharedConfig.GetEnv("DB_PASSWORD", "postgres"),
		Database:        sharedConfig.GetEnv("DB_NAME", "liveevent"),
		SSLMode:         sharedConfig.GetEnv("DB_SSLMODE", "disable"),
		MaxOpenConns:    sharedConfig.GetEnvInt("DB_MAX_OPEN_CONNS", 25),
		MaxIdleConns:    sharedConfig.GetEnvInt("DB_MAX_IDLE_CONNS", 5),
		ConnMaxLifetime: time.Duration(sharedConfig.GetEnvInt("DB_CONN_MAX_LIFETIME_MINUTES", 5)) * time.Minute,
		ConnMaxIdleTime: time.Duration(sharedConfig.GetEnvInt("DB_CONN_MAX_IDLE_TIME_MINUTES", 10)) * time.Minute,
	}
}
