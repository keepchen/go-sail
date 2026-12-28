package schedule

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	redisLib "github.com/go-redis/redis/v8"
	"github.com/keepchen/go-sail/v3/utils"
	"github.com/stretchr/testify/require"
)

func scheduleRedis(t *testing.T) *miniredis.Miniredis {
	t.Helper()
	m := miniredis.RunT(t)
	client := redisLib.NewClient(&redisLib.Options{Addr: m.Addr()})
	taskSchedules.mux.Lock()
	old := redisClients
	oldOnce := setRedisOnce
	setRedisOnce = &sync.Once{}
	taskSchedules.mux.Unlock()
	SetRedisClientOnce(client)
	t.Cleanup(func() {
		taskSchedules.mux.Lock()
		setRedisOnce = oldOnce
		redisClients = old
		taskSchedules.mux.Unlock()
		_ = client.Close()
	})
	return m
}

func waitScheduleSignal(t *testing.T, ch <-chan struct{}) {
	t.Helper()
	select {
	case <-ch:
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for schedule")
	}
}

func TestExecutorCancelKeepsLease(t *testing.T) {
	for _, tt := range []struct {
		name  string
		start func(Scheduler) CancelFunc
	}{
		{"interval", func(j Scheduler) CancelFunc { return j.RunOnceImmediately().Every(time.Hour) }},
		{"delay", func(j Scheduler) CancelFunc { return j.RunAfter(0) }},
		{"cron", func(j Scheduler) CancelFunc { return j.RunOnceImmediately().RunAt("@every 1h") }},
	} {
		t.Run(tt.name, func(t *testing.T) {
			m := scheduleRedis(t)
			name, key := t.Name(), generateJobNameKey(t.Name())
			started, finish := make(chan struct{}), make(chan struct{})
			release := sync.OnceFunc(func() { close(finish) })
			defer release()
			var calls atomic.Int64
			job := NewJob(name, func() {
				if calls.Add(1) == 1 {
					close(started)
					<-finish
				}
			}).WithoutOverlapping()
			cancel := tt.start(job)
			defer cancel()
			waitScheduleSignal(t, started)
			require.True(t, JobIsRunning(name))
			require.True(t, m.Exists(key))
			before := m.CommandCount()
			Call(name, false)
			MustCall(name, false)
			require.Equal(t, before, m.CommandCount(), "local contention should not reach Redis")
			require.EqualValues(t, 1, calls.Load())
			require.True(t, JobIsRunning(name))
			cancel()
			cancel()
			require.Panics(t, func() { MustCall(name, true) })
			require.True(t, m.Exists(key), "cancel released an active lease")
			// A replacement registration cannot enter before the old callback exits.
			replacement := NewJob(name, func() { calls.Add(1) }).WithoutOverlapping().Every(time.Hour)
			defer replacement()
			Call(name, false)
			require.EqualValues(t, 1, calls.Load())
			release()
			require.Eventually(t, func() bool { return !m.Exists(key) }, time.Second, time.Millisecond)
			MustCall(name, false)
			require.EqualValues(t, 2, calls.Load())
		})
	}
}

func TestExecutorManualOverride(t *testing.T) {
	m := scheduleRedis(t)
	name, key := t.Name(), generateJobNameKey(t.Name())
	require.NoError(t, m.Set(key, "other"))
	var calls int
	cancel := NewJob(name, func() {
		calls++
		require.True(t, JobIsRunning(name))
	}).WithoutOverlapping().Every(time.Hour)
	defer cancel()
	Call(name, false)
	MustCall(name, false)
	require.Zero(t, calls)
	require.False(t, JobIsRunning(name))
	Call(name, true)
	MustCall(name, true)
	require.Equal(t, 2, calls)
	got, err := m.Get(key)
	require.NoError(t, err)
	require.Equal(t, "other", got)
}

func TestExecutorRunningCount(t *testing.T) {
	started, finish, done := make(chan struct{}), make(chan struct{}), make(chan struct{})
	release := sync.OnceFunc(func() { close(finish) })
	defer release()
	var calls atomic.Int64
	name := t.Name()
	cancel := Job(name, func() {
		if calls.Add(1) == 1 {
			close(started)
			<-finish
		}
	}).Every(time.Hour)
	defer cancel()
	go func() { defer close(done); Call(name, false) }()
	waitScheduleSignal(t, started)
	Call(name, false)
	require.True(t, JobIsRunning(name))
	require.EqualValues(t, 2, calls.Load())
	release()
	waitScheduleSignal(t, done)
	require.False(t, JobIsRunning(name))
}

