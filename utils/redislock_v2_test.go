package utils

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	redisLib "github.com/go-redis/redis/v8"
	"github.com/stretchr/testify/require"
)

func newLockTestClient(t *testing.T) (*miniredis.Miniredis, *redisLib.Client) {
	t.Helper()
	m := miniredis.RunT(t)
	c := redisLib.NewClient(&redisLib.Options{Addr: m.Addr()})
	t.Cleanup(func() { _ = c.Close() })
	return m, c
}

func TestRedisLockerV2Callbacks(t *testing.T) {
	m, c := newLockTestClient(t)
	locker := RedisLockerV2(c)
	ctx := t.Context()
	taskErr := errors.New("business failure")
	err := locker.WithLock(ctx, "order", func(work context.Context) error {
		require.True(t, m.Exists("order"))
		require.NoError(t, work.Err())
		blocked := func(context.Context) error { t.Fatal("ran without lock"); return nil }
		require.ErrorIs(t, locker.TryWithLock(ctx, "order", blocked), ErrLockNotAcquired)
		require.ErrorIs(t, locker.WithLock(ctx, "order", blocked, WithAcquireTimeout(30*time.Millisecond)), context.DeadlineExceeded)
		return taskErr
	})
	require.ErrorIs(t, err, taskErr)
	require.False(t, m.Exists("order"))
	require.PanicsWithValue(t, "panic", func() {
		_ = locker.TryWithLock(ctx, "order", func(context.Context) error { panic("panic") })
	})
	require.False(t, m.Exists("order"))
	require.NoError(t, locker.TryWithLock(ctx, "order", func(context.Context) error { return nil }))
}

func TestRedisLockerV2Lease(t *testing.T) {
	m, c := newLockTestClient(t)
	locker := RedisLockerV2(c)
	l, err := locker.Acquire(t.Context(), "sku", WithAcquireTimeout(time.Second))
	require.NoError(t, err)
	require.Equal(t, "sku", l.Key())
	require.NoError(t, l.Err())
	_, deadline := l.Context().Deadline()
	require.False(t, deadline, "acquisition deadline leaked into lease")
	var group sync.WaitGroup
	for range 8 {
		group.Go(func() {
			if err := l.Release(); err != nil {
				t.Error(err)
			}
		})
	}
	group.Wait()
	require.ErrorIs(t, l.Err(), ErrLockReleased)
	require.False(t, m.Exists("sku"))
	ctx, cancel := context.WithCancel(t.Context())
	l, err = locker.TryAcquire(ctx, "sku")
	require.NoError(t, err)
	cancel()
	<-l.Done()
	require.ErrorIs(t, l.Release(), context.Canceled)
	require.False(t, m.Exists("sku"))
	_, err = locker.Acquire(ctx, "sku")
	require.ErrorIs(t, err, context.Canceled)
	_, err = locker.TryAcquire(t.Context(), "sku", WithTTL(time.Second), WithRenewalInterval(time.Second))
	require.ErrorIs(t, err, ErrInvalidLockOptions)
	require.False(t, m.Exists("sku"))
}

func TestRedisLockerV2Renewal(t *testing.T) {
	m, c := newLockTestClient(t)
	l, err := RedisLockerV2(c).Acquire(t.Context(), "k", WithTTL(time.Second), WithRenewalInterval(25*time.Millisecond))
	require.NoError(t, err)
	defer func() { require.ErrorIs(t, l.Release(), ErrLockLost) }()
	m.FastForward(600 * time.Millisecond)
	require.Eventually(t, func() bool { return m.TTL("k") == time.Second }, time.Second, 5*time.Millisecond)
	require.NoError(t, m.Set("k", "successor"))
	select {
	case <-l.Done():
	case <-time.After(time.Second):
		t.Fatal("missing loss notification")
	}
	require.ErrorIs(t, l.Err(), ErrLockLost)
	require.ErrorIs(t, l.Release(), ErrLockLost)
	got, err := m.Get("k")
	require.NoError(t, err)
	require.Equal(t, "successor", got)
}

