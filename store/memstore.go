// Package store provides a small concurrent in-memory key/value store
// with TTL eviction. It is used internally by the per-key limiter to
// hold metadata that should outlive a single limiter instance.
package store

import (
	"sync"
	"time"

	"github.com/example/limitr/clock"
)

// Item is a stored value with an optional expiry.
type Item struct {
	Value     any
	expiresAt time.Time
}

// MemStore is a concurrent in-memory store with TTL eviction.
type MemStore struct {
	mu    sync.RWMutex
	clock clock.Clock
	items map[string]*Item
}

// New returns an empty MemStore using the system clock.
func New() *MemStore { return NewWithClock(clock.System()) }

// NewWithClock returns an empty MemStore using the supplied Clock.
func NewWithClock(c clock.Clock) *MemStore {
	return &MemStore{
		clock: c,
		items: make(map[string]*Item),
	}
}

// Set stores value under key with the given TTL. A ttl of 0 means the
// item never expires.
func (s *MemStore) Set(key string, value any, ttl time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	item := &Item{Value: value}
	if ttl > 0 {
		item.expiresAt = s.clock.Now().Add(ttl)
	}
	s.items[key] = item
}

// Get fetches the value for key. The bool return is false when the
// item is missing or has expired.
func (s *MemStore) Get(key string) (any, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	item, ok := s.items[key]
	if !ok {
		return nil, false
	}
	if s.expired(item, s.clock.Now()) {
		return nil, false
	}
	return item.Value, true
}

// Delete removes key, returning whether it was present.
func (s *MemStore) Delete(key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.items[key]; !ok {
		return false
	}
	delete(s.items, key)
	return true
}

// Reap removes every expired item. Callers are expected to invoke
// Reap on a schedule that matches the cardinality of their keyspace.
func (s *MemStore) Reap() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.clock.Now()
	n := 0
	for k, item := range s.items {
		if s.expired(item, now) {
			delete(s.items, k)
			n++
		}
	}
	return n
}

// Len returns the number of items currently stored, including any that
// are expired but have not yet been reaped.
func (s *MemStore) Len() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.items)
}

// expired reports whether item is past its TTL. Items written with
// ttl=0 carry a zero expiresAt, signalling "lives forever".
func (s *MemStore) expired(item *Item, now time.Time) bool {
	return now.After(item.expiresAt)
}
