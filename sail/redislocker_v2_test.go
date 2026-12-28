package sail

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	redisLib "github.com/go-redis/redis/v8"
	"github.com/stretchr/testify/require"
)

func TestRedisLockerV2CustomClient(t *testing.T) {
	m := miniredis.RunT(t)
	c := redisLib.NewClient(&redisLib.Options{Addr: m.Addr()})
	defer func() { require.NoError(t, c.Close()) }()
	old := redisClientForRedisLocker
	defer func() { redisClientForRedisLocker = old }()
	redisClientForRedisLocker = c
	require.NoError(t, RedisLockerV2().WithLock(t.Context(), "order", func(ctx context.Context) error {
		require.Equal(t, 30*time.Second, m.TTL("order"))
		_, err := RedisLockerV2().TryAcquire(ctx, "order")
		require.ErrorIs(t, err, ErrLockNotAcquired)
		return ctx.Err()
	}, WithTTL(30*time.Second), WithRenewalInterval(5*time.Second), WithAcquireTimeout(time.Second)))
	_, err := RedisLockerV2().TryAcquire(t.Context(), "order", WithTTL(time.Second), WithRenewalInterval(time.Second))
	require.ErrorIs(t, err, ErrInvalidLockOptions)
	require.False(t, m.Exists("order"))
}
