package dashboard

import (
	"encoding/json"
	"net/url"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/chamaleon/audit-tool/internal/core"
	"github.com/chamaleon/audit-tool/internal/metrics"
)

const (
	throughputWindow = 5 * time.Second
	latencyLimit     = 512
	findingLimit     = 100
)

type cell struct {
	LastStatus int `json:"status"`
	Responses  int `json:"responses"`
	Errors     int `json:"errors"`
}

type endpointRow struct {
	Method string             `json:"method"`
	Path   string             `json:"path"`
	Cells  map[core.Role]cell `json:"cells"`
}

type endpointKey struct{ method, path string }

// The dashboard uses a metadata projection, without evidence and credentials.
type findingCard struct {
	ID         string          `json:"id"`
	Severity   core.Severity   `json:"severity"`
	Confidence core.Confidence `json:"confidence"`
	Check      string          `json:"check"`
	Variant    string          `json:"variant"`
	OWASP      string          `json:"owasp"`
	Method     string          `json:"method"`
	Path       string          `json:"path"`
	Timestamp  time.Time       `json:"timestamp"`
}

type scanStatus struct {
	Phase        string         `json:"phase"`
	Reason       string         `json:"reason,omitempty"`
	Target       string         `json:"target"`
	Module       string         `json:"module"`
	Planned      int            `json:"planned"`
	Resumed      int            `json:"resumed"`
	Executed     int            `json:"executed"`
	Failed       int            `json:"failed"`
	Endpoints    []*endpointRow `json:"endpoints"`
	Findings     []findingCard  `json:"findings"`
	FindingCount int            `json:"finding_count"`
}

type liveMetrics struct {
	P95          float64 `json:"p95_ms"`
	Samples      int     `json:"samples"`
	RequestsRate float64 `json:"requests_per_second"`
	Attempts     int     `json:"attempts"`
	Breaker      string  `json:"breaker"`
}

// Scan holds a single read-only view of the audit for connected browsers.
type Scan struct {
	mu              sync.Mutex
	state           scanStatus
	revision        uint64
	encodedRevision uint64
	encodedState    []byte
	rows            map[endpointKey]*endpointRow
	seenFindings    map[string]struct{}
	latencies       []float64
	nextLatency     int
	recentAttempts  []time.Time
	attempts        int
	breakerState    func() string
}

func NewScan(target, module string) *Scan {
	return &Scan{
		state: scanStatus{Phase: "discovery", Target: targetOrigin(target), Module: module,
			Endpoints: []*endpointRow{}, Findings: []findingCard{}},
		revision: 1, rows: make(map[endpointKey]*endpointRow), seenFindings: make(map[string]struct{}),
	}
}

func NewWizardScan() *Scan {
	scan := NewScan("", "")
	scan.state.Phase = "setup"
	return scan
}

func targetOrigin(target string) string {
	if u, err := url.Parse(target); err == nil && u.Host != "" {
		return u.Scheme + "://" + u.Host
	}
	return ""
}

func (s *Scan) Configure(target, module string, awaitingConfirmation bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.state.Target, s.state.Module = targetOrigin(target), module
	if awaitingConfirmation {
		s.state.Phase = "confirmation"
	}
	s.revision++
}

func (s *Scan) Begin() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.state.Phase = "discovery"
	s.revision++
}

func (s *Scan) CancelSetup() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.state.Phase = "cancelled"
	s.revision++
}

func displayPath(path string) string {
	if i := strings.IndexAny(path, "?#"); i >= 0 {
		return path[:i]
	}
	return path
}

func (s *Scan) Endpoints(endpoints []core.Endpoint) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, ep := range endpoints {
		key := endpointKey{ep.Method, ep.Path}
		if _, exists := s.rows[key]; exists {
			continue
		}
		row := &endpointRow{Method: ep.Method, Path: displayPath(ep.Path), Cells: make(map[core.Role]cell)}
		s.rows[key] = row
		s.state.Endpoints = append(s.state.Endpoints, row)
	}
	sort.SliceStable(s.state.Endpoints, func(i, j int) bool {
		a, b := s.state.Endpoints[i], s.state.Endpoints[j]
		if a.Path == b.Path {
			return a.Method < b.Method
		}
		return a.Path < b.Path
	})
	s.state.Phase = "preparing"
	s.revision++
}

