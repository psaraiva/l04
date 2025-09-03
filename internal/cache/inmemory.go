package cache

import (
	"time"

	"github.com/patrickmn/go-cache"
)

type InMemoryClient struct {
	client *cache.Cache
}

func NewInMemoryClient() Storage {
	return &InMemoryClient{client: cache.New(5*time.Minute, 10*time.Minute)}
}

func (c *InMemoryClient) IncrementWithTTL(key string, ttl time.Duration) (int64, error) {
	if newValue, err := c.client.IncrementInt64(key, 1); err == nil {
		return newValue, nil
	}

	if err := c.client.Add(key, int64(1), ttl); err == nil {
		return 1, nil
	}

	return c.client.IncrementInt64(key, 1)
}
