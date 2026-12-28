package schedule

import "time"

// RunAfter triggers once after delay, in addition to any immediate execution.
func (j *taskJob) RunAfter(delay time.Duration) CancelFunc {
	timer := time.NewTimer(delay)
	j.start()
	go func() {
		defer timer.Stop()
		select {
		case <-timer.C:
			j.trigger()
		case <-j.cancelTaskChan:
		}
	}()
	return j.cancel
}
