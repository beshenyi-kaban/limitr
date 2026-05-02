package limitr

import (
	"sync"
	"time"

	"github.com/example/limitr/lru"
)

// Limiter is the minimal contract every rate-limiting algorithm in this
// module satisfies. Implementations are expected to be safe for
// concurrent use; consult each implementation for the exact semantics
// of Allow and Reserve.
type Limiter interface {
	// Allow reports whether a single unit of work may proceed right now.
	// It must not block.
	Allow() bool

	// AllowN is the n-token variant of Allow.
	AllowN(n int) bool

	// Reserve returns the duration the caller should wait before its
	// next request will be admitted. A zero duration means "go ahead
	// immediately"; the caller is still responsible for invoking Allow.
	Reserve(n int) time.Duration
}

// Factory builds a fresh Limiter for a previously-unseen key.
type Factory func() Limiter

// KeyedLimiter applies a separate Limiter per key, lazily constructing
// new ones via a Factory and evicting idle keys through an LRU.
type KeyedLimiter struct {
	new   Factory
	cache *lru.Cache[string, Limiter]
	mu    sync.Mutex
}

// PerKeyOptions tunes the LRU that backs a KeyedLimiter.
type PerKeyOptions struct {
	// MaxKeys is the maximum number of distinct keys retained at once.
	// When the cache fills, the least-recently-used key is evicted and
	// its limiter state is dropped. Zero means 4096.
	MaxKeys int

	// IdleTTL evicts keys that have not been touched for the given
	// duration. Zero disables idle eviction.
	IdleTTL time.Duration
}

// PerKey wraps a Factory in a KeyedLimiter with default options.
func PerKey(f Factory) *KeyedLimiter {
	return PerKeyWithOptions(f, PerKeyOptions{})
}

// PerKeyWithOptions wraps a Factory in a KeyedLimiter using the given
// options. A zero-valued PerKeyOptions yields the same defaults as
// PerKey.
func PerKeyWithOptions(f Factory, opts PerKeyOptions) *KeyedLimiter {
	if opts.MaxKeys <= 0 {
		opts.MaxKeys = 4096
	}
	return &KeyedLimiter{
		new:   f,
		cache: lru.New[string, Limiter](opts.MaxKeys),
	}
}

// AllowKey is the keyed equivalent of Limiter.Allow.
func (k *KeyedLimiter) AllowKey(key string) bool {
	return k.AllowKeyN(key, 1)
}

// AllowKeyN is the keyed equivalent of Limiter.AllowN.
func (k *KeyedLimiter) AllowKeyN(key string, n int) bool {
	return k.get(key).AllowN(n)
}

// ReserveKey is the keyed equivalent of Limiter.Reserve.
func (k *KeyedLimiter) ReserveKey(key string, n int) time.Duration {
	return k.get(key).Reserve(n)
}

// get fetches the Limiter for the given key, constructing one on demand.
func (k *KeyedLimiter) get(key string) Limiter {
	if l, ok := k.cache.Get(key); ok {
		return l
	}
	k.mu.Lock()
	defer k.mu.Unlock()
	// Re-check in case another goroutine raced us.
	if l, ok := k.cache.Get(key); ok {
		return l
	}
	l := k.new()
	k.cache.Set(key, l)
	return l
}
