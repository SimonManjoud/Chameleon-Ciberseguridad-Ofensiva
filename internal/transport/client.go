package transport

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/chamaleon/audit-tool/internal/safeguards"
)

var ErrBudgetExceeded = errors.New("presupuesto máximo de peticiones superado")

type Config struct {
	RateRPS          float64
	Burst            int
	MaxRetries       int
	MaxResponseBytes int64
	Timeout          time.Duration
	IdleReadTimeout  time.Duration
	MaxRequests      int64
	Seed             int64
	ObserveAttempt   func(time.Duration, bool) // latency to headers (or error); true if HTTP responded
}

func DefaultConfig(seed int64) Config {
	if seed == 0 {
		seed = 1
	}
	return Config{
		RateRPS: 20, Burst: 5, MaxRetries: 2, MaxResponseBytes: 1 << 20,
		Timeout: 15 * time.Second, IdleReadTimeout: 5 * time.Second,
		MaxRequests: 1000, Seed: seed,
	}
}

type Stats struct {
	Requests       int64
	Attempts       int64
	Retries        int64
	BreakerRejects int64
}

type Client struct {
	baseURL *url.URL
	scope   *safeguards.Scope
	hc      *http.Client
	limiter *Limiter
	breaker *Breaker
	cfg     Config
	rng     *rand.Rand
	mu      sync.Mutex
	stats   Stats
}

func NewClient(ctx context.Context, target string, scope *safeguards.Scope, cfg Config) (*Client, error) {
	u, err := url.Parse(target)
	if err != nil {
		return nil, fmt.Errorf("target inválido: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return nil, fmt.Errorf("scheme no soportado: %s", u.Scheme)
	}
	pinnedIP, err := scope.ResolveAndValidate(ctx, target)
	if err != nil {
		return nil, err
	}
	baseHost := u.Hostname()
	c := &Client{
		baseURL: u, scope: scope,
		limiter: NewLimiter(cfg.RateRPS, cfg.Burst),
		breaker: NewBreaker(5, 5*time.Second),
		cfg:     cfg,
		rng:     rand.New(rand.NewSource(cfg.Seed)),
	}
	tr := &http.Transport{
		Proxy: nil,
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			host, port, err := net.SplitHostPort(addr)
			if err != nil {
				return nil, err
			}
			if host == baseHost && pinnedIP != nil {
				addr = net.JoinHostPort(pinnedIP.String(), port) // pin anti-rebinding
			}
			d := net.Dialer{Timeout: 5 * time.Second}
			return d.DialContext(ctx, network, addr)
		},
		MaxIdleConns:          100,
		MaxIdleConnsPerHost:   10,
		MaxConnsPerHost:       16,
		IdleConnTimeout:       30 * time.Second,
		TLSHandshakeTimeout:   5 * time.Second,
		ResponseHeaderTimeout: 10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
		TLSClientConfig: &tls.Config{
			MinVersion:         tls.VersionTLS12, // verificación TLS activada por defecto (§2)
			ClientSessionCache: tls.NewLRUClientSessionCache(64),
		},
	}
	c.hc = &http.Client{Transport: tr, Timeout: cfg.Timeout, CheckRedirect: c.checkRedirect}
	return c, nil
}

func (c *Client) BaseURL() string { return c.baseURL.String() }

func (c *Client) BreakerState() string { return c.breaker.State() }

func (c *Client) MaxBodyBytes() int64 {
	if c.cfg.MaxResponseBytes > 0 {
		return c.cfg.MaxResponseBytes
	}
	return 1 << 20
}

func (c *Client) Stats() Stats {
	return Stats{
		Requests:       atomic.LoadInt64(&c.stats.Requests),
		Attempts:       atomic.LoadInt64(&c.stats.Attempts),
		Retries:        atomic.LoadInt64(&c.stats.Retries),
		BreakerRejects: atomic.LoadInt64(&c.stats.BreakerRejects),
	}
}

func (c *Client) checkRedirect(req *http.Request, via []*http.Request) error {
	if len(via) >= 5 {
		return errors.New("demasiados redirects")
	}
	if req.URL.Host != c.baseURL.Host {
		return fmt.Errorf("redirect fuera del host base: %s", req.URL.Host)
	}
	if _, err := c.scope.ResolveAndValidate(req.Context(), req.URL.String()); err != nil {
		return err
	}
	return nil
}

