package config

import (
	"time"

	sharedConfig "github.com/liveevent-platform/shared/config"
)

// Config holds all configuration for the Analytics Service
type Config struct {
	Base *sharedConfig.BaseConfig

	// Database
	MongoDBURI   string
	DatabaseName string

	// InfluxDB (Time Series)
	InfluxDBURL    string
	InfluxDBToken  string
	InfluxDBOrg    string
	InfluxDBBucket string

	// Redis
	RedisURL string

	// Analytics Configuration
	AggregationInterval time.Duration
	DataRetentionDays   int
}

// Load loads the configuration from environment variables
func Load() *Config {
	sharedConfig.LoadEnv("")

	return &Config{
		Base:                sharedConfig.LoadBaseConfig("analytics-service"),
		MongoDBURI:          sharedConfig.GetEnv("MONGODB_URI", "mongodb://localhost:27017"),
		DatabaseName:        sharedConfig.GetEnv("DATABASE_NAME", "liveevent_analytics"),
		InfluxDBURL:         sharedConfig.GetEnv("INFLUXDB_URL", "http://localhost:8086"),
		InfluxDBToken:       sharedConfig.GetEnv("INFLUXDB_TOKEN", ""),
		InfluxDBOrg:         sharedConfig.GetEnv("INFLUXDB_ORG", "liveevent"),
		InfluxDBBucket:      sharedConfig.GetEnv("INFLUXDB_BUCKET", "analytics"),
		RedisURL:            sharedConfig.GetEnv("REDIS_URL", "redis://localhost:6379"),
		AggregationInterval: 5 * time.Minute,
		DataRetentionDays:   sharedConfig.GetEnvInt("DATA_RETENTION_DAYS", 90),
	}
}
