package utils

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"sync"
	"time"

	redisLib "github.com/go-redis/redis/v8"
	"github.com/keepchen/go-sail/v3/lib/redis"
)

var (
	ErrLockNotAcquired    = errors.New("redis lock: key already held")
	ErrLockLost           = errors.New("redis lock: ownership lost")
	ErrLockExpired        = errors.New("redis lock: safety deadline reached")
	ErrLockReleased       = errors.New("redis lock: released")
	ErrLockRenewalFailed  = errors.New("redis lock: renewal unconfirmed")
	ErrInvalidLockOptions = errors.New("redis lock: invalid options")
)

// IRedisLockerV2 automatically renews each lease. Try methods make one acquisition
// attempt. Waiting methods retry contention only, until ctx or WithAcquireTimeout
// expires. Callbacks must honor their context and finish all protected work before
// returning. Cancellation cannot revoke writes: fence critical changes at the store.
type IRedisLockerV2 interface {
	TryAcquire(ctx context.Context, key string, opts ...LockOption) (Lease, error)
	Acquire(ctx context.Context, key string, opts ...LockOption) (Lease, error)
	TryWithLock(ctx context.Context, key string, fn func(context.Context) error, opts ...LockOption) error
	WithLock(ctx context.Context, key string, fn func(context.Context) error, opts ...LockOption) error
}

// Lease belongs to one successful acquisition. Always defer Release, even on
// cancellation. Release is idempotent and uses its own bounded cleanup context.
// Err reports the cancellation cause, including ErrLockReleased on normal release.
type Lease interface {
	Key() string
	Context() context.Context
	Done() <-chan struct{}
	Err() error
	Release() error
}

type lockConfig struct {
	ttl, interval, acquireTimeout time.Duration
}

// LockOption configures one acquisition.
type LockOption func(*lockConfig)

// WithTTL sets the Redis TTL (default 10s, whole milliseconds). The last 20%
// is reserved as a safety margin and unavailable to the caller.
func WithTTL(d time.Duration) LockOption { return func(c *lockConfig) { c.ttl = d } }

// WithRenewalInterval sets the batch period (default min(1s, TTL/4), at most TTL/3).
func WithRenewalInterval(d time.Duration) LockOption { return func(c *lockConfig) { c.interval = d } }

// WithAcquireTimeout bounds acquisition only. Zero uses the caller's deadline.
func WithAcquireTimeout(d time.Duration) LockOption {
	return func(c *lockConfig) { c.acquireTimeout = d }
}

// Keep custom value clients with slices or maps usable as scheduler keys.
type boxedLockClient struct{ redisLib.UniversalClient }

type redisLockerV2 struct{ client redisLib.UniversalClient }

// RedisLockerV2 selects an explicit client, standalone instance or cluster, in
// that order. As with RedisLocker, initialize Redis before using the locker.
func RedisLockerV2(clients ...redisLib.UniversalClient) IRedisLockerV2 {
	var client redisLib.UniversalClient
	switch {
	case len(clients) > 0:
		client = clients[0]
	case redis.GetInstance() != nil:
		client = redis.GetInstance()
	case redis.GetClusterInstance() != nil:
		client = redis.GetClusterInstance()
	}
	if client == nil {
		panic("using redis lock on nil redis instance")
	}
	if !reflect.ValueOf(client).Comparable() {
		client = &boxedLockClient{client}
	}
	return &redisLockerV2{client: client}
}

func (r *redisLockerV2) TryAcquire(ctx context.Context, key string, opts ...LockOption) (Lease, error) {
	return r.acquire(ctx, key, false, opts)
}

func (r *redisLockerV2) Acquire(ctx context.Context, key string, opts ...LockOption) (Lease, error) {
	return r.acquire(ctx, key, true, opts)
}

func (r *redisLockerV2) TryWithLock(ctx context.Context, key string, fn func(context.Context) error, opts ...LockOption) error {
	return r.run(ctx, key, false, fn, opts)
}

func (r *redisLockerV2) WithLock(ctx context.Context, key string, fn func(context.Context) error, opts ...LockOption) error {
	return r.run(ctx, key, true, fn, opts)
}

