package ratelimiter

import (
	"context"
	"hash/fnv"
	"sync"
	"time"
)

const numShards = 16

type bucket struct {
	tokens     int
	lastRefill time.Time
}

type shard struct {
	mu      sync.Mutex
	buckets map[string]bucket
}

type MemoryRateLimiter struct {
	capacity   int
	refillRate int
	shards     [numShards]*shard
	stop       chan struct{}
}

func NewMemoryRateLimiter(rps int) *MemoryRateLimiter {
	rl := &MemoryRateLimiter{
		capacity:   rps,
		refillRate: rps,
		stop:       make(chan struct{}),
	}

	for i := 0; i < numShards; i++ {
		rl.shards[i] = &shard{
			buckets: make(map[string]bucket),
		}
	}

	go rl.cleanup()

	return rl
}

func (rl *MemoryRateLimiter) getShard(key string) *shard {
	h := fnv.New32a()
	h.Write([]byte(key))
	return rl.shards[h.Sum32()%numShards]
}

func (rl *MemoryRateLimiter) Allow(_ context.Context, key string) bool {
	s := rl.getShard(key)
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()

	b, exists := s.buckets[key]
	if !exists {
		b = bucket{
			tokens:     rl.capacity,
			lastRefill: now,
		}
	}

	elapsed := int(now.Sub(b.lastRefill).Seconds())
	b.tokens = min(rl.capacity, b.tokens+elapsed*rl.refillRate)
	b.lastRefill = now

	allowed := b.tokens >= 1
	if allowed {
		b.tokens--
	}
	s.buckets[key] = b

	return allowed
}

func (rl *MemoryRateLimiter) Close() error {
	rl.stop <- struct{}{}
	return nil
}

func (rl *MemoryRateLimiter) cleanup() {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			now := time.Now()
			for i := 0; i < numShards; i++ {
				s := rl.shards[i]
				s.mu.Lock()
				for key, b := range s.buckets {
					if now.Sub(b.lastRefill) > 10*time.Second {
						delete(s.buckets, key)
					}
				}
				s.mu.Unlock()
			}
		case <-rl.stop:
			return
		}
	}
}
