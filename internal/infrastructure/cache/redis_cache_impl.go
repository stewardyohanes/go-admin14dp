package cache

import (
	"context"
	"encoding/json"
	"go-admin14dp/internal/application/ports"
	"time"

	"github.com/go-redis/redis/v8"
)

type redisCacheImpl struct {
    client *redis.Client
}

func NewRedisCache(redisURL string) ports.CachePort {
    rdb := redis.NewClient(&redis.Options{
        Addr: redisURL,
    })

    return &redisCacheImpl{
        client: rdb,
    }
}

func (c *redisCacheImpl) Get(ctx context.Context, key string, dest interface{}) error {
    val, err := c.client.Get(ctx, key).Result()
    if err != nil {
        return err
    }

    return json.Unmarshal([]byte(val), dest)
}

func (c *redisCacheImpl) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
    jsonData, err := json.Marshal(value)
    if err != nil {
        return err
    }

    return c.client.Set(ctx, key, jsonData, expiration).Err()
}

func (c *redisCacheImpl) Delete(ctx context.Context, key string) error {
    return c.client.Del(ctx, key).Err()
}

func (c *redisCacheImpl) Clear(ctx context.Context, pattern string) error {
    keys, err := c.client.Keys(ctx, pattern).Result()
    if err != nil {
        return err
    }

    if len(keys) > 0 {
        return c.client.Del(ctx, keys...).Err()
    }

    return nil
}

func (c *redisCacheImpl) Close(ctx context.Context) error {
    return c.client.Close()
}