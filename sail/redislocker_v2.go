package sail

import (
	"time"

	"github.com/keepchen/go-sail/v3/utils"
)

// IRedisLockerV2 supports callback-based locking and explicit leases.
type IRedisLockerV2 = utils.IRedisLockerV2

// Lease represents one acquisition. Always release it when work finishes.
type Lease = utils.Lease

// LockOption configures a single RedisLockerV2 acquisition.
type LockOption = utils.LockOption

// RedisLockerV2 errors retain their original identity for errors.Is.
var (
	ErrLockNotAcquired    = utils.ErrLockNotAcquired
	ErrLockLost           = utils.ErrLockLost
	ErrLockExpired        = utils.ErrLockExpired
	ErrLockReleased       = utils.ErrLockReleased
	ErrLockRenewalFailed  = utils.ErrLockRenewalFailed
	ErrInvalidLockOptions = utils.ErrInvalidLockOptions
)

// WithTTL sets the Redis lease lifetime (default 10s).
func WithTTL(d time.Duration) LockOption { return utils.WithTTL(d) }

// WithRenewalInterval sets the renewal period, at most one third of the TTL.
func WithRenewalInterval(d time.Duration) LockOption { return utils.WithRenewalInterval(d) }

// WithAcquireTimeout bounds the wait for a lock without shortening the business context.
func WithAcquireTimeout(d time.Duration) LockOption { return utils.WithAcquireTimeout(d) }

// RedisLockerV2 provides auto-renewed callbacks and independent lease handles.
// It honors SetRedisClient(client).ForRedisLocker() just like RedisLocker.
func RedisLockerV2() IRedisLockerV2 {
	if redisClientForRedisLocker != nil {
		return utils.RedisLockerV2(redisClientForRedisLocker)
	}
	return utils.RedisLockerV2()
}
