package leakybucket

import (
	"testing"
	"time"

	"github.com/example/limitr/clock"
)

func TestLeakyBucketAdmitsAndQueues(t *testing.T) {
	mc := clock.NewMock()
	b := NewWithClock(Config{Capacity: 3, Interval: 100 * time.Millisecond}, mc)

	for i := 0; i < 3; i++ {
		if !b.Allow() {
			t.Fatalf("expected slot %d to be queued", i)
		}
	}
	if b.Allow() {
		t.Fatal("expected full bucket to reject")
	}
	if got := b.Queued(); got != 3 {
		t.Fatalf("Queued = %d, want 3", got)
	}
}

func TestLeakyBucketDrains(t *testing.T) {
	mc := clock.NewMock()
	b := NewWithClock(Config{Capacity: 2, Interval: 100 * time.Millisecond}, mc)

	b.Allow()
	b.Allow()
	mc.Advance(250 * time.Millisecond)
	b.Drain()

	if got := b.Queued(); got != 0 {
		t.Fatalf("Queued after drain = %d, want 0", got)
	}
	if !b.Allow() {
		t.Fatal("expected drained bucket to admit")
	}
}