// Block the actual renewal call, leaving SET NX and compare-and-delete available.
type blockedLockPipeline struct {
	redisLib.UniversalClient
	entered, resume chan struct{}
	once            sync.Once
}

func (p *blockedLockPipeline) Pipelined(ctx context.Context, fn func(redisLib.Pipeliner) error) ([]redisLib.Cmder, error) {
	p.once.Do(func() { close(p.entered); <-p.resume })
	return p.UniversalClient.Pipelined(ctx, fn)
}

func TestRedisLockerV2StalledPipeline(t *testing.T) {
	m, c := newLockTestClient(t)
	other, client := newLockTestClient(t)
	p := &blockedLockPipeline{UniversalClient: c, entered: make(chan struct{}), resume: make(chan struct{})}
	defer close(p.resume)
	opts := []LockOption{WithTTL(500 * time.Millisecond), WithRenewalInterval(25 * time.Millisecond)}
	a, err := RedisLockerV2(p).TryAcquire(t.Context(), "same", opts...)
	require.NoError(t, err)
	defer func() { require.ErrorIs(t, a.Release(), ErrLockExpired) }()
	select {
	case <-p.entered:
	case <-time.After(time.Second):
		t.Fatal("no renewal")
	}
	independent, err := RedisLockerV2(client).TryAcquire(t.Context(), "same", opts...)
	require.NoError(t, err)
	defer func() { require.NoError(t, independent.Release()) }()
	other.FastForward(300 * time.Millisecond)
	require.Eventually(t, func() bool { return other.TTL("same") == 500*time.Millisecond }, time.Second, 5*time.Millisecond)
	select {
	case <-a.Done():
	case <-time.After(time.Second):
		t.Fatal("blocked pipeline suppressed deadline")
	}
	require.ErrorIs(t, a.Err(), ErrLockExpired)
	require.NoError(t, independent.Err())
	m.FastForward(time.Second)
	b, err := RedisLockerV2(p).TryAcquire(t.Context(), "same", opts...)
	require.NoError(t, err)
	defer func() { require.NoError(t, b.Release()) }()
	before, err := m.Get("same")
	require.NoError(t, err)
	require.ErrorIs(t, a.Release(), ErrLockExpired)
	after, err := m.Get("same")
	require.NoError(t, err)
	require.Equal(t, before, after)
	require.NoError(t, b.Release())
}

func TestRedisLockerV2Wait(t *testing.T) {
	_, c := newLockTestClient(t)
	locker := RedisLockerV2(c)
	first, err := locker.TryAcquire(t.Context(), "wait")
	require.NoError(t, err)
	time.AfterFunc(30*time.Millisecond, func() { _ = first.Release() })
	l, err := locker.Acquire(t.Context(), "wait", WithAcquireTimeout(time.Second))
	require.NoError(t, err)
	require.NoError(t, l.Release())
}

type failedLockPipeline struct{ redisLib.UniversalClient }

func (p *failedLockPipeline) Pipelined(context.Context, func(redisLib.Pipeliner) error) ([]redisLib.Cmder, error) {
	return nil, context.DeadlineExceeded
}

func TestRedisLockerV2UnconfirmedRenewal(t *testing.T) {
	m, c := newLockTestClient(t)
	err := RedisLockerV2(&failedLockPipeline{c}).WithLock(t.Context(), "uncertain", func(ctx context.Context) error {
		select {
		case <-ctx.Done():
			require.ErrorIs(t, context.Cause(ctx), ErrLockRenewalFailed)
		case <-time.After(time.Second):
			t.Fatal("renewal error not propagated")
		}
		return nil
	}, WithRenewalInterval(25*time.Millisecond))
	require.ErrorIs(t, err, ErrLockRenewalFailed)
	require.ErrorIs(t, err, context.DeadlineExceeded)
	require.False(t, m.Exists("uncertain"))
}
