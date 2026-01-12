package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/yourusername/ambient-orb-api/internal/models"
)

const (
	cacheTTL     = 24 * time.Hour
	keyPrefix    = "sentiment"
	redisTimeout = 5 * time.Second
)

// Cache handles Redis operations for sentiment caching
type Cache struct {
	client *redis.Client
}

// NewCache creates a new Redis cache client
func NewCache(addr string, password string, db int) (*Cache, error) {
	client := redis.NewClient(&redis.Options{
		Addr:         addr,
		Password:     password,
		DB:           db,
		DialTimeout:  redisTimeout,
		ReadTimeout:  redisTimeout,
		WriteTimeout: redisTimeout,
	})

	// Test connection
	ctx, cancel := context.WithTimeout(context.Background(), redisTimeout)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to redis: %w", err)
	}

	return &Cache{client: client}, nil
}

// buildCacheKey creates a cache key from keyword and date
func buildCacheKey(keyword string, date time.Time) string {
	dateStr := date.Format("2006-01-02")
	return fmt.Sprintf("%s:%s:%s", keyPrefix, keyword, dateStr)
}

// Get retrieves a cached sentiment result
func (c *Cache) Get(ctx context.Context, keyword string, date time.Time) (*models.CacheEntry, error) {
	key := buildCacheKey(keyword, date)

	val, err := c.client.Get(ctx, key).Result()
	if err == redis.Nil {
		return nil, nil // Cache miss, not an error
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get from cache: %w", err)
	}

	var entry models.CacheEntry
	if err := json.Unmarshal([]byte(val), &entry); err != nil {
		return nil, fmt.Errorf("failed to unmarshal cache entry: %w", err)
	}

	return &entry, nil
}

// Set stores a sentiment result in cache with TTL
func (c *Cache) Set(ctx context.Context, keyword string, date time.Time, entry *models.CacheEntry) error {
	key := buildCacheKey(keyword, date)

	data, err := json.Marshal(entry)
	if err != nil {
		return fmt.Errorf("failed to marshal cache entry: %w", err)
	}

	if err := c.client.Set(ctx, key, data, cacheTTL).Err(); err != nil {
		return fmt.Errorf("failed to set cache: %w", err)
	}

	return nil
}

// Close closes the Redis connection
func (c *Cache) Close() error {
	if c == nil || c.client == nil {
		return nil
	}
	return c.client.Close()
}
