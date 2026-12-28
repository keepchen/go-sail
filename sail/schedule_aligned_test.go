package sail_test

import (
	"context"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/keepchen/go-sail/v3/sail"
	"github.com/stretchr/testify/require"
)

func TestScheduleAlignToClock(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		time.Sleep(27 * time.Second)
		var ticks, delays atomic.Int64
		cancel := sail.ScheduleWithContext(t.Name(), func(ctx context.Context) error {
			ticks.Add(1)
			return ctx.Err()
		}).AlignToClock().RunOnceImmediately().EveryMinute()
		defer cancel()
		after := sail.Schedule(t.Name()+"delay", func() { delays.Add(1) }).AlignToClock().RunAfter(time.Minute)
		defer after()
		time.Sleep(33 * time.Second)
		synctest.Wait()
		require.EqualValues(t, 2, ticks.Load())
		require.Zero(t, delays.Load())
		time.Sleep(27 * time.Second)
		synctest.Wait()
		require.EqualValues(t, 1, delays.Load())
	})
}
