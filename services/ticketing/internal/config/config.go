package config

import (
	"time"

	sharedConfig "github.com/liveevent-platform/shared/config"
)

// Config holds all configuration for the Ticketing Service
type Config struct {
	Base *sharedConfig.BaseConfig

	// Database
	MongoDBURI   string
	DatabaseName string

	// Redis
	RedisURL      string
	RedisPassword string

	// Service Configuration
	MaxTicketsPerOrder       int
	TicketReservationTimeout time.Duration
}

// Load loads the configuration from environment variables
func Load() *Config {
	sharedConfig.LoadEnv("")

	return &Config{
		Base:                     sharedConfig.LoadBaseConfig("ticketing-service"),
		MongoDBURI:               sharedConfig.GetEnv("MONGODB_URI", "mongodb://localhost:27017"),
		DatabaseName:             sharedConfig.GetEnv("DATABASE_NAME", "liveevent_ticketing"),
		RedisURL:                 sharedConfig.GetEnv("REDIS_URL", "redis://localhost:6379"),
		RedisPassword:            sharedConfig.GetEnv("REDIS_PASSWORD", ""),
		MaxTicketsPerOrder:       sharedConfig.GetEnvInt("MAX_TICKETS_PER_ORDER", 10),
		TicketReservationTimeout: 15 * time.Minute,
	}
}
