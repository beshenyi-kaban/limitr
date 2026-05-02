// Package leakybucket implements a leaky-bucket limiter that smooths
// admitted traffic to a fixed rate.
//
// Where a token bucket admits bursts up to its capacity, a leaky bucket
// admits one request per "drip" — leftover capacity does not stockpile
// beyond the bucket's depth. This makes leakybucket the right choice
// for outbound traffic shaping when a downstream peer has a hard RPS
// ceiling.
package leakybucket

import (
	"sync"
	"time"

	"github.com/example/limitr/clock"
)

// Config configures a LeakyBucket.
type Config struct {
	// Capacity is the maximum number of queued requests the bucket
	// will hold before rejecting new ones.
	Capacity int

	// Interval is the spacing between successive drips. Equivalently,
	// the steady-state admission rate is 1/Interval requests per second.
	Interval time.Duration
}

// LeakyBucket admits one request per drip, up to Capacity queued.
type LeakyBucket struct {
	mu       sync.Mutex
	clock    clock.Clock
	cap      int
	interval time.Duration

	queued    int
	nextDrip  time.Time

	ticker *time.Ticker
	done   chan struct{}
	wg     sync.WaitGroup
}

// New returns a LeakyBucket using the system clock and starts a
// background drain goroutine. Callers must invoke Stop when the bucket
// is no longer needed.
func New(cfg Config) *LeakyBucket {
	b := newBucket(cfg, clock.System())
	b.startWorker()
	return b
}

// NewWithClock returns a LeakyBucket driven by the supplied Clock and
// does not start a background drain goroutine; callers (typically
// tests) are responsible for invoking Drain after advancing the clock.
func NewWithClock(cfg Config, c clock.Clock) *LeakyBucket {
	return newBucket(cfg, c)
}

func newBucket(cfg Config, c clock.Clock) *LeakyBucket {
	if cfg.Capacity < 0 {
		cfg.Capacity = 0
	}
	if cfg.Interval < 0 {
		cfg.Interval = 0
	}
	return &LeakyBucket{
		clock:    c,
		cap:      cfg.Capacity,
		interval: cfg.Interval,
		nextDrip: c.Now().Add(cfg.Interval),
		done:     make(chan struct{}),
	}
}

func (b *LeakyBucket) startWorker() {
	if b.interval <= 0 {
		return
	}
	b.ticker = time.NewTicker(b.interval)
	b.wg.Add(1)
	go func() {
		defer b.wg.Done()
		for {
			select {
			case <-b.done:
				b.ticker.Stop()
				return
			case <-b.ticker.C:
				b.Drain()
			}
		}
	}()
}

// Allow attempts to enqueue one request. It returns true when the
// request was queued (and will be dripped out when its slot arrives)
// and false when the bucket is full.
func (b *LeakyBucket) Allow() bool { return b.AllowN(1) }

// AllowN enqueues n requests atomically.
func (b *LeakyBucket) AllowN(n int) bool {
	if n <= 0 {
		return true
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.drainLocked(b.clock.Now())
	if b.queued+n > b.cap {
		return false
	}
	b.queued += n
	return true
}

// Reserve returns the time until the bucket will admit n more requests.
func (b *LeakyBucket) Reserve(n int) time.Duration {
	if n <= 0 {
		return 0
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	now := b.clock.Now()
	b.drainLocked(now)
	headroom := b.cap - b.queued
	if headroom >= n {
		return 0
	}
	missing := n - headroom
	return b.nextDrip.Add(time.Duration(missing-1) * b.interval).Sub(now)
}

// Drain removes any drips that have come due since the last drain.
func (b *LeakyBucket) Drain() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.drainLocked(b.clock.Now())
}

func (b *LeakyBucket) drainLocked(now time.Time) {
	if b.interval <= 0 || b.queued == 0 {
		return
	}
	for !b.nextDrip.After(now) && b.queued > 0 {
		b.queued--
		b.nextDrip = b.nextDrip.Add(b.interval)
	}
}

// Queued returns the number of requests currently waiting in the bucket.
func (b *LeakyBucket) Queued() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.queued
}

// Stop terminates the background drain goroutine and releases its
// resources. Stop is safe to call multiple times — subsequent calls
// are no-ops.
func (b *LeakyBucket) Stop() {
	close(b.done)
	b.wg.Wait()
}
