package limiter

import (
	"context"
	"time"
)

type Storage interface {
	Increment(ctx context.Context, key string, window time.Duration) (int, error)
	SetBlock(ctx context.Context, key string, duration time.Duration) error
	IsBlocked(ctx context.Context, key string) (bool, error)
}
