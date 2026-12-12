package cache

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisClient struct{ client *redis.Client }

func New(addr string) *RedisClient {
	return &RedisClient{redis.NewClient(&redis.Options{Addr: addr, MaxRetries: -1, DialTimeout: time.Second, ReadTimeout: time.Second, WriteTimeout: time.Second})}
}

func (r *RedisClient) Close() error                   { return r.client.Close() }
func (r *RedisClient) Ping(ctx context.Context) error { return r.client.Ping(ctx).Err() }