func (r *redisLockerV2) run(ctx context.Context, key string, wait bool, fn func(context.Context) error, opts []LockOption) (err error) {
	if fn == nil {
		return errors.New("redis lock: nil callback")
	}
	l, err := r.acquire(ctx, key, wait, opts)
	if err != nil {
		return err
	}
	defer func() {
		if e := l.Release(); e != nil && !errors.Is(err, e) {
			if err == nil {
				err = e
			} else {
				err = errors.Join(err, e)
			}
		}
	}()
	if err = l.Err(); err != nil {
		return err
	}
	return fn(l.Context())
}

const lockOpTimeout = 3 * time.Second

func (r *redisLockerV2) acquire(parent context.Context, key string, wait bool, opts []LockOption) (Lease, error) {
	cfg := lockConfig{ttl: 10 * time.Second}
	for _, opt := range opts {
		if opt == nil {
			return nil, ErrInvalidLockOptions
		}
		opt(&cfg)
	}
	if cfg.interval == 0 {
		cfg.interval = min(time.Second, cfg.ttl/4)
	}
	if cfg.ttl < 4*time.Millisecond || cfg.ttl%time.Millisecond != 0 ||
		cfg.interval < time.Millisecond || cfg.interval > cfg.ttl/3 || cfg.acquireTimeout < 0 {
		return nil, ErrInvalidLockOptions
	}
	ctx := parent
	if cfg.acquireTimeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(parent, cfg.acquireTimeout)
		defer cancel()
	}
	for {
		if ctx.Err() != nil {
			return nil, context.Cause(ctx)
		}
		token := lockerValue()
		start := time.Now()
		op, cancel := context.WithTimeout(ctx, min(lockOpTimeout, cfg.ttl-cfg.ttl/5))
		ok, err := r.client.SetNX(op, key, token, cfg.ttl).Result()
		cancel()
		if err != nil {
			if ctx.Err() != nil {
				return nil, context.Cause(ctx)
			}
			return nil, err
		}
		if ok {
			// An acquisition timeout must never become the business deadline.
			business, stop := context.WithCancelCause(parent)
			l := &redisLease{ctx: business, cancel: stop, key: key, token: token, ttl: cfg.ttl,
				group: renewalGroup{client: r.client, interval: cfg.interval},
				until: start.Add(cfg.ttl - cfg.ttl/5)}
			if ctx.Err() != nil {
				stop(context.Cause(ctx))
			}
			if !time.Now().Before(l.until) {
				stop(ErrLockExpired)
			}
			if business.Err() != nil {
				return nil, l.Release()
			}
			l.start()
			if l.Err() != nil {
				return nil, l.Release()
			}
			return l, nil
		}
		if ctx.Err() != nil {
			return nil, context.Cause(ctx)
		}
		if !wait {
			return nil, ErrLockNotAcquired
		}
		select {
		case <-ctx.Done():
			return nil, context.Cause(ctx)
		case <-time.After(100 * time.Millisecond):
		}
	}
}

type redisLease struct {
	ctx        context.Context
	cancel     context.CancelCauseFunc
	key, token string
	ttl        time.Duration
	group      renewalGroup

	mu         sync.Mutex
	until      time.Time
	timer      *time.Timer
	once       sync.Once
	releaseErr error
}

func (l *redisLease) Key() string              { return l.key }
func (l *redisLease) Context() context.Context { return l.ctx }
func (l *redisLease) Done() <-chan struct{}    { return l.ctx.Done() }
func (l *redisLease) Err() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !time.Now().Before(l.until) {
		l.cancel(ErrLockExpired)
	}
	return context.Cause(l.ctx)
}

func (l *redisLease) start() {
	l.mu.Lock()
	l.timer = time.AfterFunc(time.Until(l.until), l.expire)
	l.mu.Unlock()
	registerLease(l)
	context.AfterFunc(l.ctx, func() {
		l.mu.Lock()
		l.timer.Stop()
		l.mu.Unlock()
		unregisterLease(l)
	})
}

// The timer runs independently of Redis I/O. An old timer callback may already
// be running when Reset succeeds at scheduling the next check.
func (l *redisLease) expire() {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.ctx.Err() == nil && !time.Now().Before(l.until) {
		l.cancel(ErrLockExpired)
	}
}

