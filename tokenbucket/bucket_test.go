package tokenbucket

import (
	"testing"
	"time"

	"github.com/example/limitr/clock"
)

func TestAllowDrainsBucket(t *testing.T) {
	mc := clock.NewMock()
	b := NewWithClock(Config{Capacity: 3, RefillRate: 1}, mc)

	for i := 0; i < 3; i++ {
		if !b.Allow() {
			t.Fatalf("expected initial token %d to be admitted", i)
		}
	}
	if b.Allow() {
		t.Fatal("expected drained bucket to deny")
	}
}

func TestRefillFromEmpty(t *testing.T) {
	mc := clock.NewMock()
	b := NewWithClock(Config{Capacity: 5, RefillRate: 5}, mc)

	for i := 0; i < 5; i++ {
		b.Allow()
	}
	if b.Allow() {
		t.Fatal("bucket should be empty")
	}

	mc.Advance(time.Second)
	for i := 0; i < 5; i++ {
		if !b.Allow() {
			t.Fatalf("expected refilled token %d to be admitted", i)
		}
	}
}

func TestReserveDuration(t *testing.T) {
	mc := clock.NewMock()
	b := NewWithClock(Config{Capacity: 1, RefillRate: 2}, mc)

	if got := b.Reserve(1); got != 0 {
		t.Fatalf("Reserve on full bucket = %v, want 0", got)
	}
	b.Allow() // drain the lone token

	got := b.Reserve(1)
	want := 500 * time.Millisecond
	if got != want {
		t.Fatalf("Reserve = %v, want %v", got, want)
	}
}
