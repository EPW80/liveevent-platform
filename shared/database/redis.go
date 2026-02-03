package database

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// RedisClient wraps redis.Client with additional functionality
type RedisClient struct {
	*redis.Client
}

// RedisConfig holds Redis connection configuration
type RedisConfig struct {
	Host         string
	Port         int
	Password     string
	DB           int
	PoolSize     int
	MinIdleConns int
	MaxRetries   int
	DialTimeout  time.Duration
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
}

// NewRedisConnection creates a new Redis connection
func NewRedisConnection(cfg RedisConfig) (*RedisClient, error) {
	client := redis.NewClient(&redis.Options{
		Addr:         fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
		Password:     cfg.Password,
		DB:           cfg.DB,
		PoolSize:     cfg.PoolSize,
		MinIdleConns: cfg.MinIdleConns,
		MaxRetries:   cfg.MaxRetries,
		DialTimeout:  cfg.DialTimeout,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
	})

	// Verify connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to ping Redis: %w", err)
	}

	return &RedisClient{Client: client}, nil
}

// HealthCheck performs a health check on Redis
func (r *RedisClient) HealthCheck(ctx context.Context) error {
	return r.Ping(ctx).Err()
}

// GetStats returns Redis pool statistics
func (r *RedisClient) GetStats() *redis.PoolStats {
	return r.PoolStats()
}

// Cache provides common caching operations
type Cache struct {
	client *RedisClient
	prefix string
}

// NewCache creates a new cache instance
func NewCache(client *RedisClient, prefix string) *Cache {
	return &Cache{
		client: client,
		prefix: prefix,
	}
}

// key returns the prefixed key
func (c *Cache) key(key string) string {
	if c.prefix != "" {
		return c.prefix + ":" + key
	}
	return key
}

// Set stores a value in cache
func (c *Cache) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	return c.client.Set(ctx, c.key(key), value, expiration).Err()
}

// Get retrieves a value from cache
func (c *Cache) Get(ctx context.Context, key string) (string, error) {
	return c.client.Get(ctx, c.key(key)).Result()
}

// GetBytes retrieves a byte slice from cache
func (c *Cache) GetBytes(ctx context.Context, key string) ([]byte, error) {
	return c.client.Get(ctx, c.key(key)).Bytes()
}

// Delete removes a key from cache
func (c *Cache) Delete(ctx context.Context, keys ...string) error {
	prefixedKeys := make([]string, len(keys))
	for i, key := range keys {
		prefixedKeys[i] = c.key(key)
	}
	return c.client.Del(ctx, prefixedKeys...).Err()
}

// Exists checks if a key exists in cache
func (c *Cache) Exists(ctx context.Context, key string) (bool, error) {
	result, err := c.client.Exists(ctx, c.key(key)).Result()
	return result > 0, err
}

// Expire sets an expiration time on a key
func (c *Cache) Expire(ctx context.Context, key string, expiration time.Duration) error {
	return c.client.Expire(ctx, c.key(key), expiration).Err()
}

// TTL returns the time to live for a key
func (c *Cache) TTL(ctx context.Context, key string) (time.Duration, error) {
	return c.client.TTL(ctx, c.key(key)).Result()
}

// Increment increments the integer value of a key
func (c *Cache) Increment(ctx context.Context, key string) (int64, error) {
	return c.client.Incr(ctx, c.key(key)).Result()
}

// IncrementBy increments the integer value of a key by the given amount
func (c *Cache) IncrementBy(ctx context.Context, key string, value int64) (int64, error) {
	return c.client.IncrBy(ctx, c.key(key), value).Result()
}

// Decrement decrements the integer value of a key
func (c *Cache) Decrement(ctx context.Context, key string) (int64, error) {
	return c.client.Decr(ctx, c.key(key)).Result()
}

// DecrementBy decrements the integer value of a key by the given amount
func (c *Cache) DecrementBy(ctx context.Context, key string, value int64) (int64, error) {
	return c.client.DecrBy(ctx, c.key(key), value).Result()
}

// SetNX sets a value only if the key doesn't exist
func (c *Cache) SetNX(ctx context.Context, key string, value interface{}, expiration time.Duration) (bool, error) {
	return c.client.SetNX(ctx, c.key(key), value, expiration).Result()
}

