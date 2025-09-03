package cache

import "time"

type Storage interface {
	IncrementWithTTL(key string, ttl time.Duration) (int64, error)
}
