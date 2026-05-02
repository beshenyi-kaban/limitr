// Package limitr provides composable rate-limiting primitives for Go
// servers. It ships token-bucket, sliding-window, and leaky-bucket
// implementations behind a uniform Limiter interface, plus helpers for
// per-key sharding, HTTP middleware, and a deterministic clock for
// tests.
//
// The top-level package exposes the Limiter interface and a PerKey
// helper that turns any single-bucket constructor into a keyed limiter.
// See the algorithm subpackages for the underlying implementations.
package limitr