func (c *Client) Do(ctx context.Context, req *http.Request) (*http.Response, error) {
	if req == nil || req.URL == nil {
		return nil, errors.New("request inválido")
	}
	if req.URL.Host != c.baseURL.Host {
		return nil, fmt.Errorf("request fuera del host base: %s", req.URL.Host)
	}
	atomic.AddInt64(&c.stats.Requests, 1)
	if c.cfg.MaxRequests > 0 && atomic.LoadInt64(&c.stats.Requests) > c.cfg.MaxRequests {
		return nil, ErrBudgetExceeded
	}
	if err := c.limiter.Wait(ctx); err != nil {
		return nil, err
	}
	attempts := 1
	if isIdempotent(req.Method) {
		attempts = c.cfg.MaxRetries + 1
	}
	var resp *http.Response
	var err error
	for attempt := 0; attempt < attempts; attempt++ {
		if !c.breaker.Allow() {
			atomic.AddInt64(&c.stats.BreakerRejects, 1)
			return nil, errors.New("circuit breaker abierto")
		}
		atomic.AddInt64(&c.stats.Attempts, 1)
		if c.cfg.ObserveAttempt == nil {
			resp, err = c.hc.Do(req.WithContext(ctx))
		} else {
			started := time.Now()
			resp, err = c.hc.Do(req.WithContext(ctx))
			c.cfg.ObserveAttempt(time.Since(started), err == nil)
		}
		if err == nil && resp.Body != nil {
			resp.Body = newIdleBody(resp.Body, c.cfg.IdleReadTimeout)
		}
		if err != nil {
			c.breaker.Failure()
			if !isIdempotent(req.Method) || attempt == attempts-1 {
				return nil, err
			}
			atomic.AddInt64(&c.stats.Retries, 1)
			if werr := c.wait(ctx, attempt, ""); werr != nil {
				return nil, werr
			}
			continue
		}
		if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode == http.StatusServiceUnavailable {
			if attempt < attempts-1 {
				ra := resp.Header.Get("Retry-After")
				_, _ = io.Copy(io.Discard, resp.Body)
				_ = resp.Body.Close()
				atomic.AddInt64(&c.stats.Retries, 1)
				if werr := c.wait(ctx, attempt, ra); werr != nil {
					return nil, werr
				}
				continue
			}
			return resp, nil
		}
		if resp.StatusCode >= 500 {
			c.breaker.Failure()
			if isIdempotent(req.Method) && attempt < attempts-1 {
				_, _ = io.Copy(io.Discard, resp.Body)
				_ = resp.Body.Close()
				atomic.AddInt64(&c.stats.Retries, 1)
				if werr := c.wait(ctx, attempt, ""); werr != nil {
					return nil, werr
				}
				continue
			}
			return resp, nil
		}
		c.breaker.Success()
		return resp, nil
	}
	return resp, err
}

func (c *Client) wait(ctx context.Context, attempt int, retryAfter string) error {
	wait := parseRetryAfter(retryAfter)
	if wait <= 0 {
		wait = c.backoff(attempt)
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(wait):
		return nil
	}
}

func (c *Client) backoff(attempt int) time.Duration {
	base := 200 * time.Millisecond << uint(attempt)
	if base > 5*time.Second {
		base = 5 * time.Second
	}
	c.mu.Lock()
	jitter := time.Duration(c.rng.Int63n(int64(base/2 + 1))) // jitter obligatorio (R3)
	c.mu.Unlock()
	return base/2 + jitter
}

func isIdempotent(method string) bool {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return true
	}
	return false
}

func parseRetryAfter(v string) time.Duration {
	if v == "" {
		return 0
	}
	if secs, err := strconv.Atoi(v); err == nil {
		return time.Duration(secs) * time.Second
	}
	if t, err := http.ParseTime(v); err == nil {
		return time.Until(t)
	}
	return 0
}

// idleBody corta una respuesta que gotea bytes: el timer se resetea con cada
// Read productivo; si no llega nada en IdleReadTimeout, cierra el body (R4).
type idleBody struct {
	rc    io.ReadCloser
	timer *time.Timer
	idle  time.Duration
}

func newIdleBody(rc io.ReadCloser, idle time.Duration) io.ReadCloser {
	if idle <= 0 {
		return rc
	}
	b := &idleBody{rc: rc, idle: idle}
	b.timer = time.AfterFunc(idle, func() { _ = rc.Close() })
	return b
}

func (b *idleBody) Read(p []byte) (int, error) {
	n, err := b.rc.Read(p)
	if n > 0 {
		b.timer.Reset(b.idle)
	}
	if err != nil {
		b.timer.Stop()
	}
	return n, err
}

func (b *idleBody) Close() error {
	b.timer.Stop()
	return b.rc.Close()
}
