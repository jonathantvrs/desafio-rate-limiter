package limiter

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisStorage struct {
	client *redis.Client
}

func NewRedisStorage(addr, password string, db int) *RedisStorage {
	client := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})
	return &RedisStorage{client: client}
}

func (r *RedisStorage) Increment(ctx context.Context, key string, window time.Duration) (int, error) {
	count, err := r.client.Incr(ctx, key).Result()
	if err != nil {
		return 0, err
	}

	if count == 1 {
		r.client.Expire(ctx, key, window)
	}
	return int(count), nil
}

func (r *RedisStorage) SetBlock(ctx context.Context, key string, duration time.Duration) error {
	return r.client.Set(ctx, "block:"+key, 1, duration).Err()
}

func (r *RedisStorage) IsBlocked(ctx context.Context, key string) (bool, error) {
	val, err := r.client.Exists(ctx, "block:"+key).Result()
	if err != nil {
		return false, err
	}
	return val > 0, nil
}
