package config

import (
	sharedConfig "github.com/liveevent-platform/shared/config"
)

// Config holds all configuration for the User Service
type Config struct {
	Base *sharedConfig.BaseConfig

	// Database
	MongoDBURI   string
	DatabaseName string

	// JWT Configuration
	JWTSecret     string
	JWTExpiration string

	// Password Configuration
	MinPasswordLength int
}

// Load loads the configuration from environment variables
func Load() *Config {
	sharedConfig.LoadEnv("")

	return &Config{
		Base:              sharedConfig.LoadBaseConfig("user-service"),
		MongoDBURI:        sharedConfig.GetEnv("MONGODB_URI", "mongodb://localhost:27017"),
		DatabaseName:      sharedConfig.GetEnv("DATABASE_NAME", "liveevent_users"),
		JWTSecret:         sharedConfig.GetEnv("JWT_SECRET", "your-secret-key"),
		JWTExpiration:     sharedConfig.GetEnv("JWT_EXPIRATION", "24h"),
		MinPasswordLength: sharedConfig.GetEnvInt("MIN_PASSWORD_LENGTH", 8),
	}
}