func (s *Scan) Plan(pending, resumed int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.state.Phase = "running"
	s.state.Planned = pending + resumed
	s.state.Resumed = resumed
	s.revision++
}

func (s *Scan) Check(failed bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.state.Executed++
	if failed {
		s.state.Failed++
	}
	s.revision++
}

func (s *Scan) Response(ep core.Endpoint, role core.Role, status int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	row := s.rows[endpointKey{ep.Method, ep.Path}]
	if row == nil {
		return
	}
	c := row.Cells[role]
	c.LastStatus = status
	if status == 0 {
		c.Errors++
	} else {
		c.Responses++
	}
	row.Cells[role] = c
	s.revision++
}

func (s *Scan) Finding(f core.Finding) {
	s.mu.Lock()
	defer s.mu.Unlock()
	card := findingCard{ID: f.ID, Severity: f.Severity, Confidence: f.Confidence, Check: f.CheckID,
		Variant: f.Variant, OWASP: f.OWASP, Method: f.Endpoint.Method, Path: displayPath(f.Endpoint.Path), Timestamp: f.Timestamp}
	if _, exists := s.seenFindings[f.ID]; !exists {
		s.seenFindings[f.ID] = struct{}{}
		s.state.FindingCount++
	}
	index := slices.IndexFunc(s.state.Findings, func(previous findingCard) bool { return previous.ID == f.ID })
	if index >= 0 {
		if s.state.Findings[index] == card {
			return
		}
		s.state.Findings[index] = card
	} else {
		s.state.Findings = append(s.state.Findings, card)
	}
	sort.SliceStable(s.state.Findings, func(i, j int) bool {
		return s.state.Findings[i].Timestamp.Before(s.state.Findings[j].Timestamp)
	})
	if len(s.state.Findings) > findingLimit {
		s.state.Findings = s.state.Findings[1:]
	}
	s.revision++
}

func (s *Scan) discardOldAttempts(now time.Time) {
	cutoff := now.Add(-throughputWindow)
	first := sort.Search(len(s.recentAttempts), func(i int) bool { return s.recentAttempts[i].After(cutoff) })
	s.recentAttempts = s.recentAttempts[first:]
}

func (s *Scan) Attempt(latency time.Duration, receivedHTTP bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	s.discardOldAttempts(now)
	s.recentAttempts = append(s.recentAttempts, now)
	s.attempts++
	if receivedHTTP {
		ms := float64(latency) / float64(time.Millisecond)
		if len(s.latencies) < latencyLimit {
			s.latencies = append(s.latencies, ms)
		} else {
			s.latencies[s.nextLatency] = ms
			s.nextLatency = (s.nextLatency + 1) % latencyLimit
		}
	}
}

func (s *Scan) TransportReady(breakerState func() string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.breakerState = breakerState
}

func (s *Scan) Finalizing(reason string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.state.Phase = "reporting"
	s.state.Reason = reason
	s.revision++
}

func (s *Scan) Finish(err error, interrupted bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	switch {
	case interrupted:
		s.state.Phase, s.state.Reason = "partial", "interrupted"
	case err != nil:
		s.state.Phase = "error"
	case s.state.Reason != "":
		s.state.Phase = "partial"
	default:
		s.state.Phase = "finished"
	}
	s.revision++
}

func (s *Scan) snapshot(since uint64) ([]byte, uint64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if since == s.revision {
		return nil, since, nil
	}
	if s.encodedRevision != s.revision {
		data, err := json.Marshal(s.state)
		if err != nil {
			return nil, since, err
		}
		s.encodedState, s.encodedRevision = data, s.revision
	}
	return s.encodedState, s.encodedRevision, nil
}

func (s *Scan) metrics() liveMetrics {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.discardOldAttempts(time.Now())
	_, p95, _ := metrics.Summarize(s.latencies)
	m := liveMetrics{P95: p95, Samples: len(s.latencies), Attempts: s.attempts,
		RequestsRate: float64(len(s.recentAttempts)) / throughputWindow.Seconds()}
	if s.breakerState != nil {
		m.Breaker = s.breakerState()
	}
	return m
}
