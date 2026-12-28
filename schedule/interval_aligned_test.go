package schedule

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/keepchen/go-sail/v3/utils"
	"github.com/stretchr/testify/require"
)

func TestNextAlignedTime(t *testing.T) {
	epoch := time.Unix(0, 0).UTC()
	for _, tt := range []struct {
		interval, at, want time.Duration
	}{
		{time.Minute, 27 * time.Second, time.Minute},
		{time.Minute, time.Minute, 2 * time.Minute},
		{750 * time.Millisecond, 749 * time.Millisecond, 750 * time.Millisecond},
		{7 * time.Minute, 59 * time.Minute, 63 * time.Minute},
		{5 * time.Hour, 23 * time.Hour, 25 * time.Hour},
		{time.Minute, -1, 0},
		{time.Minute, -time.Minute, 0},
	} {
		got := nextAlignedTime(epoch.Add(tt.at), tt.interval)
		require.Equal(t, epoch.Add(tt.want), got)
	}
	now := epoch.Add(59 * time.Minute).In(time.FixedZone("UTC+8", 8*3600))
	require.True(t, nextAlignedTime(now, 7*time.Minute).Equal(epoch.Add(63*time.Minute)))
}

func TestAlignedClockJumps(t *testing.T) {
	epoch := time.Unix(0, 0).UTC()
	clock := intervalClock{interval: time.Minute, next: epoch.Add(time.Minute)}
	require.False(t, clock.due(epoch))
	require.True(t, clock.due(epoch.Add(time.Minute)))
	// Late wakeup after several missed ticks advances to the next boundary.
	late := epoch.Add(4*time.Minute + 30*time.Second)
	require.True(t, clock.due(late))
	require.Equal(t, epoch.Add(5*time.Minute), clock.next)
	require.False(t, clock.due(late))
	require.False(t, clock.due(epoch.Add(time.Minute)))
	require.False(t, clock.due(epoch.Add(4*time.Minute)))
	require.True(t, clock.due(epoch.Add(5*time.Minute)))
}

func TestAlignToClockRegistration(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		var a, b, relative atomic.Int64
		time.Sleep(3 * time.Second)
		cancelA := Job(t.Name()+"A", func() { a.Add(1) }).AlignToClock().EveryMinute()
		defer cancelA()
		cancelRelative := Job(t.Name()+"R", func() { relative.Add(1) }).EveryMinute()
		defer cancelRelative()
		time.Sleep(39 * time.Second)
		cancelB := NewJob(t.Name()+"B", func() { b.Add(1) }).RunOnceImmediately().AlignToClock().EveryMinute()
		defer cancelB()
		check := func(at time.Duration, wantA, wantB, wantR int64) {
			t.Helper()
			time.Sleep(time.Until(start.Add(at)))
			synctest.Wait()
			require.Equal(t, wantA, a.Load())
			require.Equal(t, wantB, b.Load())
			require.Equal(t, wantR, relative.Load())
		}
		check(time.Minute-time.Nanosecond, 0, 1, 0)
		check(time.Minute, 1, 2, 0)
		check(time.Minute+3*time.Second, 1, 2, 1)
		cancelA()
		check(2*time.Minute, 1, 3, 1)
	})
}

func TestAlignToClockCustomInterval(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var calls atomic.Int64
		time.Sleep(200 * time.Millisecond)
		cancel := NewJob(t.Name(), func() { calls.Add(1) }).AlignToClock().Every(750 * time.Millisecond)
		defer cancel()
		time.Sleep(549 * time.Millisecond)
		synctest.Wait()
		require.Zero(t, calls.Load())
		time.Sleep(time.Millisecond)
		synctest.Wait()
		require.EqualValues(t, 1, calls.Load())
		time.Sleep(750 * time.Millisecond)
		synctest.Wait()
		require.EqualValues(t, 2, calls.Load())
	})
}

func TestAlignToClockLongInterval(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var calls atomic.Int64
		time.Sleep(17 * time.Second)
		cancel := NewJob(t.Name(), func() { calls.Add(1) }).AlignToClock().Hourly()
		defer cancel()
		time.Sleep(time.Hour - 18*time.Second)
		synctest.Wait()
		require.Zero(t, calls.Load())
		time.Sleep(time.Second)
		synctest.Wait()
		require.EqualValues(t, 1, calls.Load())
	})
}

func TestAlignedIntervalLock(t *testing.T) {
	m := scheduleRedis(t)
	name := t.Name()
	key := generateJobNameKey(name)
	var calls atomic.Int64
	started := make(chan struct{})
	finish := make(chan struct{})
	cancel := NewJobWithContext(name, func(ctx context.Context) error {
		if calls.Add(1) == 1 {
			close(started)
			select {
			case <-finish:
			case <-ctx.Done():
			}
		}
		return ctx.Err()
	}).AlignToClock().WithoutOverlappingWithOptions(utils.WithTTL(5 * time.Second)).Every(10 * time.Millisecond)
	defer cancel()
	release := sync.OnceFunc(func() { close(finish) })
	defer release()
	waitScheduleSignal(t, started)
	require.Equal(t, 5*time.Second, m.TTL(key))
	Call(name, false)
	require.EqualValues(t, 1, calls.Load())
	cancel()
	release()
	require.Eventually(t, func() bool { return !m.Exists(key) }, time.Second, time.Millisecond)
}

func TestAlignToClockMinimumInterval(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var calls atomic.Int64
		cancel := NewJob(t.Name(), func() { calls.Add(1) }).AlignToClock().Every(0)
		defer cancel()
		time.Sleep(999 * time.Microsecond)
		synctest.Wait()
		require.Zero(t, calls.Load())
		time.Sleep(time.Microsecond)
		synctest.Wait()
		require.EqualValues(t, 1, calls.Load())
	})
}
