package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/example/limitr"
	"github.com/example/limitr/tokenbucket"
)

func TestPerClientAllowsThenBlocks(t *testing.T) {
	lim := limitr.PerKey(func() limitr.Limiter {
		return tokenbucket.New(tokenbucket.Config{Capacity: 2, RefillRate: 0})
	})

	h := PerClient(lim, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	for i := 0; i < 2; i++ {
		req := httptest.NewRequest("GET", "/", nil)
		req.RemoteAddr = "10.0.0.1:1234"
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("call %d: got %d, want 200", i, rec.Code)
		}
	}

	req := httptest.NewRequest("GET", "/", nil)
	req.RemoteAddr = "10.0.0.1:1234"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429, got %d", rec.Code)
	}
}

func TestPerClientSeparateClients(t *testing.T) {
	lim := limitr.PerKey(func() limitr.Limiter {
		return tokenbucket.New(tokenbucket.Config{Capacity: 1, RefillRate: 0})
	})

	h := PerClient(lim, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	for _, addr := range []string{"10.0.0.1:1", "10.0.0.2:1", "10.0.0.3:1"} {
		req := httptest.NewRequest("GET", "/", nil)
		req.RemoteAddr = addr
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("client %s: got %d, want 200", addr, rec.Code)
		}
	}
}
