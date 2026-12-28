package schedule

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestRunAfter(t *testing.T) {
	for _, locked := range []bool{false, true} {
		name := "delay"
		if locked {
			name = "delay-locked"
		}
		t.Run(name, func(t *testing.T) {
			m := scheduleRedis(t)
			ran := make(chan struct{})
			job := NewJob(t.Name(), func() { close(ran) })
			if locked {
				job.WithoutOverlapping()
			}
			cancel := job.RunAfter(time.Millisecond)
			defer cancel()
			waitScheduleSignal(t, ran)
			require.Eventually(t, func() bool { return !m.Exists(generateJobNameKey(t.Name())) && !JobIsRunning(t.Name()) }, time.Second, time.Millisecond)
			cancel() // Must also work after the one-shot timer has fired.
			require.Panics(t, func() { MustCall(t.Name(), true) })
		})
	}
	cancel := NewJob(t.Name(), func() { t.Error("canceled timer ran") }).RunAfter(time.Hour)
	cancel()
	require.Panics(t, func() { MustCall(t.Name(), true) })
}
