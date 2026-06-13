package repository

import (
	"context"
	"encoding/json"
	"time"

	"digital_museum/backend/internal/domain/showcase"
	"github.com/redis/go-redis/v9"
)

type RedisShowcaseCache struct {
	client *redis.Client
}

func NewRedisShowcaseCache(client *redis.Client) *RedisShowcaseCache {
	return &RedisShowcaseCache{client: client}
}

func (c *RedisShowcaseCache) GetMaterials(ctx context.Context, key string) ([]showcase.ShowcaseMaterial, bool, error) {
	value, err := c.client.Get(ctx, key).Result()
	if err == redis.Nil {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}

	var items []showcase.ShowcaseMaterial
	if err := json.Unmarshal([]byte(value), &items); err != nil {
		return nil, false, err
	}
	return items, true, nil
}

func (c *RedisShowcaseCache) SetMaterials(ctx context.Context, key string, items []showcase.ShowcaseMaterial, ttl time.Duration) error {
	payload, err := json.Marshal(items)
	if err != nil {
		return err
	}
	return c.client.Set(ctx, key, payload, ttl).Err()
}

func (c *RedisShowcaseCache) DeleteByPrefix(ctx context.Context, prefix string) error {
	iter := c.client.Scan(ctx, 0, prefix+"*", 0).Iterator()
	for iter.Next(ctx) {
		if err := c.client.Del(ctx, iter.Val()).Err(); err != nil {
			return err
		}
	}
	return iter.Err()
}