// GetSet sets a value and returns the old value
func (c *Cache) GetSet(ctx context.Context, key string, value interface{}) (string, error) {
	return c.client.GetSet(ctx, c.key(key), value).Result()
}

// MGet retrieves multiple values at once
func (c *Cache) MGet(ctx context.Context, keys ...string) ([]interface{}, error) {
	prefixedKeys := make([]string, len(keys))
	for i, key := range keys {
		prefixedKeys[i] = c.key(key)
	}
	return c.client.MGet(ctx, prefixedKeys...).Result()
}

// MSet sets multiple key-value pairs at once
func (c *Cache) MSet(ctx context.Context, values map[string]interface{}) error {
	prefixedValues := make([]interface{}, 0, len(values)*2)
	for key, value := range values {
		prefixedValues = append(prefixedValues, c.key(key), value)
	}
	return c.client.MSet(ctx, prefixedValues...).Err()
}

// HashSet sets a field in a hash
func (c *Cache) HashSet(ctx context.Context, key, field string, value interface{}) error {
	return c.client.HSet(ctx, c.key(key), field, value).Err()
}

// HashGet gets a field from a hash
func (c *Cache) HashGet(ctx context.Context, key, field string) (string, error) {
	return c.client.HGet(ctx, c.key(key), field).Result()
}

// HashGetAll gets all fields from a hash
func (c *Cache) HashGetAll(ctx context.Context, key string) (map[string]string, error) {
	return c.client.HGetAll(ctx, c.key(key)).Result()
}

// HashDelete deletes fields from a hash
func (c *Cache) HashDelete(ctx context.Context, key string, fields ...string) error {
	return c.client.HDel(ctx, c.key(key), fields...).Err()
}

// HashExists checks if a field exists in a hash
func (c *Cache) HashExists(ctx context.Context, key, field string) (bool, error) {
	return c.client.HExists(ctx, c.key(key), field).Result()
}

// ListPush pushes values to the end of a list
func (c *Cache) ListPush(ctx context.Context, key string, values ...interface{}) error {
	return c.client.RPush(ctx, c.key(key), values...).Err()
}

// ListPop pops a value from the end of a list
func (c *Cache) ListPop(ctx context.Context, key string) (string, error) {
	return c.client.RPop(ctx, c.key(key)).Result()
}

// ListRange gets a range of elements from a list
func (c *Cache) ListRange(ctx context.Context, key string, start, stop int64) ([]string, error) {
	return c.client.LRange(ctx, c.key(key), start, stop).Result()
}

// ListLength gets the length of a list
func (c *Cache) ListLength(ctx context.Context, key string) (int64, error) {
	return c.client.LLen(ctx, c.key(key)).Result()
}

// SetAdd adds members to a set
func (c *Cache) SetAdd(ctx context.Context, key string, members ...interface{}) error {
	return c.client.SAdd(ctx, c.key(key), members...).Err()
}

// SetMembers gets all members of a set
func (c *Cache) SetMembers(ctx context.Context, key string) ([]string, error) {
	return c.client.SMembers(ctx, c.key(key)).Result()
}

// SetIsMember checks if a value is a member of a set
func (c *Cache) SetIsMember(ctx context.Context, key string, member interface{}) (bool, error) {
	return c.client.SIsMember(ctx, c.key(key), member).Result()
}

// SetRemove removes members from a set
func (c *Cache) SetRemove(ctx context.Context, key string, members ...interface{}) error {
	return c.client.SRem(ctx, c.key(key), members...).Err()
}

// SetCard gets the number of members in a set
func (c *Cache) SetCard(ctx context.Context, key string) (int64, error) {
	return c.client.SCard(ctx, c.key(key)).Result()
}

// FlushAll removes all keys with the prefix
func (c *Cache) FlushAll(ctx context.Context) error {
	pattern := c.key("*")
	iter := c.client.Scan(ctx, 0, pattern, 0).Iterator()
	for iter.Next(ctx) {
		if err := c.client.Del(ctx, iter.Val()).Err(); err != nil {
			return err
		}
	}
	return iter.Err()
}
