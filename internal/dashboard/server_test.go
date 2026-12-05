package dashboard

import (
	"bufio"
	"encoding/json"
	"net"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/chamaleon/audit-tool/internal/core"
)

func readEvent[T any](t *testing.T, reader *bufio.Reader, event string) T {
	t.Helper()
	var got T
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			t.Fatalf("SSE %s: %v", event, err)
		}
		if line != "event: "+event+"\n" {
			continue
		}
		line, err = reader.ReadString('\n')
		if err != nil || !strings.HasPrefix(line, "data: ") {
			t.Fatalf("SSE %s: payload inválido: %q (%v)", event, line, err)
		}
		if err := json.Unmarshal([]byte(strings.TrimPrefix(line, "data: ")), &got); err != nil {
			t.Fatal(err)
		}
		return got
	}
}

func TestStreamPublishesAndRestoresScanState(t *testing.T) {
	scan := NewScan("http://name:private@api.test", "misconfig")
	server := httptest.NewUnstartedServer(nil)
	_, port, err := net.SplitHostPort(server.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	server.Config.Handler = handler(scan, port)
	server.Start()
	defer server.Close()
	client := server.Client()
	client.Timeout = 5 * time.Second
	resp, err := client.Get(server.URL + "/events")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 || !strings.HasPrefix(resp.Header.Get("Content-Type"), "text/event-stream") {
		t.Fatalf("respuesta SSE: %d %v", resp.StatusCode, resp.Header)
	}
	reader := bufio.NewReader(resp.Body)
	initial := readEvent[scanStatus](t, reader, "scan")
	if initial.Phase != "discovery" || initial.Target != "http://api.test" {
		t.Fatalf("estado inicial: %+v", initial)
	}
	readEvent[liveMetrics](t, reader, "metrics")

	ep := core.Endpoint{Method: "GET", Path: "/example/{id}?key=private"}
	scan.Endpoints([]core.Endpoint{ep})
	scan.Plan(2, 1)
	scan.Response(ep, core.RoleUserB, 403)
	scan.Check(false)
	scan.Finding(core.Finding{ID: "sample", Endpoint: core.Endpoint{Method: "GET", Path: "/initial"}})
	scan.Finding(core.Finding{ID: "sample", Endpoint: ep, Evidence: []core.Evidence{{ResponseRaw: "private"}}})
	scan.Finalizing("time-budget")
	scan.Finish(nil, false)

	var updated scanStatus
	for updated.Phase != "partial" {
		updated = readEvent[scanStatus](t, reader, "scan")
	}
	if updated.Executed != 1 || updated.Resumed != 1 || updated.Planned != 3 || updated.Reason != "time-budget" {
		t.Fatalf("progreso: %+v", updated)
	}
	if row := updated.Endpoints[0]; row.Path != "/example/{id}" || row.Cells[core.RoleUserB].LastStatus != 403 || len(row.Cells) != 1 {
		t.Fatalf("matriz: %+v", row)
	}
	if updated.FindingCount != 1 || updated.Findings[0].Path != "/example/{id}" {
		t.Fatalf("hallazgos: %+v", updated.Findings)
	}
	scan.TransportReady(func() string { return "half-open" })
	scan.Attempt(23*time.Millisecond, true)
	var stats liveMetrics
	for stats.Attempts == 0 {
		stats = readEvent[liveMetrics](t, reader, "metrics")
	}
	if stats.P95 != 23 || stats.RequestsRate <= 0 || stats.Attempts != 1 || stats.Breaker != "half-open" {
		t.Fatalf("métricas: %+v", stats)
	}

	late, err := client.Get(server.URL + "/events")
	if err != nil {
		t.Fatal(err)
	}
	defer late.Body.Close()
	view := readEvent[map[string]any](t, bufio.NewReader(late.Body), "scan")
	if view["phase"] != "partial" || view["finding_count"] != float64(1) {
		t.Fatalf("vista al reconectar: %+v", view)
	}
	data, err := json.Marshal(view)
	if err != nil || strings.Contains(string(data), "private") || strings.Contains(string(data), "evidence") {
		t.Fatalf("se publicó información privada: %s (%v)", data, err)
	}
}
