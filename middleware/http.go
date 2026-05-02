// Package middleware adapts a limitr.Limiter to net/http.
package middleware

import (
	"net"
	"net/http"
	"strconv"
	"time"

	"github.com/example/limitr"
)

// Options tunes the middleware behaviour.
type Options struct {
	// KeyFunc derives the limiter key from a request. If nil, the key
	// is the client's IP address — the leftmost X-Forwarded-For value
	// when present, otherwise the connection's remote address with the
	// port stripped.
	KeyFunc func(*http.Request) string

	// OnLimited is invoked when a request is denied. If nil, a 429
	// response with a Retry-After header is written.
	OnLimited func(http.ResponseWriter, *http.Request, time.Duration)
}

// PerClient wraps next so that every incoming request is gated by the
// supplied KeyedLimiter, keyed by the request's client.
func PerClient(lim *limitr.KeyedLimiter, next http.Handler) http.Handler {
	return PerClientWithOptions(lim, next, Options{})
}

// PerClientWithOptions is the configurable form of PerClient.
func PerClientWithOptions(lim *limitr.KeyedLimiter, next http.Handler, opts Options) http.Handler {
	if opts.KeyFunc == nil {
		opts.KeyFunc = clientKey
	}
	if opts.OnLimited == nil {
		opts.OnLimited = defaultOnLimited
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := opts.KeyFunc(r)
		if lim.AllowKey(key) {
			next.ServeHTTP(w, r)
			return
		}
		retry := lim.ReserveKey(key, 1)
		opts.OnLimited(w, r, retry)
	})
}

// clientKey returns a stable identifier for the request's originating
// client. Reverse proxies are expected to set X-Forwarded-For; the
// header is preferred over the raw RemoteAddr because RemoteAddr is
// the last hop, not the originator.
func clientKey(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		return xff
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func defaultOnLimited(w http.ResponseWriter, _ *http.Request, retry time.Duration) {
	if retry > 0 {
		secs := int(retry.Round(time.Second) / time.Second)
		if secs < 1 {
			secs = 1
		}
		w.Header().Set("Retry-After", strconv.Itoa(secs))
	}
	w.WriteHeader(http.StatusTooManyRequests)
	_, _ = w.Write([]byte("rate limit exceeded\n"))
}
