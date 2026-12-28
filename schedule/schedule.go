package schedule

import (
	"context"
	"fmt"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	redisLib "github.com/go-redis/redis/v8"

	"github.com/keepchen/go-sail/v3/utils"
	"github.com/robfig/cron/v3"
)

// CancelFunc cancellation function
//
// Tasks that have not started or are not running are canceled immediately.
// Running tasks are allowed to finish and will not run again.
//
// Calling this method removes the task from the task list.
type CancelFunc func()

// Scheduler scheduler
type Scheduler interface {
	// AlignToClock aligns fixed intervals to the first Unix epoch multiple
	// strictly after registration. For example, EveryMinute registered at
	// 10:03:27 first runs at 10:04:00. RunAfter and RunAt are unaffected.
	// Alignment requires no Redis connection and does not prevent overlap.
	AlignToClock() ContextScheduler
	// WithoutOverlapping prevents task overlap by disallowing concurrent execution
	//
	// Only one execution of a task may be running at a time
	//
	// # Note: this method uses a Redis lock to ensure 'global' uniqueness,
	//
	// so initialize the Redis connection first with redis.InitRedis or
	//
	// redis.InitRedisCluster
	WithoutOverlapping() Scheduler
	// RunOnceImmediately runs once immediately
	//
	// Run once immediately after successful registration, before the scheduled trigger
	//
	// # Note:
	//
	// Still respects WithoutOverlapping (if enabled)
	RunOnceImmediately() Scheduler
	// Every runs at the specified interval
	//
	// Note: interval must be at least 1 millisecond; otherwise it is set to 1 millisecond
	Every(interval time.Duration) (cancel CancelFunc)
	// EverySecond runs every second
	EverySecond() (cancel CancelFunc)
	// EveryFiveSeconds runs every 5 seconds
	EveryFiveSeconds() (cancel CancelFunc)
	// EveryTenSeconds runs every 10 seconds
	EveryTenSeconds() (cancel CancelFunc)
	// EveryFifteenSeconds runs every 15 seconds
	EveryFifteenSeconds() (cancel CancelFunc)
	// EveryTwentySeconds runs every 20 seconds
	EveryTwentySeconds() (cancel CancelFunc)
	// EveryThirtySeconds runs every 30 seconds
	EveryThirtySeconds() (cancel CancelFunc)
	// EveryMinute runs every minute
	EveryMinute() (cancel CancelFunc)
	// EveryFiveMinutes runs every 5 minutes
	EveryFiveMinutes() (cancel CancelFunc)
	// EveryTenMinutes runs every 10 minutes
	EveryTenMinutes() (cancel CancelFunc)
	// EveryFifteenMinutes runs every 15 minutes
	EveryFifteenMinutes() (cancel CancelFunc)
	// EveryTwentyMinutes runs every 20 minutes
	EveryTwentyMinutes() (cancel CancelFunc)
	// EveryThirtyMinutes runs every 30 minutes
	EveryThirtyMinutes() (cancel CancelFunc)
	// Hourly runs every hour
	Hourly() (cancel CancelFunc)
	// EveryFiveHours runs every 5 hours
	EveryFiveHours() (cancel CancelFunc)
	// EveryTenHours runs every 10 hours
	EveryTenHours() (cancel CancelFunc)
	// EveryTwentyHours runs every 20 hours
	EveryTwentyHours() (cancel CancelFunc)
	// Daily runs every day (every 24 hours)
	Daily() (cancel CancelFunc)
	// Weekly runs every week (every 7 days)
	Weekly() (cancel CancelFunc)
	// Monthly runs every month (every 30 days)
	Monthly() (cancel CancelFunc)
	// Yearly runs every year (every 365 days)
	Yearly() (cancel CancelFunc)
	// RunAfter runs after a specified duration
	//
	// # Note
	//
	// This is a one-time task and does not repeat
	RunAfter(delay time.Duration) (cancel CancelFunc)
	// RunAt runs at a specified time
	//
	//Run tasks repeatedly at a specified time
	//
	// crontabExpr supports five- and six-field expressions; omitted seconds default to 0.
	//
	// Format: [second(0-59)] minute(0-59) hour(0-23) day(1-31) month(1-12) weekday(0-6, Sunday is 0).
	// Months and weekdays also support English abbreviations; descriptors such as @daily and @every are supported.
	// LastDayOfMonth is an additional month-end preset; other expressions containing L are not supported.
	RunAt(crontabExpr string) (cancel CancelFunc)
	// TenClockAtWeekday runs at 10:00 every weekday (Monday-Friday)
	TenClockAtWeekday() (cancel CancelFunc)
	// TenClockAtWeekend runs at 10:00 every weekend day (Saturday and Sunday)
	TenClockAtWeekend() (cancel CancelFunc)
	// FirstDayOfMonthly runs on the first day of every month
	FirstDayOfMonthly() (cancel CancelFunc)
	// LastDayOfMonthly runs on the last day of every month
	LastDayOfMonthly() (cancel CancelFunc)
	// FirstDayOfWeek runs at 00:00 every Monday
	FirstDayOfWeek() (cancel CancelFunc)
	// LastDayOfWeek runs at 00:00 every Sunday
	LastDayOfWeek() (cancel CancelFunc)
}

// ContextScheduler adds per-job lease options to Scheduler.
// Set lock options before chaining RunOnceImmediately or a trigger.
type ContextScheduler interface {
	Scheduler
	WithoutOverlappingWithOptions(opts ...utils.LockOption) Scheduler
}

