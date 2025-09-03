package cache

import (
	"context"
	"time"

	"github.com/go-redis/redis/v8"
)

type RedisClient struct {
	client *redis.Client
	ctx    context.Context
}

func NewRedisClient(addr string) (Storage, error) {
	rdb := redis.NewClient(&redis.Options{Addr: addr})
	ctx := context.Background()

	if _, err := rdb.Ping(ctx).Result(); err != nil {
		return nil, err
	}

	return &RedisClient{client: rdb, ctx: ctx}, nil
}

// Isso foi estúpido...
var incrWithTTLLua = redis.NewScript(`
	local current = redis.call('INCR', KEYS[1])
	if tonumber(current) == 1 then
		redis.call('EXPIRE', KEYS[1], ARGV[1])
	end
	return current
`)

func (r *RedisClient) IncrementWithTTL(key string, ttl time.Duration) (int64, error) {
	res, err := incrWithTTLLua.Run(r.ctx, r.client, []string{key}, int(ttl.Seconds())).Result()
	if err != nil {
		return 0, err
	}

	return res.(int64), nil
}
