package transport

import (
	"context"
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
	MaxRequests      int64
	Seed             int64
}

func DefaultConfig(seed int64) Config {
	if seed == 0 {
		seed = 1
	}
	return Config{
		RateRPS:          20,
		Burst:            5,
		MaxRetries:       2,
		MaxResponseBytes: 1 << 20,
		Timeout:          15 * time.Second,
		MaxRequests:      1000,
		Seed:             seed,
	}
}

type Client struct {
	baseURL  *url.URL
	scope    *safeguards.Scope
	hc       *http.Client
	limiter  *Limiter
	breaker  *Breaker
	cfg      Config
	rng      *rand.Rand
	mu       sync.Mutex
	requests int64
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
		baseURL: u,
		scope:   scope,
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
				addr = net.JoinHostPort(pinnedIP.String(), port)
			}
			d := net.Dialer{Timeout: 5 * time.Second}
			return d.DialContext(ctx, network, addr)
		},
		MaxIdleConns:          100,
		MaxIdleConnsPerHost:   10,
		IdleConnTimeout:       30 * time.Second,
		TLSHandshakeTimeout:   5 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
	}

	c.hc = &http.Client{
		Transport:     tr,
		Timeout:       cfg.Timeout,
		CheckRedirect: c.checkRedirect,
	}

	return c, nil
}

func (c *Client) BaseURL() string {
	return c.baseURL.String()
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

	if c.cfg.MaxRequests > 0 {
		current := atomic.AddInt64(&c.requests, 1)
		if current > c.cfg.MaxRequests {
			return nil, ErrBudgetExceeded
		}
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
			return nil, errors.New("circuit breaker abierto")
		}

		resp, err = c.hc.Do(req.WithContext(ctx))
		if err != nil {
			c.breaker.Failure()
			if !isIdempotent(req.Method) || attempt == attempts-1 {
				return nil, err
			}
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
	jitter := time.Duration(c.rng.Int63n(int64(base/2 + 1)))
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