func TestExecutorContextLeaseLoss(t *testing.T) {
	m := scheduleRedis(t)
	name, key := t.Name(), generateJobNameKey(t.Name())
	started, done := make(chan struct{}), make(chan struct{})
	cause := make(chan error, 1)
	opts := []utils.LockOption{utils.WithTTL(2 * time.Second), utils.WithRenewalInterval(30 * time.Millisecond)}
	j := NewJobWithContext(name, func(ctx context.Context) error {
		close(started)
		select {
		case <-ctx.Done():
			cause <- context.Cause(ctx)
		case <-time.After(3 * time.Second):
			cause <- nil
		}
		return context.Cause(ctx)
	}).WithoutOverlappingWithOptions(opts...)
	opts[0] = utils.WithTTL(-1)
	cancel := j.Every(time.Hour)
	defer cancel()
	go func() { defer close(done); Call(name, false) }()
	waitScheduleSignal(t, started)
	require.Equal(t, 2*time.Second, m.TTL(key))
	cancel()
	m.FastForward(time.Second)
	require.Eventually(t, func() bool { return m.TTL(key) == 2*time.Second }, time.Second, 5*time.Millisecond, "cancel must not interrupt live renewal")
	require.NoError(t, m.Set(key, "successor"))
	waitScheduleSignal(t, done)
	require.ErrorIs(t, <-cause, utils.ErrLockLost)
	token, err := m.Get(key)
	require.NoError(t, err)
	require.Equal(t, "successor", token)
}

func TestExecutorContextFailureReleases(t *testing.T) {
	m := scheduleRedis(t)
	name := t.Name()
	calls := 0
	cancel := NewJobWithContext(name, func(ctx context.Context) error {
		calls++
		if calls == 1 {
			return context.DeadlineExceeded
		}
		return ctx.Err()
	}).WithoutOverlapping().Every(time.Hour)
	defer cancel()
	for range 2 {
		Call(name, false)
		require.False(t, m.Exists(generateJobNameKey(name)))
		require.False(t, JobIsRunning(name))
	}
	require.Equal(t, 2, calls)
}

func TestExecutorPanicReleases(t *testing.T) {
	m := scheduleRedis(t)
	name := t.Name()
	cancel := NewJob(name, func() { panic("task panic") }).WithoutOverlapping().Every(time.Hour)
	defer cancel()
	for range 2 {
		require.PanicsWithValue(t, "task panic", func() { Call(name, false) })
		require.False(t, JobIsRunning(name))
		require.False(t, m.Exists(generateJobNameKey(name)))
	}
}

// Hold the SET NX response after Redis granted the lease but before the
// scheduler can enter the callback.
type pendingLockClient struct {
	redisLib.UniversalClient
	acquired, resume chan struct{}
}

func (c *pendingLockClient) SetNX(ctx context.Context, key string, value interface{}, ttl time.Duration) *redisLib.BoolCmd {
	result := c.UniversalClient.SetNX(ctx, key, value, ttl)
	close(c.acquired)
	<-c.resume
	return result
}

func TestExecutorCancelDuringAcquisition(t *testing.T) {
	m := scheduleRedis(t)
	taskSchedules.mux.Lock()
	pending := &pendingLockClient{redisClients[0], make(chan struct{}), make(chan struct{})}
	redisClients = []redisLib.UniversalClient{pending}
	taskSchedules.mux.Unlock()
	resume := sync.OnceFunc(func() { close(pending.resume) })
	defer resume()
	var called atomic.Bool
	name := t.Name()
	cancel := NewJob(name, func() { called.Store(true) }).WithoutOverlapping().Every(time.Hour)
	defer cancel()
	done := make(chan struct{})
	go func() { defer close(done); Call(name, false) }()
	waitScheduleSignal(t, pending.acquired)
	require.True(t, m.Exists(generateJobNameKey(name)))
	require.False(t, JobIsRunning(name))
	cancel()
	resume()
	waitScheduleSignal(t, done)
	require.False(t, called.Load())
	require.False(t, m.Exists(generateJobNameKey(name)))
}
