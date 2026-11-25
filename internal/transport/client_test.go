package transport

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/chamaleon/audit-tool/internal/safeguards"
)

func newClient(t *testing.T, base string, cfg Config) *Client {
	t.Helper()
	c, err := NewClient(context.Background(), base, safeguards.DefaultLabScope(), cfg)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	return c
}

func TestRetryOnlyIdempotent(t *testing.T) {
	var gets, posts int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			atomic.AddInt32(&posts, 1)
		} else {
			atomic.AddInt32(&gets, 1)
		}
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()
	cfg := DefaultConfig(1)
	cfg.MaxRetries = 2
	cfg.RateRPS = 1000
	c := newClient(t, srv.URL, cfg)

	req, _ := http.NewRequest(http.MethodGet, srv.URL+"/x", nil)
	_, _ = c.Do(context.Background(), req)
	if atomic.LoadInt32(&gets) != 3 {
		t.Fatalf("GET debe reintentar 3 veces, fue %d", gets)
	}

	req, _ = http.NewRequest(http.MethodPost, srv.URL+"/x", nil)
	_, _ = c.Do(context.Background(), req)
	if atomic.LoadInt32(&posts) != 1 {
		t.Fatalf("POST NUNCA debe reintentarse, fue %d", posts)
	}
}

func TestRetryAfterSecondsRespected(t *testing.T) {
	var n int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&n, 1) == 1 {
			w.Header().Set("Retry-After", "1")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()
	cfg := DefaultConfig(1)
	cfg.RateRPS = 1000
	c := newClient(t, srv.URL, cfg)
	req, _ := http.NewRequest(http.MethodGet, srv.URL+"/x", nil)
	start := time.Now()
	resp, err := c.Do(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if time.Since(start) < time.Second {
		t.Fatal("debe respetar Retry-After: 1s")
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status final %d", resp.StatusCode)
	}
}

func TestIdleReadTimeoutCutsDrip(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusOK)
		fl := w.(http.Flusher)
		_, _ = w.Write([]byte("a"))
		fl.Flush()
		time.Sleep(3 * time.Second) // gotea: supera el idle de 300ms
		_, _ = w.Write([]byte("b"))
		fl.Flush()
	}))
	defer srv.Close()
	cfg := DefaultConfig(1)
	cfg.IdleReadTimeout = 300 * time.Millisecond
	cfg.Timeout = 10 * time.Second
	cfg.RateRPS = 1000
	c := newClient(t, srv.URL, cfg)
	req, _ := http.NewRequest(http.MethodGet, srv.URL+"/drip", nil)
	resp, err := c.Do(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	start := time.Now()
	_, err = io.ReadAll(resp.Body)
	if err == nil {
		t.Fatal("la respuesta que gotea debe cortarse por idle timeout")
	}
	if time.Since(start) > 2*time.Second {
		t.Fatal("el corte idle debe ocurrir pronto, no esperar al timeout total")
	}
}

func TestRedirectOutOfScopeBlocked(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "http://example.com/", http.StatusFound)
	}))
	defer srv.Close()
	c := newClient(t, srv.URL, DefaultConfig(1))
	req, _ := http.NewRequest(http.MethodGet, srv.URL+"/r", nil)
	if _, err := c.Do(context.Background(), req); err == nil {
		t.Fatal("redirect fuera de scope debe bloquearse")
	}
}

func TestBudgetExceeded(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) }))
	defer srv.Close()
	cfg := DefaultConfig(1)
	cfg.MaxRequests = 2
	cfg.RateRPS = 1000
	c := newClient(t, srv.URL, cfg)
	for i := 0; i < 2; i++ {
		req, _ := http.NewRequest(http.MethodGet, srv.URL+"/x", nil)
		resp, err := c.Do(context.Background(), req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
	}
	req, _ := http.NewRequest(http.MethodGet, srv.URL+"/x", nil)
	if _, err := c.Do(context.Background(), req); err != ErrBudgetExceeded {
		t.Fatalf("esperaba ErrBudgetExceeded, got %v", err)
	}
}
