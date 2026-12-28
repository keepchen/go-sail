package sail_test

import (
	"context"
	"testing"
	"time"

	"github.com/keepchen/go-sail/v3/sail"
)

func TestScheduleWithContext(t *testing.T) {
	started := make(chan context.Context, 1)
	cancel := sail.ScheduleWithContext(t.Name(), func(ctx context.Context) error {
		started <- ctx
		return nil
	}).RunAfter(0)
	defer cancel()
	select {
	case ctx := <-started:
		select {
		case <-ctx.Done():
		case <-time.After(time.Second):
			t.Fatal("execution context leaked")
		}
	case <-time.After(time.Second):
		t.Fatal("callback did not run")
	}
}

func ExampleScheduleWithContext() {
	// Configure the schedule Redis client before registering the job.
	cancel := sail.ScheduleWithContext("settlement", func(ctx context.Context) error {
		// Pass ctx to the database or HTTP client.
		return ctx.Err()
	}).WithoutOverlappingWithOptions(
		sail.WithTTL(30*time.Second),
		sail.WithRenewalInterval(5*time.Second),
	).EveryMinute()
	defer cancel()
}
