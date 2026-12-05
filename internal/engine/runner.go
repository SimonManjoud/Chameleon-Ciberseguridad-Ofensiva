package engine

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/chamaleon/audit-tool/internal/checks"
	"github.com/chamaleon/audit-tool/internal/config"
	"github.com/chamaleon/audit-tool/internal/core"
	"github.com/chamaleon/audit-tool/internal/discovery"
	"github.com/chamaleon/audit-tool/internal/evidence"
	"github.com/chamaleon/audit-tool/internal/metrics"
	"github.com/chamaleon/audit-tool/internal/remediation"
	"github.com/chamaleon/audit-tool/internal/report"
	"github.com/chamaleon/audit-tool/internal/safeguards"
	"github.com/chamaleon/audit-tool/internal/transport"
)

type Options struct {
	Target      string
	Spec        string
	Module      string
	Output      string
	Format      string
	UserA       string
	UserB       string
	Seed        int64
	RateRPS     float64
	MaxRequests int64
	MaxDuration time.Duration
	Acceptance  time.Time
	Intrusive   bool
	FailOn      string
	DryRun      bool
	Resume      bool
	Baseline    string
	AllowCIDRs  []string
	Workers     int
	AllowHosts  []string
	Observer    Observer
}

type job struct {
	key      string
	ep       core.Endpoint
	ch       core.Check
	enqueued time.Time
}

type jobResult struct {
	job       job
	findings  []core.Finding
	err       error
	queueWait time.Duration
	runTime   time.Duration
	started   bool
}

// executeJobs: worker pool ACOTADO con colas acotadas y backpressure (R1).
// Goroutines vivas = workers + productor + cerrador. Nunca una por endpoint.
func executeJobs(ctx context.Context, jobs []job, workers int, api core.TargetClient, ids *core.IdentityStore, observer Observer) <-chan jobResult {
	if workers <= 0 {
		workers = 4
	}
	jobsCh := make(chan job, workers*2)
	results := make(chan jobResult, workers*2)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobsCh {
				if ctx.Err() != nil {
					results <- jobResult{job: j, err: ctx.Err()}
					continue
				}
				checkClient := api
				if observer != nil {
					checkClient = observedClient{TargetClient: api, endpoint: j.ep, observer: observer}
				}
				start := time.Now()
				fs, err := j.ch.Run(ctx, checkClient, j.ep, ids)
				results <- jobResult{job: j, findings: fs, err: err, queueWait: start.Sub(j.enqueued), runTime: time.Since(start), started: true}
			}
		}()
	}
	go func() {
		defer close(jobsCh)
		for _, j := range jobs {
			select {
			case jobsCh <- j:
			case <-ctx.Done():
				return
			}
		}
	}()
	go func() { wg.Wait(); close(results) }()
	return results
}

type checkpoint struct {
	Seed      int64     `json:"seed"`
	Target    string    `json:"target,omitempty"`
	Module    string    `json:"module,omitempty"`
	SpecHash  string    `json:"spec_hash,omitempty"`
	Completed []string  `json:"completed"`
	UpdatedAt time.Time `json:"updated_at"`
}

func loadCheckpoint(path string) (*checkpoint, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("no hay checkpoint en %s: %w", path, err)
	}
	var cp checkpoint
	if err := json.Unmarshal(b, &cp); err != nil {
		return nil, err
	}
	return &cp, nil
}

