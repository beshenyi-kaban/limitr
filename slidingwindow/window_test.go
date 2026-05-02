package slidingwindow

import (
	"testing"
	"time"

	"github.com/example/limitr/clock"
)

func TestWindowAdmitsUpToLimit(t *testing.T) {
	mc := clock.NewMock()
	w := NewWithClock(Config{Limit: 3, Window: time.Second}, mc)

	for i := 0; i < 3; i++ {
		if !w.Allow() {
			t.Fatalf("expected event %d to be admitted", i)
		}
	}
	if w.Allow() {
		t.Fatal("expected fourth event in the same window to be denied")
	}
}

func TestWindowSlides(t *testing.T) {
	mc := clock.NewMock()
	w := NewWithClock(Config{Limit: 2, Window: time.Second}, mc)

	w.Allow()
	mc.Advance(400 * time.Millisecond)
	w.Allow()
	if w.Allow() {
		t.Fatal("expected limiter to be at capacity")
	}

	// Advance well past the first event so it leaves the window.
	mc.Advance(700 * time.Millisecond)
	if !w.Allow() {
		t.Fatal("expected window to slide and admit a new event")
	}
}
