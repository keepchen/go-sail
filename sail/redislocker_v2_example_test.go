package sail_test

import (
	"context"
	"errors"
	"time"

	"github.com/keepchen/go-sail/v3/sail"
)

func ExampleRedisLockerV2() {
	// Initialize Redis before acquiring a lease.
	opts := []sail.LockOption{
		sail.WithTTL(30 * time.Second),
		sail.WithRenewalInterval(5 * time.Second),
		sail.WithAcquireTimeout(2 * time.Second),
	}
	err := sail.RedisLockerV2().TryWithLock(context.Background(), "order:42", func(ctx context.Context) error {
		// Pass ctx to the protected operation.
		return ctx.Err()
	}, opts...)
	if errors.Is(err, sail.ErrLockNotAcquired) {
		// Another worker holds the lock.
		return
	}
	if err != nil {
		panic(err)
	}
}