func (l *redisLease) renewed(start time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.ctx.Err() != nil {
		return
	}
	next := start.Add(l.ttl - l.ttl/5)
	now := time.Now()
	if !now.Before(l.until) || !now.Before(next) {
		l.cancel(ErrLockExpired)
		return
	}
	l.until = next
	l.timer.Reset(time.Until(next))
}

func (l *redisLease) Release() error {
	l.once.Do(func() {
		l.expire() // Check the deadline even if timer delivery was delayed.
		l.cancel(ErrLockReleased)
		cause := context.Cause(l.ctx)
		if !errors.Is(cause, ErrLockReleased) {
			l.releaseErr = cause
		}
		ctx, cancel := context.WithTimeout(context.Background(), lockOpTimeout)
		defer cancel()
		n, err := releaseLockScript.Run(ctx, l.group.client, []string{l.key}, l.token).Int64()
		if err != nil {
			l.releaseErr = errors.Join(l.releaseErr, fmt.Errorf("redis lock: release: %w", err))
		}
		if err == nil && n == 0 && l.releaseErr == nil {
			l.releaseErr = ErrLockLost
		}
	})
	return l.releaseErr
}

// Each client/period shares a pipeline loop only while it has live leases.
// Index by handle, never by key: an expired owner cannot unregister its successor.
type renewalGroup struct {
	client   redisLib.UniversalClient
	interval time.Duration
}
type renewalBatch struct {
	leases map[*redisLease]struct{}
	cancel context.CancelFunc
}

var renewalGroups = struct {
	sync.Mutex
	active map[renewalGroup]*renewalBatch
}{active: make(map[renewalGroup]*renewalBatch)}

func registerLease(l *redisLease) {
	renewalGroups.Lock()
	defer renewalGroups.Unlock()
	b := renewalGroups.active[l.group]
	if b == nil {
		ctx, cancel := context.WithCancel(context.Background())
		b = &renewalBatch{leases: make(map[*redisLease]struct{}), cancel: cancel}
		renewalGroups.active[l.group] = b
		go b.run(ctx, l.group)
	}
	b.leases[l] = struct{}{}
}

func unregisterLease(l *redisLease) {
	renewalGroups.Lock()
	defer renewalGroups.Unlock()
	b := renewalGroups.active[l.group]
	if b == nil {
		return
	}
	delete(b.leases, l)
	if len(b.leases) == 0 {
		delete(renewalGroups.active, l.group)
		b.cancel()
	}
}

func (b *renewalBatch) run(ctx context.Context, g renewalGroup) {
	t := time.NewTicker(g.interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			renewalGroups.Lock()
			list := make([]*redisLease, 0, len(b.leases))
			for l := range b.leases {
				list = append(list, l)
			}
			renewalGroups.Unlock()
			renewLeases(ctx, g.client, list)
		}
	}
}

func renewLeases(parent context.Context, client redisLib.UniversalClient, leases []*redisLease) {
	ctx, cancel := context.WithTimeout(parent, lockOpTimeout)
	defer cancel()
	start := time.Now()
	cmds := make(map[*redisLease]*redisLib.Cmd, len(leases))
	_, pipeErr := client.Pipelined(ctx, func(p redisLib.Pipeliner) error {
		for _, l := range leases {
			if l.Err() == nil {
				cmds[l] = p.Eval(ctx, compareAndExpireScript, []string{l.key}, l.token, l.ttl.Milliseconds())
			}
		}
		return nil
	})
	// Fail closed on ambiguous replies. Never infer success from a missing reply.
	for _, l := range leases {
		cmd := cmds[l]
		if cmd == nil {
			if pipeErr != nil {
				l.cancel(fmt.Errorf("%w: %w", ErrLockRenewalFailed, pipeErr))
			}
			continue
		}
		n, err := cmd.Int64()
		switch {
		case err != nil:
			l.cancel(fmt.Errorf("%w: %w", ErrLockRenewalFailed, err))
		case n == 1:
			l.renewed(start)
		case pipeErr != nil:
			l.cancel(fmt.Errorf("%w: %w", ErrLockRenewalFailed, pipeErr))
		default:
			l.cancel(ErrLockLost)
		}
	}
}
