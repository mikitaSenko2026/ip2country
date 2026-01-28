package tests

import (
	"context"
	"testing"
	"time"

	"ip2country/ratelimiter"

	"github.com/alicebob/miniredis/v2"
	"github.com/stretchr/testify/require"
)

func TestMemoryRateLimiter_Allow(t *testing.T) {
	rl := ratelimiter.NewMemoryRateLimiter(2)
	ctx := context.Background()

	allowed := rl.Allow(ctx, "user1")
	require.True(t, allowed, "first request should be allowed")

	allowed = rl.Allow(ctx, "user1")
	require.True(t, allowed, "second request should be allowed")

	allowed = rl.Allow(ctx, "user1")
	require.False(t, allowed, "third request should be denied")
}

func TestMemoryRateLimiter_Refill(t *testing.T) {
	rl := ratelimiter.NewMemoryRateLimiter(10)
	ctx := context.Background()

	for i := 0; i < 10; i++ {
		allowed := rl.Allow(ctx, "user1")
		require.True(t, allowed)
	}

	allowed := rl.Allow(ctx, "user1")
	require.False(t, allowed, "should be denied after exhausting tokens")

	time.Sleep(1100 * time.Millisecond) // wait for 1+ second to refill tokens

	allowed = rl.Allow(ctx, "user1")
	require.True(t, allowed, "should be allowed after refill")
}

func TestMemoryRateLimiter_DifferentKeys(t *testing.T) {
	rl := ratelimiter.NewMemoryRateLimiter(1)
	ctx := context.Background()

	allowed := rl.Allow(ctx, "user1")
	require.True(t, allowed)

	allowed = rl.Allow(ctx, "user1")
	require.False(t, allowed, "user1 should be denied")

	allowed = rl.Allow(ctx, "user2")
	require.True(t, allowed, "user2 should be allowed - separate bucket")
}

func TestMemoryRateLimiter_Close(t *testing.T) {
	rl := ratelimiter.NewMemoryRateLimiter(10)
	ctx := context.Background()

	allowed := rl.Allow(ctx, "user1")
	require.True(t, allowed)

	err := rl.Close()
	require.NoError(t, err, "Close should not return error")
}

func TestMemoryRateLimiter_ContextCancellation(t *testing.T) {
	rl := ratelimiter.NewMemoryRateLimiter(10)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	allowed := rl.Allow(ctx, "user1")
	require.True(t, allowed, "rate limiter should still work with cancelled context")
}

func setupRedisRateLimiter(t *testing.T, rps int, failOpen bool) (ratelimiter.RateLimiter, *miniredis.Miniredis) {
	t.Helper()

	mr := miniredis.RunT(t)

	rl, err := ratelimiter.NewRedisRateLimiter("redis://"+mr.Addr(), rps, failOpen)
	require.NoError(t, err)
	t.Cleanup(func() { rl.Close() })

	return rl, mr
}

func TestRedisRateLimiter_Allow(t *testing.T) {
	rl, _ := setupRedisRateLimiter(t, 2, false)
	ctx := context.Background()

	allowed := rl.Allow(ctx, "user1")
	require.True(t, allowed, "first request should be allowed")

	allowed = rl.Allow(ctx, "user1")
	require.True(t, allowed, "second request should be allowed")

	allowed = rl.Allow(ctx, "user1")
	require.False(t, allowed, "third request should be denied")
}

func TestRedisRateLimiter_Refill(t *testing.T) {
	rl, _ := setupRedisRateLimiter(t, 10, false)
	ctx := context.Background()

	for i := 0; i < 10; i++ {
		allowed := rl.Allow(ctx, "user1")
		require.True(t, allowed)
	}

	allowed := rl.Allow(ctx, "user1")
	require.False(t, allowed, "should be denied after exhausting tokens")

	// Wait for tokens to refill (time is calculated in Go, not Redis)
	time.Sleep(1100 * time.Millisecond)

	allowed = rl.Allow(ctx, "user1")
	require.True(t, allowed, "should be allowed after refill")
}

func TestRedisRateLimiter_DifferentKeys(t *testing.T) {
	rl, _ := setupRedisRateLimiter(t, 1, false)
	ctx := context.Background()

	allowed := rl.Allow(ctx, "user1")
	require.True(t, allowed)

	allowed = rl.Allow(ctx, "user1")
	require.False(t, allowed, "user1 should be denied")

	allowed = rl.Allow(ctx, "user2")
	require.True(t, allowed, "user2 should be allowed - separate bucket")
}

func TestRedisRateLimiter_FailOpen(t *testing.T) {
	rl, mr := setupRedisRateLimiter(t, 10, true)
	ctx := context.Background()

	allowed := rl.Allow(ctx, "user1")
	require.True(t, allowed)

	mr.Close()

	allowed = rl.Allow(ctx, "user1")
	require.True(t, allowed, "should allow request when Redis fails and failOpen=true")
}

func TestRedisRateLimiter_FailClosed(t *testing.T) {
	rl, mr := setupRedisRateLimiter(t, 10, false)
	ctx := context.Background()

	allowed := rl.Allow(ctx, "user1")
	require.True(t, allowed)

	mr.Close()

	allowed = rl.Allow(ctx, "user1")
	require.False(t, allowed, "should deny request when Redis fails and failOpen=false")
}
