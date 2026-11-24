package engine

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/chamaleon/audit-tool/internal/checks"
	"github.com/chamaleon/audit-tool/internal/config"
	"github.com/chamaleon/audit-tool/internal/core"
	"github.com/chamaleon/audit-tool/internal/discovery"
	"github.com/chamaleon/audit-tool/internal/evidence"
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
	if opts.MaxDuration > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, opts.MaxDuration)
		defer cancel()
	}

	scope := safeguards.DefaultLabScope()

	tcfg := transport.DefaultConfig(opts.Seed)
	if opts.RateRPS > 0 {
		tcfg.RateRPS = opts.RateRPS
	}
	if opts.MaxRequests > 0 {
		tcfg.MaxRequests = opts.MaxRequests
	}

	client, err := transport.NewClient(ctx, opts.Target, scope, tcfg)
	if err != nil {
		return 2, fmt.Errorf("transporte: %w", err)
	}

	endpoints, err := discovery.Load(ctx, opts.Spec)
	if err != nil {
		return 2, fmt.Errorf("descubrimiento: %w", err)
	}

	ids, err := config.LoadIdentities(ctx, opts.UserA, opts.UserB, client)
	if err != nil {
		return 2, fmt.Errorf("identidades: %w", err)
	}

	suite := checks.NewSuite(opts.Module)

	sink, err := evidence.NewSink(filepath.Join(opts.Output, "findings.ndjson"))
	if err != nil {
		return 2, fmt.Errorf("evidencia: %w", err)
	}
	defer sink.Close()

	rem, err := remediation.NewGenerator()
	if err != nil {
		return 2, fmt.Errorf("contramedidas: %w", err)
	}

	scanID := shortHash(fmt.Sprintf("%s|%d|%s", opts.Target, opts.Seed, started.Format(time.RFC3339)))

	var (
		mu       sync.Mutex
		wg       sync.WaitGroup
		findings []core.Finding
	)

	sem := make(chan struct{}, 4)

	for _, ep := range endpoints {
		for _, ch := range suite.Checks() {
			wg.Add(1)
			go func(ep core.Endpoint, ch core.Check) {
				defer wg.Done()

				select {
				case sem <- struct{}{}:
					defer func() { <-sem }()
				case <-ctx.Done():
					return
				}

				fs, err := ch.Run(ctx, client, ep, ids)
				if err != nil {
					fmt.Fprintf(os.Stderr, "[warn] check %s en %s: %v\n", ch.ID(), ep.Path, err)
					return
				}

				for i := range fs {
					fs[i].ScanID = scanID
					fs[i].ID = shortHash(fmt.Sprintf("%s|%s|%s|%s", fs[i].CheckID, fs[i].Endpoint.Path, fs[i].Summary, fs[i].Timestamp.Format(time.RFC3339Nano)))

					if err := rem.Generate(&fs[i]); err != nil {
						fmt.Fprintf(os.Stderr, "[warn] remediación para %s: %v\n", fs[i].ID, err)
					}

					if err := sink.Write(ctx, fs[i]); err != nil {
						fmt.Fprintf(os.Stderr, "[warn] escritura de evidencia: %v\n", err)
					}

					mu.Lock()
					findings = append(findings, fs[i])
					mu.Unlock()
				}
			}(ep, ch)
		}
	}

	wg.Wait()
	_ = sink.Flush()

	meta := report.Meta{
		Tool:            "Chamaleon",
		RulesetVersion:  "2026.11",
		Target:          opts.Target,
		StartedAt:       started,
		FinishedAt:      time.Now(),
		AcceptanceStamp: opts.Acceptance,
		Seed:            opts.Seed,
	}

	format := strings.ToLower(opts.Format)
	if strings.Contains(format, "json") {
		if err := report.WriteJSON(opts.Output, meta, findings); err != nil {
			return 2, fmt.Errorf("reporte json: %w", err)
		}
	}
	if strings.Contains(format, "html") {
		if err := report.WriteHTML(opts.Output, meta, findings); err != nil {
			return 2, fmt.Errorf("reporte html: %w", err)
		}
	}

	if err := report.WriteManifest(opts.Output); err != nil {
		return 2, fmt.Errorf("manifest: %w", err)
	}

	if len(findings) > 0 {
		return 1, nil
	}
	return 0, nil
}

func shortHash(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:8])
}