// taskJob task
type taskJob struct {
	name               string
	task               func(context.Context) error
	lockOptions        []utils.LockOption
	lockerKey          string
	runningCount       atomic.Int64
	executing          atomic.Bool
	withoutOverlapping bool
	cancelTaskChan     chan struct{}
	cancelOnce         sync.Once
	ready              chan struct{}
	readyOnce          sync.Once
	runOnceImmediately bool
	alignToClock       bool
}

var _ ContextScheduler = &taskJob{}

type taskJobPool struct {
	mux  *sync.RWMutex
	pool map[string]*taskJob
}

var taskSchedules *taskJobPool

var (
	cronJob       *cron.Cron
	cronStartOnce sync.Once
	initOnce      sync.Once
)

func init() {
	initOnce.Do(func() {
		taskSchedules = &taskJobPool{
			mux:  &sync.RWMutex{},
			pool: make(map[string]*taskJob),
		}
	})
}

func generateJobNameKey(name string) string {
	return fmt.Sprintf("go-sail:task-schedule-locker:%s", utils.Base64().Encode([]byte(name)))
}

var (
	setRedisOnce = &sync.Once{}
	redisClients = make([]redisLib.UniversalClient, 0)
)

// SetRedisClientOnce sets the Redis connection client
func SetRedisClientOnce(client redisLib.UniversalClient) {
	setRedisOnce.Do(func() {
		taskSchedules.mux.Lock()
		defer taskSchedules.mux.Unlock()
		redisClients = []redisLib.UniversalClient{client}
	})
}

// NewJob instantiates a task
//
// name unique task name identifier
//
// task task handler
//
// # Note:
//
// Panics if name is duplicated
func NewJob(name string, task func()) Scheduler {
	return Job(name, task)
}

// Job instantiates a task
//
// name unique task name identifier
//
// task task handler
//
// # Note:
//
// Panics if name is duplicated
func Job(name string, task func()) Scheduler {
	return NewJobWithContext(name, func(context.Context) error {
		task()
		return nil
	})
}

// NewJobWithContext registers a task with a context scoped to each run.
// A lost lease cancels the context. Stopping the schedule lets active work finish.
func NewJobWithContext(name string, task func(context.Context) error) ContextScheduler {
	job := &taskJob{
		name:           name,
		lockerKey:      generateJobNameKey(name),
		task:           task,
		cancelTaskChan: make(chan struct{}),
		ready:          make(chan struct{}),
	}

	taskSchedules.mux.Lock()
	if _, ok := taskSchedules.pool[job.lockerKey]; !ok {
		taskSchedules.pool[job.lockerKey] = job
	} else {
		taskSchedules.mux.Unlock()
		panic(fmt.Errorf("[GO-SAIL] Duplicate schedule, task name: %s", job.name))
	}
	taskSchedules.mux.Unlock()

	return job
}

// WithoutOverlapping skips a trigger while another execution holds the lock.
func (j *taskJob) WithoutOverlapping() Scheduler {
	return j.WithoutOverlappingWithOptions()
}

// WithoutOverlappingWithOptions skips contention and renews the acquired lease.
func (j *taskJob) WithoutOverlappingWithOptions(opts ...utils.LockOption) Scheduler {
	j.withoutOverlapping = true
	j.lockOptions = slices.Clone(opts)
	return j
}

// RunOnceImmediately runs once immediately
//
// # Run once immediately after successful registration, before the scheduled trigger
//
// # Note:
//
// Still respects WithoutOverlapping (if enabled)
func (j *taskJob) RunOnceImmediately() Scheduler {
	j.runOnceImmediately = true

	return j
}

// JobIsRunning checks whether a task is running
func JobIsRunning(jobName string) bool {
	var (
		running = false
		name    = generateJobNameKey(jobName)
	)
	taskSchedules.mux.RLock()
	if job, ok := taskSchedules.pool[name]; ok {
		running = job.runningCount.Load() > 0
	}
	taskSchedules.mux.RUnlock()

	return running
}

// Call starts a task manually
//
// jobName task name
//
// mandatory if true, execute directly without checking for overlap
//
// # Note
//
// The internal function is called synchronously
func Call(jobName string, mandatory bool) {
	var (
		job       *taskJob
		lockerKey = generateJobNameKey(jobName)
	)
	taskSchedules.mux.RLock()
	if jb, ok := taskSchedules.pool[lockerKey]; ok {
		job = jb
	}
	taskSchedules.mux.RUnlock()
	if job == nil {
		fmt.Printf("[GO-SAIL] <Schedule> call job {%s} failed,cause job not registered.\n", jobName)
		return
	}
	job.call(mandatory)
}

// MustCall starts a task manually
//
// jobName task name
//
// mandatory if true, execute directly without checking for overlap
//
// # Note
//
// 1.Panics if jobName is absent from the task list (e.g. not registered or canceled)
//
// 2.The internal function is called synchronously
func MustCall(jobName string, mandatory bool) {
	var (
		job       *taskJob
		lockerKey = generateJobNameKey(jobName)
	)
	taskSchedules.mux.RLock()
	if jb, ok := taskSchedules.pool[lockerKey]; ok {
		job = jb
	}
	taskSchedules.mux.RUnlock()
	if job == nil {
		panic(fmt.Errorf("job name: %s not registered", jobName))
	}
	job.call(mandatory)
}
