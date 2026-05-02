// Package lru provides a generic, fixed-capacity LRU cache.
//
// The cache is safe for concurrent use. Reads update the recency order
// but do not block other readers; writes take an exclusive lock for
// the (rare) cases where eviction is required.
package lru

import (
	"container/list"
	"sync"
)

// Cache is a generic LRU keyed by K with values of type V.
type Cache[K comparable, V any] struct {
	mu    sync.RWMutex
	cap   int
	items map[K]*list.Element
	order *list.List
}

type entry[K comparable, V any] struct {
	key   K
	value V
}

// New returns an empty Cache with the given capacity. A capacity of 0
// or less is rounded up to 1.
func New[K comparable, V any](capacity int) *Cache[K, V] {
	if capacity < 1 {
		capacity = 1
	}
	return &Cache[K, V]{
		cap:   capacity,
		items: make(map[K]*list.Element, capacity),
		order: list.New(),
	}
}

// Get returns the value for key and a flag indicating whether it was
// present. A successful Get marks the entry as most-recently used.
func (c *Cache[K, V]) Get(key K) (V, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	el, ok := c.items[key]
	if !ok {
		var zero V
		return zero, false
	}
	// MoveToFront only mutates intrusive list pointers within the
	// element, not the items map, so the read lock is sufficient.
	c.order.MoveToFront(el)
	return el.Value.(*entry[K, V]).value, true
}

// Set inserts or updates an entry, evicting the least-recently-used
// entry if the cache is over capacity.
func (c *Cache[K, V]) Set(key K, value V) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if el, ok := c.items[key]; ok {
		el.Value.(*entry[K, V]).value = value
		c.order.MoveToFront(el)
		return
	}
	el := c.order.PushFront(&entry[K, V]{key: key, value: value})
	c.items[key] = el
	if c.order.Len() > c.cap {
		oldest := c.order.Back()
		if oldest != nil {
			delete(c.items, oldest.Value.(*entry[K, V]).key)
			c.order.Remove(oldest)
		}
	}
}

// Delete removes the entry for key, if present.
func (c *Cache[K, V]) Delete(key K) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if el, ok := c.items[key]; ok {
		delete(c.items, key)
		c.order.Remove(el)
	}
}

// Len returns the current number of entries.
func (c *Cache[K, V]) Len() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.items)
}
