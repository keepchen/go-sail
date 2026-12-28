package schedule

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/keepchen/go-sail/v3/utils"
)

// start publishes the configured job to manual callers. An immediate run is
// submitted as part of registration, even when the caller cancels right away.
func (j *taskJob) start() {
	j.readyOnce.Do(func() { close(j.ready) })
	if j.runOnceImmediately {
		go j.execute(false)
	}
}

// Cancel future triggers only. Never release a running callback's lease here.
func (j *taskJob) cancel() {
	j.cancelOnce.Do(func() {
		close(j.cancelTaskChan)
		taskSchedules.mux.Lock()
		if taskSchedules.pool[j.lockerKey] == j {
			delete(taskSchedules.pool, j.lockerKey)
		}
		taskSchedules.mux.Unlock()
	})
}

func (j *taskJob) call(mandatory bool) {
	if mandatory {
		j.execute(true)
		return
	}
	// Preserve the previous registration grace period without polling.
	select {
	case <-j.ready:
		j.trigger()
	case <-j.cancelTaskChan:
	case <-time.After(1500 * time.Millisecond):
	}
}

func (j *taskJob) trigger() {
	select {
	case <-j.cancelTaskChan:
		return
	default:
		j.execute(false)
	}
}

func (j *taskJob) execute(mandatory bool) {
	ctx := context.Background()
	if mandatory || !j.withoutOverlapping {
		ctx, cancel := context.WithCancel(ctx)
		defer cancel()
		if err := j.invoke(ctx); err != nil {
			fmt.Printf("[GO-SAIL] <Schedule> job {%s} failed: %v\n", j.name, err)
		}
		return
	}
	// Reject overlapping ticks locally, including while SET NX is in flight.
	if !j.executing.CompareAndSwap(false, true) {
		return
	}
	defer j.executing.Store(false)
	taskSchedules.mux.RLock()
	clients := redisClients
	taskSchedules.mux.RUnlock()
	started := false
	err := utils.RedisLockerV2(clients...).TryWithLock(ctx, j.lockerKey, func(ctx context.Context) error {
		// A cancellation during acquisition must not start new work.
		select {
		case <-j.cancelTaskChan:
			return nil
		default:
			started = true
			return j.invoke(ctx)
		}
	}, j.lockOptions...)
	if err != nil && (started || !errors.Is(err, utils.ErrLockNotAcquired)) {
		fmt.Printf("[GO-SAIL] <Schedule> job {%s} failed: %v\n", j.name, err)
	}
}

func (j *taskJob) invoke(ctx context.Context) error {
	j.runningCount.Add(1)
	defer j.runningCount.Add(-1)
	return j.task(ctx)
}