func writeCheckpoint(path string, cp checkpoint) error {
	sort.Strings(cp.Completed)
	b, err := json.MarshalIndent(cp, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func activeChecks(module string, intrusive bool) []core.Check {
	var out []core.Check
	for _, ch := range checks.NewSuite(module).Checks() {
		if ch.Intrusive() && !intrusive {
			continue // §2: intrusivos solo con flag explícito
		}
		out = append(out, ch)
	}
	return out
}

func parseFormats(format string) []string {
	format = strings.ToLower(format)
	if strings.Contains(format, "all") {
		return []string{"json", "html", "sarif", "junit"}
	}
	var out []string
	for _, f := range strings.Split(format, ",") {
		switch f = strings.TrimSpace(f); f {
		case "json", "html", "sarif", "junit":
			out = append(out, f)
		}
	}
	if len(out) == 0 {
		out = []string{"json"}
	}
	return out
}

func validateIdentities(active []core.Check, ids *core.IdentityStore) error {
	for _, ch := range active {
		switch ch.ID() {
		case "bola":
			if ids.UserA == nil || ids.UserA.Token == "" || ids.UserB == nil || ids.UserB.Token == "" {
				return fmt.Errorf("identidades incompletas para BOLA: configure CHAMALEON_TOKEN_A/B o CHAMALEON_PASSWORD_A/B (secretos solo por entorno)")
			}
		case "auth":
			if ids.UserA == nil || ids.UserA.Token == "" {
				return fmt.Errorf("identidad A incompleta para auth: configure CHAMALEON_TOKEN_A o CHAMALEON_PASSWORD_A")
			}
		}
	}
	return nil
}

func needsResources(active []core.Check) bool {
	for _, ch := range active {
		if ch.ID() == "bola" {
			return true
		}
	}
	return false
}

func severityRank(s core.Severity) int {
	switch s {
	case core.SeverityCritical:
		return 4
	case core.SeverityHigh:
		return 3
	case core.SeverityMedium:
		return 2
	default:
		return 1
	}
}

func shortHash(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:8])
}

func toolVersion() string {
	if bi, ok := debug.ReadBuildInfo(); ok && bi.Main.Version != "" && bi.Main.Version != "(devel)" {
		return bi.Main.Version
	}
	return "0.1.0-dev"
}

func dryRun(opts Options, active []core.Check, formats []string) (int, error) {
	type planCheck struct {
		ID        string `json:"id"`
		OWASP     string `json:"owasp"`
		Intrusive bool   `json:"intrusive"`
	}
	plan := struct {
		Mode             string      `json:"mode"`
		Target           string      `json:"target"`
		Module           string      `json:"module"`
		Checks           []planCheck `json:"checks"`
		IntrusiveEnabled bool        `json:"intrusive_enabled"`
		Formats          []string    `json:"formats"`
		Output           string      `json:"output"`
		Seed             int64       `json:"seed"`
		Workers          int         `json:"workers"`
		Budgets          struct {
			MaxRequests int64   `json:"max_requests"`
			MaxDuration string  `json:"max_duration"`
			RateRPS     float64 `json:"rate_rps"`
		} `json:"budgets"`
		Scope struct {
			AllowedHosts []string `json:"allowed_hosts"`
			AllowedCIDRs []string `json:"allowed_cidrs"`
		} `json:"scope"`
	}{
		Mode: "dry-run", Target: opts.Target, Module: opts.Module,
		IntrusiveEnabled: opts.Intrusive, Formats: formats, Output: opts.Output,
		Seed: opts.Seed, Workers: opts.Workers,
	}
	plan.Budgets.MaxRequests = opts.MaxRequests
	plan.Budgets.MaxDuration = opts.MaxDuration.String()
	plan.Budgets.RateRPS = opts.RateRPS
	plan.Scope.AllowedHosts = []string{"127.0.0.1", "localhost", "::1"}
	plan.Scope.AllowedCIDRs = opts.AllowCIDRs
	for _, ch := range active {
		plan.Checks = append(plan.Checks, planCheck{ch.ID(), ch.OWASP(), ch.Intrusive()})
	}
	b, _ := json.MarshalIndent(plan, "", "  ")
	fmt.Println(string(b)) // stdout = datos (R9); sin DNS ni red
	return 0, nil
}

func loadBaselineKeys(path string) (map[string]bool, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var vd report.ViewData
	if err := json.Unmarshal(b, &vd); err != nil {
		return nil, err
	}
	keys := map[string]bool{}
	for _, f := range vd.Findings {
		keys[f.DedupKey()] = true
	}
	return keys, nil
}

