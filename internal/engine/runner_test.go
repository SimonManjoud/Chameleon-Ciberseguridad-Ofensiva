package engine

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"sync/atomic"
	"testing"
	"time"

	"github.com/chamaleon/audit-tool/internal/core"
	"github.com/chamaleon/audit-tool/internal/labtarget"
)

type stubCheck struct{ fn func() }

func (stubCheck) ID() string      { return "stub" }
func (stubCheck) OWASP() string   { return "TEST" }
func (stubCheck) Intrusive() bool { return false }
func (s stubCheck) Run(ctx context.Context, api core.TargetClient, ep core.Endpoint, ids *core.IdentityStore) ([]core.Finding, error) {
	s.fn()
	return nil, nil
}

// R1: 10.000 jobs, goroutines vivas ≤ workers + margen fijo.
func TestWorkerPoolGoroutineBound(t *testing.T) {
	base := int64(runtime.NumGoroutine())
	var maxSeen int64
	ch := stubCheck{fn: func() {
		time.Sleep(20 * time.Microsecond)
		n := int64(runtime.NumGoroutine())
		for {
			old := atomic.LoadInt64(&maxSeen)
			if n <= old || atomic.CompareAndSwapInt64(&maxSeen, old, n) {
				break
			}
		}
	}}
	jobs := make([]job, 10000)
	for i := range jobs {
		jobs[i] = job{key: "k", ep: core.Endpoint{Method: "GET", Path: "/x"}, ch: ch, enqueued: time.Now()}
	}
	results := executeJobs(context.Background(), jobs, 4, nil, nil, nil)
	count := 0
	for range results {
		count++
	}
	if count != 10000 {
		t.Fatalf("se perdieron jobs: %d", count)
	}
	if maxSeen > base+4+8 {
		t.Fatalf("goroutines sin cota: base=%d max=%d", base, maxSeen)
	}
}

func labOpts(t *testing.T, srvURL, dir string) Options {
	t.Setenv("CHAMALEON_PASSWORD_A", "pass_a")
	t.Setenv("CHAMALEON_PASSWORD_B", "pass_b")
	return Options{
		Target: srvURL, Module: "all", Output: dir, Format: "json",
		UserA: "user_a", UserB: "user_b", Seed: 7, Intrusive: true,
		MaxRequests: 500, RateRPS: 1000, Workers: 4, Acceptance: time.Now(),
	}
}

func TestDryRunNoNetwork(t *testing.T) {
	var hits int32
	real := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
	}))
	defer real.Close()
	code, err := Run(context.Background(), Options{Target: real.URL, Module: "all", DryRun: true, Output: t.TempDir()})
	if err != nil || code != 0 {
		t.Fatalf("dry-run: code=%d err=%v", code, err)
	}
	if atomic.LoadInt32(&hits) != 0 {
		t.Fatal("dry-run no debe tocar la red")
	}
}

func TestBudgetStopsScan(t *testing.T) {
	var hits int32
	srv := httptest.NewServer(labtarget.NewMux(true))
	defer srv.Close()
	wrapped := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		srv.Config.Handler.ServeHTTP(w, r)
	}))
	defer wrapped.Close()
	opts := Options{Target: wrapped.URL, Module: "misconfig", Output: t.TempDir(), Seed: 1, MaxRequests: 3, RateRPS: 1000, Acceptance: time.Now()}
	_, err := Run(context.Background(), opts)
	if err != nil {
		t.Fatal(err)
	}
	if atomic.LoadInt32(&hits) > 3 {
		t.Fatalf("presupuesto violado: %d requests", hits)
	}
}

func TestResumeNoDuplicates(t *testing.T) {
	srv := httptest.NewServer(labtarget.NewMux(true))
	defer srv.Close()
	dir := t.TempDir()
	opts := labOpts(t, srv.URL, dir)
	if _, err := Run(context.Background(), opts); err != nil {
		t.Fatal(err)
	}
	count := func() int {
		f, err := os.Open(filepath.Join(dir, "findings.ndjson"))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		n := 0
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			n++
		}
		return n
	}
	first := count()
	opts.Resume = true
	if _, err := Run(context.Background(), opts); err != nil {
		t.Fatal(err)
	}
	if count() != first {
		t.Fatal("resume no debe duplicar hallazgos (R5)")
	}
}

func TestDeterministicIDs(t *testing.T) {
	srv := httptest.NewServer(labtarget.NewMux(true))
	defer srv.Close()
	ids := func(dir string) map[string]bool {
		opts := labOpts(t, srv.URL, dir)
		if _, err := Run(context.Background(), opts); err != nil {
			t.Fatal(err)
		}
		b, _ := os.ReadFile(filepath.Join(dir, "findings.json"))
		var vd struct {
			Findings []core.Finding `json:"findings"`
		}
		if err := json.Unmarshal(b, &vd); err != nil {
			t.Fatal(err)
		}
		m := map[string]bool{}
		for _, f := range vd.Findings {
			m[f.ID] = true
		}
		return m
	}
	a, b := ids(t.TempDir()), ids(t.TempDir())
	if len(a) == 0 || len(a) != len(b) {
		t.Fatal("IDs deben ser deterministas entre corridas (R10)")
	}
	for k := range a {
		if !b[k] {
			t.Fatalf("ID no determinista: %s", k)
		}
	}
}

func TestShutdownWritesCheckpoint(t *testing.T) {
	srv := httptest.NewServer(labtarget.NewMux(true))
	defer srv.Close()
	dir := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // cancelado antes de empezar ⇒ drenaje limpio
	opts := Options{Target: srv.URL, Module: "misconfig", Output: dir, Seed: 1, Acceptance: time.Now()}
	code, err := Run(ctx, opts)
	if err != nil || code != 0 {
		t.Fatalf("shutdown limpio: code=%d err=%v", code, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "checkpoint.json")); err != nil {
		t.Fatal("el apagado ordenado debe escribir checkpoint (R4/R5)")
	}
}

func TestFailOnNone(t *testing.T) {
	srv := httptest.NewServer(labtarget.NewMux(true))
	defer srv.Close()
	opts := labOpts(t, srv.URL, t.TempDir())
	opts.FailOn = "none"
	code, err := Run(context.Background(), opts)
	if err != nil || code != 0 {
		t.Fatal("--fail-on none debe dar exit 0 aunque haya hallazgos")
	}
}
