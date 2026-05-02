// Package tokenbucket implements a classic token-bucket rate limiter.
//
// A bucket has a fixed Capacity (the largest burst it will admit) and a
// RefillRate measured in tokens per second. Each call to Allow consumes
// one token if available; tokens are accrued continuously between
// calls.
package tokenbucket

import (
	"math"
	"sync"
	"time"

	"github.com/example/limitr/clock"
)

// Config configures a Bucket.
type Config struct {
	// Capacity is the maximum number of tokens the bucket holds. It
	// also caps the largest burst the limiter will admit.
	Capacity int

	// RefillRate is the steady-state rate at which the bucket refills,
	// expressed in tokens per second. Fractional rates are supported.
	RefillRate float64
}

// Bucket is a single token bucket. The zero value is not usable; use
// New or NewWithClock.
type Bucket struct {
	mu         sync.Mutex
	clock      clock.Clock
	capacity   float64
	rate       float64
	tokens     float64
	lastRefill time.Time
}

// New returns a Bucket backed by the system clock and filled to
// Capacity.
func New(cfg Config) *Bucket {
	return NewWithClock(cfg, clock.System())
}

// NewWithClock returns a Bucket using the supplied Clock. Useful for
// tests.
func NewWithClock(cfg Config, c clock.Clock) *Bucket {
	if cfg.Capacity < 0 {
		cfg.Capacity = 0
	}
	if cfg.RefillRate < 0 {
		cfg.RefillRate = 0
	}
	return &Bucket{
		clock:      c,
		capacity:   float64(cfg.Capacity),
		rate:       cfg.RefillRate,
		tokens:     float64(cfg.Capacity),
		lastRefill: c.Now(),
	}
}

// Allow consumes one token if available and reports whether the call
// should proceed.
func (b *Bucket) Allow() bool { return b.AllowN(1) }

// AllowN consumes n tokens if available.
func (b *Bucket) AllowN(n int) bool {
	if n <= 0 {
		return true
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.refill()
	if b.tokens < float64(n) {
		return false
	}
	b.tokens -= float64(n)
	return true
}

// Reserve returns the time the caller must wait before n tokens will
// be available. A zero duration means n tokens are available now.
func (b *Bucket) Reserve(n int) time.Duration {
	if n <= 0 {
		return 0
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.refill()
	missing := float64(n) - b.tokens
	if missing <= 0 {
		return 0
	}
	if b.rate <= 0 {
		// No refill; the caller will never be admitted.
		return time.Duration(math.MaxInt64)
	}
	seconds := missing / b.rate
	return time.Duration(seconds * float64(time.Second))
}

// Tokens returns the current token count, primarily for observability.
func (b *Bucket) Tokens() float64 {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.refill()
	return b.tokens
}

// refill advances the bucket's token count to reflect time elapsed
// since the last refill. Caller must hold b.mu.
func (b *Bucket) refill() {
	now := b.clock.Now()
	elapsed := now.Sub(b.lastRefill).Seconds()
	if elapsed <= 0 {
		return
	}
	added := elapsed * b.rate
	b.tokens = math.Min(b.tokens+added, b.capacity)
	// Only roll lastRefill forward when we actually accrued at least
	// one token; otherwise sub-tick callers would lose the fractional
	// remainder between refills.
	if added >= 1 {
		b.lastRefill = now
	}
}
