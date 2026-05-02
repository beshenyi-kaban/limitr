// Package slidingwindow implements a sliding-window-log limiter.
//
// Every Allow records the call's timestamp; the limiter denies once
// the count of recorded timestamps within the trailing window reaches
// the configured limit. Older timestamps are pruned lazily.
package slidingwindow

import (
	"sync"
	"time"

	"github.com/example/limitr/clock"
)

// Config configures a Window.
type Config struct {
	// Limit is the maximum number of admitted calls per Window.
	Limit int

	// Window is the trailing duration over which Limit is enforced.
	Window time.Duration
}

// Window is a single sliding-window limiter. The zero value is not
// usable; use New or NewWithClock.
type Window struct {
	mu     sync.Mutex
	clock  clock.Clock
	limit  int
	size   time.Duration
	events []time.Time
}

// New returns a Window backed by the system clock.
func New(cfg Config) *Window {
	return NewWithClock(cfg, clock.System())
}

// NewWithClock returns a Window using the supplied Clock.
func NewWithClock(cfg Config, c clock.Clock) *Window {
	if cfg.Limit < 0 {
		cfg.Limit = 0
	}
	if cfg.Window < 0 {
		cfg.Window = 0
	}
	return &Window{
		clock: c,
		limit: cfg.Limit,
		size:  cfg.Window,
	}
}

// Allow admits one call if the window currently holds fewer than Limit
// timestamps.
func (w *Window) Allow() bool { return w.AllowN(1) }

// AllowN admits n calls atomically: either all n succeed or none do.
func (w *Window) AllowN(n int) bool {
	if n <= 0 {
		return true
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	now := w.clock.Now()
	w.prune(now)
	if len(w.events)+n > w.limit {
		return false
	}
	for i := 0; i < n; i++ {
		w.events = append(w.events, now)
	}
	return true
}

// Reserve estimates the time until n more calls will fit in the window.
func (w *Window) Reserve(n int) time.Duration {
	if n <= 0 {
		return 0
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	now := w.clock.Now()
	w.prune(now)
	headroom := w.limit - len(w.events)
	if headroom >= n {
		return 0
	}
	// We need (n - headroom) of the oldest events to fall out of the
	// window. The (n - headroom)-th oldest leaves at events[i] + size.
	idx := n - headroom - 1
	if idx >= len(w.events) {
		// Window can't ever fit n requests.
		return time.Duration(1<<62 - 1)
	}
	return w.events[idx].Add(w.size).Sub(now)
}

// Count returns the number of events currently inside the window.
func (w *Window) Count() int {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.prune(w.clock.Now())
	return len(w.events)
}

// prune drops events that fall outside the trailing window.
// The window covers the closed interval [now-size, now]; any event
// older than now-size has rolled out and must be discarded.
func (w *Window) prune(now time.Time) {
	if w.size <= 0 {
		w.events = w.events[:0]
		return
	}
	cutoff := now.Add(-w.size)
	i := 0
	for i < len(w.events) && !w.events[i].After(cutoff) {
		i++
	}
	if i > 0 {
		w.events = w.events[i:]
	}
}
