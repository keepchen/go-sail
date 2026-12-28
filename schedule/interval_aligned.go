package schedule

import "time"

// AlignToClock changes only the phase of fixed-duration intervals.
func (j *taskJob) AlignToClock() ContextScheduler {
	j.alignToClock = true
	return j
}

// nextAlignedTime returns the next boundary strictly after now. Use Unix time
// rather than time.Truncate's year-one origin for arbitrary intervals like 7m.
func nextAlignedTime(now time.Time, interval time.Duration) time.Time {
	phase := time.Duration(now.UnixNano()) % interval
	if phase < 0 {
		phase += interval
	}
	// Strip the monotonic reading: deadlines must follow wall-clock changes.
	return now.Round(0).Add(interval - phase)
}

type intervalClock struct {
	interval time.Duration
	next     time.Time
}

// due coalesces missed ticks into one execution. Keeping the pending target
// on a backward clock step prevents replaying an already dispatched tick.
func (c *intervalClock) due(now time.Time) bool {
	if now.Before(c.next) {
		return false
	}
	c.next = nextAlignedTime(now, c.interval)
	return true
}

// Timers wait for elapsed time. Recheck long waits for wall-clock jumps.
func (c *intervalClock) delay() time.Duration {
	return min(time.Until(c.next), time.Minute)
}

func (j *taskJob) runAligned(interval time.Duration) CancelFunc {
	clock := intervalClock{interval: interval, next: nextAlignedTime(time.Now(), interval)}
	timer := time.NewTimer(clock.delay())
	j.start()
	go func() {
		defer timer.Stop()
		for {
			select {
			case <-j.cancelTaskChan:
				return
			case <-timer.C:
				if clock.due(time.Now()) {
					go j.trigger()
				}
				timer.Reset(clock.delay())
			}
		}
	}()
	return j.cancel
}
