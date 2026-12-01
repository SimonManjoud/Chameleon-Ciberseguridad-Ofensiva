package e2e

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/chamaleon/audit-tool/internal/core"
	"github.com/chamaleon/audit-tool/internal/engine"
	"github.com/chamaleon/audit-tool/internal/evidence"
	"github.com/chamaleon/audit-tool/internal/labtarget"
)

func runScan(t *testing.T, vulnerable bool, failOn string) (string, []core.Finding, int) {
	t.Helper()
	srv := httptest.NewServer(labtarget.NewMux(vulnerable))
	defer srv.Close()
	t.Setenv("CHAMALEON_PASSWORD_A", "pass_a")
	t.Setenv("CHAMALEON_PASSWORD_B", "pass_b")
	dir := t.TempDir()
	code, err := engine.Run(context.Background(), engine.Options{
		Target: srv.URL, Module: "all", Output: dir, Format: "all",
		UserA: "user_a", UserB: "user_b", Seed: 7, Intrusive: true,
		FailOn: failOn, MaxRequests: 500, RateRPS: 1000, Acceptance: time.Now(),
	})
	if err != nil {
		t.Fatalf("engine.Run: %v", err)
	}
	fs, err := evidence.ReadFindings(filepath.Join(dir, "findings.ndjson"))
	if err != nil {
		t.Fatal(err)
	}
	return dir, fs, code
}

func has(fs []core.Finding, checkID, variant string) bool {
	for _, f := range fs {
		if f.CheckID == checkID && f.Variant == variant {
			return true
		}
	}
	return false
}

// RF-07: las TRES vulnerabilidades detectadas y evidenciadas en el laboratorio.
func TestE2EVulnerableThreeFindings(t *testing.T) {
	dir, fs, code := runScan(t, true, "low")
	if !has(fs, "bola", "") || !has(fs, "auth", "alg-none") || !has(fs, "misconfig", "debug-json") {
		t.Fatalf("faltan hallazgos API1/API2/API8: %+v", fs)
	}
	if code != 1 {
		t.Fatalf("exit esperado 1, got %d", code)
	}
	for _, name := range []string{"findings.json", "report.html", "report.sarif", "report.junit.xml", "manifest.sha256", "checkpoint.json"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Fatalf("falta artefacto %s", name)
		}
	}
	// Manifest verificable (R10).
	b, _ := os.ReadFile(filepath.Join(dir, "manifest.sha256"))
	var entries map[string]string
	if err := json.Unmarshal(b, &entries); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(filepath.Join(dir, "findings.ndjson"))
	sum := sha256.Sum256(data)
	if entries["findings.ndjson"] != hex.EncodeToString(sum[:]) {
		t.Fatal("manifest no verifica el NDJSON")
	}
}

// Contraste: modo seguro ⇒ sin API1/API2/debug/.env; fail-on high ⇒ exit 0.
func TestE2ESecureModeNoHigh(t *testing.T) {
	_, fs, code := runScan(t, false, "high")
	if has(fs, "bola", "") || has(fs, "auth", "alg-none") || has(fs, "misconfig", "debug-json") || has(fs, "misconfig", "env-file") {
		t.Fatal("el modo seguro no debe producir hallazgos de explotación")
	}
	if code != 0 {
		t.Fatalf("exit esperado 0, got %d", code)
	}
}

// R8: nada de secretos en la evidencia persistida.
func TestE2ERedaction(t *testing.T) {
	dir, _, _ := runScan(t, true, "low")
	b, _ := os.ReadFile(filepath.Join(dir, "findings.json"))
	raw := string(b)
	for _, leak := range []string{"pass_a", "pass_b", "SECRET_B_BOOKB", "Bearer eyJ", "probe-wrong-password", "labpass", "labsecret"} {
		if strings.Contains(raw, leak) {
			t.Fatalf("fuga de secreto %q en evidencia", leak)
		}
	}
	if !strings.Contains(raw, "[REDACTED]") {
		t.Fatal("la redacción debe estar presente")
	}
}
