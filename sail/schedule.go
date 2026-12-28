package sail

import (
	"context"

	"github.com/keepchen/go-sail/v3/schedule"
)

// Schedule scheduled tasks
//
// # Note
//
// Use the default Redis connection instance for contention detection;
// callers can override it with SetRedisClient(client).ForSchedule()
func Schedule(name string, task func()) schedule.Scheduler {
	return schedule.NewJob(name, task)
}

// ScheduleWithContext registers a task with a fresh context for each execution.
// WithoutOverlappingWithOptions uses the ForSchedule client and cancels the
// task context on lease loss. Canceling the schedule stops future runs only.
func ScheduleWithContext(name string, task func(context.Context) error) schedule.ContextScheduler {
	return schedule.NewJobWithContext(name, task)
}
