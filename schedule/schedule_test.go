package schedule

import (
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestGenerateJobNameKey(t *testing.T) {
	t.Log(generateJobNameKey("tester"))
}

func TestNewJob(t *testing.T) {
	scheduler := NewJob(t.Name(), func() {})
	cancel := scheduler.Every(time.Hour)
	defer cancel()
	assert.NotNil(t, scheduler)
}

func TestJob(t *testing.T) {
	cancel := Job(t.Name(), func() {}).Every(time.Hour)
	defer cancel()
	assert.Panics(t, func() { Job(t.Name(), func() {}) })
}

func TestJobIsRunning(t *testing.T) {
	cancel := Job(t.Name(), func() {}).Every(time.Hour)
	defer cancel()
	assert.False(t, JobIsRunning(t.Name()))
}

func TestCall(t *testing.T) {
	calls := 0
	job := Job(t.Name(), func() { calls++ })
	Call(t.Name(), true)
	assert.Equal(t, 1, calls)
	cancel := job.Every(time.Hour)
	defer cancel()
	Call(t.Name(), false)
	assert.Equal(t, 2, calls)
	cancel()
	Call(t.Name(), false)
	assert.Equal(t, 2, calls)
}

func TestMustCall(t *testing.T) {
	calls := 0
	cancel := NewJob(t.Name(), func() { calls++ }).Every(time.Hour)
	defer cancel()
	MustCall(t.Name(), true)
	MustCall(t.Name(), false)
	assert.Equal(t, 2, calls)
	cancel()
	assert.Panics(t, func() { MustCall(t.Name(), false) })
}

func TestRunOnceImmediatelyInterval(t *testing.T) {
	t.Run("RunOnceImmediately-Interval", func(t *testing.T) {
		var (
			counter   int64
			closeChan = make(chan struct{})
		)
		cancel := NewJob("RunOnceImmediately-Interval", func() {
			fmt.Println("RunOnceImmediately-Interval...")
			atomic.AddInt64(&counter, 1)
			close(closeChan)
		}).RunOnceImmediately().Every(time.Minute)

		cancel()
		waitScheduleSignal(t, closeChan)
		assert.Equal(t, int64(1), atomic.LoadInt64(&counter))
	})
}

func TestRunOnceImmediatelySpecs(t *testing.T) {
	t.Run("RunOnceImmediately-Specs", func(t *testing.T) {
		var (
			counter   int64
			closeChan = make(chan struct{})
		)
		cancel := NewJob("RunOnceImmediately-Specs", func() {
			fmt.Println("RunOnceImmediately-Specs...")
			atomic.AddInt64(&counter, 1)
			close(closeChan)
		}).RunOnceImmediately().RunAt(EveryFiveMinute)

		cancel()
		waitScheduleSignal(t, closeChan)
		assert.Equal(t, int64(1), atomic.LoadInt64(&counter))
	})
}

func TestRunOnceImmediatelyDelay(t *testing.T) {
	t.Run("RunOnceImmediately-Delay", func(t *testing.T) {
		var (
			counter   int64
			closeChan = make(chan struct{})
		)
		cancel := NewJob("RunOnceImmediately-Delay", func() {
			fmt.Println("RunOnceImmediately-Delay...")
			atomic.AddInt64(&counter, 1)
			close(closeChan)
		}).RunOnceImmediately().RunAfter(time.Minute)

		cancel()
		waitScheduleSignal(t, closeChan)
		assert.Equal(t, int64(1), atomic.LoadInt64(&counter))
	})
}

func TestSetRedisClientOnce(t *testing.T) {
	scheduleRedis(t)
	first := redisClients[0]
	SetRedisClientOnce(nil)
	assert.Same(t, first, redisClients[0])
}
