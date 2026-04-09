package limiter

import (
	"context"
	"time"
)

type RateLimiter struct {
	storage Storage
}

func NewRateLimiter(storage Storage) *RateLimiter {
	return &RateLimiter{
		storage: storage,
	}
}

func (l *RateLimiter) Allow(ctx context.Context, key string, limit int, blockDuration time.Duration) (bool, error) {
	blocked, err := l.storage.IsBlocked(ctx, key)
	if err != nil {
		return false, err
	}
	if blocked {
		return false, nil
	}

	count, err := l.storage.Increment(ctx, key, time.Second)
	if err != nil {
		return false, err
	}

	if count > limit {
		err = l.storage.SetBlock(ctx, key, blockDuration)
		if err != nil {
			return false, err
		}
		return false, nil
	}

	return true, nil
}
