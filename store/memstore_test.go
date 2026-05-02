package store

import (
	"testing"
	"time"

	"github.com/example/limitr/clock"
)

func TestSetGet(t *testing.T) {
	mc := clock.NewMock()
	s := NewWithClock(mc)

	s.Set("k", "v", time.Minute)
	v, ok := s.Get("k")
	if !ok || v.(string) != "v" {
		t.Fatalf("Get = (%v,%v), want (v,true)", v, ok)
	}
}

func TestExpiry(t *testing.T) {
	mc := clock.NewMock()
	s := NewWithClock(mc)

	s.Set("k", "v", 100*time.Millisecond)
	mc.Advance(50 * time.Millisecond)
	if _, ok := s.Get("k"); !ok {
		t.Fatal("expected key to still be live")
	}

	mc.Advance(100 * time.Millisecond)
	if _, ok := s.Get("k"); ok {
		t.Fatal("expected key to be expired")
	}
}

func TestReap(t *testing.T) {
	mc := clock.NewMock()
	s := NewWithClock(mc)

	s.Set("a", 1, 10*time.Millisecond)
	s.Set("b", 2, time.Hour)
	mc.Advance(100 * time.Millisecond)

	if n := s.Reap(); n != 1 {
		t.Fatalf("Reap = %d, want 1", n)
	}
	if _, ok := s.Get("b"); !ok {
		t.Fatal("expected b to remain")
	}
}
