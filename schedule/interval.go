package schedule

import "time"

func (j *taskJob) run(interval time.Duration) CancelFunc {
	interval = max(interval, time.Millisecond)
	if j.alignToClock {
		return j.runAligned(interval)
	}
	ticker := time.NewTicker(interval)
	j.start()
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				go j.trigger()
			case <-j.cancelTaskChan:
				return
			}
		}
	}()
	return j.cancel
}

// Every runs at the specified interval
//
// Note: interval must be at least 1 millisecond; otherwise it is set to 1 millisecond
func (j *taskJob) Every(interval time.Duration) CancelFunc {
	return j.run(interval)
}

// EverySecond runs every second
func (j *taskJob) EverySecond() CancelFunc {
	return j.run(time.Second)
}

// EveryFiveSeconds runs every 5 seconds
func (j *taskJob) EveryFiveSeconds() CancelFunc {
	return j.run(time.Second * 5)
}

// EveryTenSeconds runs every 10 seconds
func (j *taskJob) EveryTenSeconds() CancelFunc {
	return j.run(time.Second * 10)
}

// EveryFifteenSeconds runs every 15 seconds
func (j *taskJob) EveryFifteenSeconds() CancelFunc {
	return j.run(time.Second * 15)
}

// EveryTwentySeconds runs every 20 seconds
func (j *taskJob) EveryTwentySeconds() CancelFunc {
	return j.run(time.Second * 20)
}

// EveryThirtySeconds runs every 30 seconds
func (j *taskJob) EveryThirtySeconds() CancelFunc {
	return j.run(time.Second * 30)
}

// EveryMinute runs every minute
func (j *taskJob) EveryMinute() CancelFunc {
	return j.run(time.Minute)
}

// EveryFiveMinutes runs every 5 minutes
func (j *taskJob) EveryFiveMinutes() CancelFunc {
	return j.run(time.Minute * 5)
}

// EveryFifteenMinutes runs every 15 minutes
func (j *taskJob) EveryFifteenMinutes() CancelFunc {
	return j.run(time.Minute * 15)
}

// EveryTenMinutes runs every 10 minutes
func (j *taskJob) EveryTenMinutes() CancelFunc {
	return j.run(time.Minute * 10)
}

// EveryTwentyMinutes runs every 20 minutes
func (j *taskJob) EveryTwentyMinutes() CancelFunc {
	return j.run(time.Minute * 20)
}

// EveryThirtyMinutes runs every 30 minutes
func (j *taskJob) EveryThirtyMinutes() CancelFunc {
	return j.run(time.Minute * 30)
}

// Hourly runs every hour
func (j *taskJob) Hourly() CancelFunc {
	return j.run(time.Hour)
}

// EveryFiveHours runs every 5 hours
func (j *taskJob) EveryFiveHours() CancelFunc {
	return j.run(time.Hour * 5)
}

// EveryTenHours runs every 10 hours
func (j *taskJob) EveryTenHours() CancelFunc {
	return j.run(time.Hour * 10)
}

// EveryTwentyHours runs every 20 hours
func (j *taskJob) EveryTwentyHours() CancelFunc {
	return j.run(time.Hour * 20)
}

// Daily runs every day (every 24 hours)
func (j *taskJob) Daily() CancelFunc {
	return j.run(time.Hour * 24)
}

// Weekly runs every week (every 7 days)
func (j *taskJob) Weekly() CancelFunc {
	return j.run(time.Hour * 24 * 7)
}

// Monthly runs every month (every 30 days)
func (j *taskJob) Monthly() CancelFunc {
	return j.run(time.Hour * 24 * 30)
}

// Yearly runs every year (every 365 days)
func (j *taskJob) Yearly() CancelFunc {
	return j.run(time.Hour * 24 * 365)
}
