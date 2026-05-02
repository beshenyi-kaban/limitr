# limitr

A composable rate-limiting toolkit for Go services.

`limitr` ships several independent algorithms behind a small, uniform
`Limiter` interface so that callers can mix and match strategies per
endpoint without rewriting glue code.

## Algorithms

| Package          | Algorithm           | Best for                                 |
|------------------|---------------------|------------------------------------------|
| `tokenbucket`    | Token bucket        | Bursty traffic with a sustained ceiling  |
| `slidingwindow`  | Sliding window log  | Strict per-window quotas (auth, billing) |
| `leakybucket`    | Leaky bucket        | Smoothing outbound traffic to a fixed RPS|

Supporting packages:

- `clock`      — testable wall-clock abstraction.
- `store`      — in-memory keyed store with TTL eviction.
- `lru`        — generic LRU cache used by per-key limiters.
- `middleware` — `net/http` middleware that wires a `Limiter` to a request.

## Quick start

```go
import (
    "net/http"

    "github.com/example/limitr/middleware"
    "github.com/example/limitr/tokenbucket"
)

func main() {
    bucket := tokenbucket.New(tokenbucket.Config{
        Capacity:   100,
        RefillRate: 25, // tokens per second
    })

    mux := http.NewServeMux()
    mux.HandleFunc("/api/", handler)

    http.ListenAndServe(":8080", middleware.PerClient(bucket, mux))
}
```

## Per-key limiting

Each algorithm exposes a single-bucket type. To shard by client, user, or
API key, wrap the constructor in `limitr.PerKey`:

```go
lim := limitr.PerKey(func() limitr.Limiter {
    return tokenbucket.New(tokenbucket.Config{Capacity: 60, RefillRate: 1})
})

if !lim.AllowKey(userID) {
    return errTooManyRequests
}
```

`PerKey` keeps an LRU of recently-seen buckets so that idle keys get
collected automatically; size and TTL are configurable.

## Testing

All algorithms accept a `clock.Clock`. Tests should pass `clock.NewMock`
to drive time deterministically:

```go
mc := clock.NewMock()
b := tokenbucket.NewWithClock(cfg, mc)

mc.Advance(2 * time.Second)
require.True(t, b.Allow())
```

## License

MIT.