func Run(ctx context.Context, opts Options) (int, error) {
	started := time.Now()
	if opts.Output == "" {
		opts.Output = "reports"
	}
	if opts.Format == "" {
		opts.Format = "json"
	}
	if opts.Seed == 0 {
		opts.Seed = 1
	}
	if opts.Workers <= 0 {
		opts.Workers = 4
	}
	if opts.FailOn == "" {
		opts.FailOn = "low"
	}
	if opts.MaxDuration > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, opts.MaxDuration)
		defer cancel()
	}
	scope := safeguards.DefaultLabScope()
	for _, c := range opts.AllowCIDRs {
		if err := scope.AllowCIDR(c); err != nil {
			return 2, fmt.Errorf("scope: %w", err)
		}
	}
	for _, h := range opts.AllowHosts {
		if err := scope.AllowHost(h); err != nil {
			return 2, fmt.Errorf("scope: %w", err)
		}
	}
	active := activeChecks(opts.Module, opts.Intrusive)
	formats := parseFormats(opts.Format)
	if opts.DryRun {
		return dryRun(opts, active, formats)
	}
	if len(active) == 0 {
		return 2, fmt.Errorf("el módulo %q no tiene checks activos: BOLA y auth son intrusivos y requieren --intrusive", opts.Module)
	}
	tcfg := transport.DefaultConfig(opts.Seed)
	if opts.RateRPS > 0 {
		tcfg.RateRPS = opts.RateRPS
	}
	if opts.MaxRequests > 0 {
		tcfg.MaxRequests = opts.MaxRequests
	}
	observer := opts.Observer
	if observer != nil {
		tcfg.ObserveAttempt = observer.Attempt
	}
	client, err := transport.NewClient(ctx, opts.Target, scope, tcfg)
	if err != nil {
		return 2, fmt.Errorf("transporte: %w", err)
	}
	if observer != nil {
		observer.TransportReady(client.BreakerState)
	}
	endpoints, err := discovery.Load(ctx, opts.Spec, client)
	if err != nil {
		return 2, fmt.Errorf("descubrimiento: %w", err)
	}
	if observer != nil {
		observer.Endpoints(endpoints)
	}
	// Huella determinista de la superficie descubierta: distingue targets/spec
	// aunque compartan URL, y valida que un resume use el mismo alcance.
	epKeys := make([]string, 0, len(endpoints))
	for _, ep := range endpoints {
		epKeys = append(epKeys, ep.Method+" "+ep.Path)
	}
	sort.Strings(epKeys)
	epHash := shortHash(strings.Join(epKeys, "\n"))

	ids, err := config.LoadIdentities(ctx, opts.UserA, opts.UserB, client)
	if err != nil {
		return 2, fmt.Errorf("identidades: %w", err)
	}
	if err := validateIdentities(active, ids); err != nil {
		return 2, err
	}
	if needsResources(active) && len(ids.Resources) == 0 {
		if err := discovery.HarvestBooks(ctx, client, ids); err != nil {
			fmt.Fprintf(os.Stderr, "[warn] cosecha de identificadores: %v\n", err)
		}
		if len(ids.ResourceByOwner(core.RoleUserB)) == 0 {
			return 2, fmt.Errorf("BOLA requiere recursos del usuario B: defina CHAMALEON_BOOK_B o exponga GET /books/v1")
		}
	}
	ndjsonPath := filepath.Join(opts.Output, "findings.ndjson")
	cpPath := filepath.Join(opts.Output, "checkpoint.json")
	completed := map[string]bool{}
	if opts.Resume {
		cp, err := loadCheckpoint(cpPath)
		if err != nil {
			return 2, fmt.Errorf("resume: %w", err)
		}
		if cp.Seed != opts.Seed {
			return 2, fmt.Errorf("resume: seed distinta (%d vs %d); use la misma seed", cp.Seed, opts.Seed)
		}
		if cp.Target != "" && cp.Target != opts.Target {
			return 2, fmt.Errorf("resume: target distinto (%s vs %s)", cp.Target, opts.Target)
		}
		if cp.Module != "" && cp.Module != opts.Module {
			return 2, fmt.Errorf("resume: módulo distinto (%s vs %s)", cp.Module, opts.Module)
		}
		if cp.SpecHash != "" && cp.SpecHash != epHash {
			return 2, fmt.Errorf("resume: superficie de endpoints distinta; use el mismo target/spec")
		}
		for _, k := range cp.Completed {
			completed[k] = true
		}
	} else {
		_ = os.Remove(ndjsonPath)
		_ = os.Remove(cpPath)
	}
	sink, err := evidence.NewSink(ndjsonPath)
	if err != nil {
		return 2, fmt.Errorf("evidencia: %w", err)
	}
	rem, err := remediation.NewGenerator()
	if err != nil {
		return 2, fmt.Errorf("contramedidas: %w", err)
	}
	// R10: scanID determinista (sin reloj) e incluye la superficie descubierta.
	scanID := shortHash(fmt.Sprintf("%s|%d|%s|%s|%s", opts.Target, opts.Seed, opts.Module, remediation.RulesetVersion, epHash))
	var jobs []job
	resumed := 0
	now := time.Now()
	for _, ep := range endpoints {
		for _, ch := range active {
			key := ch.ID() + "|" + ep.Method + "|" + ep.Path
			if completed[key] {
				resumed++
				continue
			}
			jobs = append(jobs, job{key: key, ep: ep, ch: ch, enqueued: now})
		}
	}
	if observer != nil {
		observer.Plan(len(jobs), resumed)
	}
	fmt.Fprintf(os.Stderr, "[scan] objetivo=%s checks=%d jobs=%d workers=%d intrusivo=%v\n",
		opts.Target, len(active), len(jobs), opts.Workers, opts.Intrusive)
	runCtx, runCancel := context.WithCancel(ctx)
	defer runCancel()
	results := executeJobs(runCtx, jobs, opts.Workers, client, ids, observer)

	// chosen: conjunto canónico. Para variantes scan-wide (headers/cors) conserva
	// el endpoint determinista (menor Method+Path), no el primero que termina.
	chosen := map[string]core.Finding{}
	if opts.Resume {
		if prior, rerr := evidence.ReadFindings(ndjsonPath); rerr == nil {
			for _, f := range prior {
				chosen[f.DedupKey()] = f
			}
			if observer != nil {
				for _, f := range chosen {
					observer.Finding(f)
				}
			}
		}
	}
	var queueSamples, runSamples []float64
	budgetHit := false
	for res := range results {
		if observer != nil && res.started {
			observer.Check(res.err != nil)
		}
		if res.err != nil {
			if errors.Is(res.err, transport.ErrBudgetExceeded) {
				if !budgetHit {
					fmt.Fprintln(os.Stderr, "[scan] presupuesto de peticiones alcanzado; deteniendo")
					budgetHit = true
				}
				runCancel()
				continue
			}
			if runCtx.Err() == nil {
				fmt.Fprintf(os.Stderr, "[warn] check %s en %s: %v\n", res.job.ch.ID(), res.job.ep.Path, res.err)
			}
			continue
		}
		completed[res.job.key] = true
		queueSamples = append(queueSamples, float64(res.queueWait.Microseconds())/1000.0)
		runSamples = append(runSamples, float64(res.runTime.Microseconds())/1000.0)
		for _, f := range res.findings {
			key := f.DedupKey()
			f.ScanID = scanID
			f.ID = shortHash(key)
			f.Intrusive = res.job.ch.Intrusive()
			if err := rem.Generate(&f); err != nil {
				fmt.Fprintf(os.Stderr, "[warn] contramedida %s: %v\n", f.CheckID, err)
			}
			// Append crash-safe durante la corrida (R5); la compacción final deduplica.
			if err := sink.Write(runCtx, f); err != nil {
				return 2, fmt.Errorf("evidencia: %w", err)
			}
			if prev, ok := chosen[key]; !ok || endpointLess(f.Endpoint, prev.Endpoint) {
				chosen[key] = f
				if observer != nil {
					observer.Finding(f)
				}
			}
		}
	}
	if observer != nil {
		observer.Finalizing("")
	}
	_ = sink.Flush()
	_ = sink.Close()

	// Compacción canónica: conjunto determinista y ordenado (R10/R12).
	findings := make([]core.Finding, 0, len(chosen))
	for _, f := range chosen {
		findings = append(findings, f)
	}
	sort.Slice(findings, func(i, j int) bool {
		if findings[i].DedupKey() != findings[j].DedupKey() {
			return findings[i].DedupKey() < findings[j].DedupKey()
		}
		return findings[i].ID < findings[j].ID
	})
	if err := evidence.WriteNDJSON(ndjsonPath, findings); err != nil {
		return 2, fmt.Errorf("evidencia canónica: %w", err)
	}
	// R2: el reporte se arma LEYENDO el NDJSON canónico.
	findings, err = evidence.ReadFindings(ndjsonPath)
	if err != nil {
		return 2, fmt.Errorf("lectura de evidencia: %w", err)
	}
	if opts.Baseline != "" {
		known, err := loadBaselineKeys(opts.Baseline)
		if err != nil {
			return 2, fmt.Errorf("baseline: %w", err)
		}
		for i := range findings {
			if known[findings[i].DedupKey()] {
				findings[i].Known = true
			}
		}
	}
	newCount := 0
	for _, f := range findings {
		if !f.Known {
			newCount++
		}
	}
	qp50, qp95, qp99 := metrics.Summarize(queueSamples)
	rp50, rp95, rp99 := metrics.Summarize(runSamples)
	st := client.Stats()

	partial := budgetHit
	partialReason := ""
	if budgetHit {
		partialReason = "presupuesto de peticiones alcanzado"
	}
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		partial = true
		if partialReason == "" {
			partialReason = "duración máxima alcanzada"
		}
	}
	if partial {
		fmt.Fprintf(os.Stderr, "[scan] ADVERTENCIA: escaneo PARCIAL (%s); no cubre toda la superficie\n", partialReason)
		if observer != nil {
			reason := "time-budget"
			if budgetHit {
				reason = "request-budget"
			}
			observer.Finalizing(reason)
		}
	}
	allowedHosts := make([]string, 0, len(scope.AllowedHosts))
	for h := range scope.AllowedHosts {
		allowedHosts = append(allowedHosts, h)
	}
	sort.Strings(allowedHosts)

	meta := report.Meta{
		Tool: "Chameleon", ToolVersion: toolVersion(), RulesetVersion: remediation.RulesetVersion,
		RunID:  shortHash(fmt.Sprintf("%s|%d", opts.Target, started.UnixNano())),
		Target: opts.Target, StartedAt: started, FinishedAt: time.Now(),
		AcceptanceStamp: opts.Acceptance, Seed: opts.Seed, Intrusive: opts.Intrusive,
		AllowedCIDRs: opts.AllowCIDRs, AllowedHosts: allowedHosts,
		Partial: partial, PartialReason: partialReason, GoVersion: goVersion(),
		Metrics: &report.Metrics{
			Jobs: len(jobs), Findings: len(findings), NewFindings: newCount,
			QueueWaitP50Ms: qp50, QueueWaitP95Ms: qp95, QueueWaitP99Ms: qp99,
			CheckRunP50Ms: rp50, CheckRunP95Ms: rp95, CheckRunP99Ms: rp99,
			Requests: st.Requests, Attempts: st.Attempts, Retries: st.Retries, BreakerRejects: st.BreakerRejects,
		},
	}
	artifacts := []string{"findings.ndjson"}
	for _, f := range formats {
		var werr error
		switch f {
		case "json":
			werr = report.WriteJSON(opts.Output, meta, findings)
			artifacts = append(artifacts, "findings.json")
		case "html":
			werr = report.WriteHTML(opts.Output, meta, findings)
			artifacts = append(artifacts, "report.html")
		case "sarif":
			werr = report.WriteSARIF(opts.Output, meta, findings)
			artifacts = append(artifacts, "report.sarif")
		case "junit":
			werr = report.WriteJUnit(opts.Output, meta, findings)
			artifacts = append(artifacts, "report.junit.xml")
		}
		if werr != nil {
			return 2, fmt.Errorf("reporte %s: %w", f, werr)
		}
	}
	if err := report.WriteManifest(opts.Output, artifacts...); err != nil {
		return 2, fmt.Errorf("manifest: %w", err)
	}
	cp := checkpoint{Seed: opts.Seed, Target: opts.Target, Module: opts.Module, SpecHash: epHash, UpdatedAt: time.Now()}
	for k := range completed {
		cp.Completed = append(cp.Completed, k)
	}
	if err := writeCheckpoint(cpPath, cp); err != nil {
		return 2, fmt.Errorf("checkpoint: %w", err)
	}
	code := 0
	if opts.FailOn != "none" {
		threshold := severityRank(core.Severity(opts.FailOn))
		for _, f := range findings {
			if !f.Known && severityRank(f.Severity) >= threshold {
				code = 1
				break
			}
		}
	}
	summary, _ := json.Marshal(map[string]any{"findings": len(findings), "new": newCount, "partial": partial, "exit_code": code, "output": opts.Output})
	fmt.Println(string(summary))
	return code, nil
}

// endpointLess ordena endpoints para elegir el representante determinista.
func endpointLess(a, b core.Endpoint) bool {
	if a.Method != b.Method {
		return a.Method < b.Method
	}
	return a.Path < b.Path
}

// goVersion registra el toolchain en el meta (reproducibilidad del entorno).
func goVersion() string {
	if bi, ok := debug.ReadBuildInfo(); ok && bi.GoVersion != "" {
		return bi.GoVersion
	}
	return "unknown"
}
