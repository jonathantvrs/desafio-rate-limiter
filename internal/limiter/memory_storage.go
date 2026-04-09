package limiter

import (
	"context"
	"sync"
	"time"
)

type MemoryStorage struct {
	mu     sync.Mutex
	counts map[string]int
	blocks map[string]time.Time
}

func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{
		counts: make(map[string]int),
		blocks: make(map[string]time.Time),
	}
}

func (m *MemoryStorage) Increment(ctx context.Context, key string, window time.Duration) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.counts[key]++
	return m.counts[key], nil
}

func (m *MemoryStorage) SetBlock(ctx context.Context, key string, duration time.Duration) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.blocks[key] = time.Now().Add(duration)
	return nil
}

func (m *MemoryStorage) IsBlocked(ctx context.Context, key string) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if expireAt, ok := m.blocks[key]; ok {
		if time.Now().Before(expireAt) {
			return true, nil
		}
		delete(m.blocks, key)
	}
	return false, nil
}
