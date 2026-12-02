package report

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/chamaleon/audit-tool/internal/core"
)

func sample() (Meta, []core.Finding) {
	meta := Meta{Tool: "Chamaleon", ToolVersion: "test", RulesetVersion: "2026.11.1", Target: "http://127.0.0.1:5000", StartedAt: time.Now(), FinishedAt: time.Now(), Seed: 1}
	fs := []core.Finding{{ID: "abc", CheckID: "bola", Variant: "", OWASP: "API1:2023", Severity: core.SeverityHigh, Confidence: core.ConfidenceHigh, Summary: "BOLA confirmada", Endpoint: core.Endpoint{Method: "GET", Path: "/books/v1/{book_title}"}, Evidence: []core.Evidence{{Label: "attack", Role: "userA", RequestRaw: "GET /x", ResponseRaw: "HTTP 200\n\n{}", BodyHash: "h"}}}}
	return meta, fs
}

// Regresión B-01: el template usaba {{string .Severity}} y paniqueaba al parsear.
func TestWriteHTMLNoPanic(t *testing.T) {
	dir := t.TempDir()
	meta, fs := sample()
	if err := WriteHTML(dir, meta, fs); err != nil {
		t.Fatalf("WriteHTML: %v", err)
	}
	b, err := os.ReadFile(filepath.Join(dir, "report.html"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `class="high"`) {
		t.Fatal("la severidad debe renderizarse como clase CSS")
	}
}

func TestWriteJSONRoundtrip(t *testing.T) {
	dir := t.TempDir()
	meta, fs := sample()
	if err := WriteJSON(dir, meta, fs); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "findings.json"))
	var vd ViewData
	if err := json.Unmarshal(b, &vd); err != nil {
		t.Fatal(err)
	}
	if len(vd.Findings) != 1 || vd.Findings[0].CheckID != "bola" {
		t.Fatal("roundtrip JSON incorrecto")
	}
}

func TestSARIFStructure(t *testing.T) {
	dir := t.TempDir()
	meta, fs := sample()
	if err := WriteSARIF(dir, meta, fs); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "report.sarif"))
	var log sarifLog
	if err := json.Unmarshal(b, &log); err != nil {
		t.Fatal(err)
	}
	if log.Version != "2.1.0" || len(log.Runs) != 1 || len(log.Runs[0].Results) != 1 {
		t.Fatal("SARIF inválido")
	}
	if log.Runs[0].Results[0].Level != "error" {
		t.Fatal("high debe mapear a error")
	}
}

func TestJUnitStructure(t *testing.T) {
	dir := t.TempDir()
	meta, fs := sample()
	if err := WriteJUnit(dir, meta, fs); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "report.junit.xml"))
	var doc junitSuites
	if err := xml.Unmarshal(b, &doc); err != nil {
		t.Fatal(err)
	}
	if doc.Failures != 1 || doc.Tests != 1 {
		t.Fatal("JUnit debe reportar 1 fallo")
	}
}

func TestManifestHashVerifica(t *testing.T) {
	dir := t.TempDir()
	meta, fs := sample()
	if err := WriteJSON(dir, meta, fs); err != nil {
		t.Fatal(err)
	}
	if err := WriteManifest(dir, "findings.json"); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "manifest.sha256"))
	var entries map[string]string
	if err := json.Unmarshal(b, &entries); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(filepath.Join(dir, "findings.json"))
	sum := sha256.Sum256(data)
	if entries["findings.json"] != hex.EncodeToString(sum[:]) {
		t.Fatal("el manifest debe verificar el hash real del artefacto")
	}
}

// 0 hallazgos no debe serializar "findings": null.
func TestWriteJSONZeroFindings(t *testing.T) {
	dir := t.TempDir()
	meta, _ := sample()
	if err := WriteJSON(dir, meta, nil); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "findings.json"))
	if !strings.Contains(string(b), `"findings": []`) {
		t.Fatalf("0 hallazgos debe serializar findings como [] y no null: %s", b)
	}
}

// 0 hallazgos no debe serializar "results": null en SARIF.
func TestSARIFZeroFindings(t *testing.T) {
	dir := t.TempDir()
	meta, _ := sample()
	if err := WriteSARIF(dir, meta, nil); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "report.sarif"))
	if !strings.Contains(string(b), `"results": []`) {
		t.Fatalf("0 hallazgos debe serializar results como [] y no null: %s", b)
	}
}

// El manifiesto solo cubre los archivos de la corrida actual.
func TestManifestOnlyIncludesGivenFiles(t *testing.T) {
	dir := t.TempDir()
	meta, fs := sample()
	if err := WriteJSON(dir, meta, fs); err != nil {
		t.Fatal(err)
	}
	// artefacto de una corrida anterior que NO debe entrar al manifiesto
	if err := os.WriteFile(filepath.Join(dir, "report.html"), []byte("viejo"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := WriteManifest(dir, "findings.json"); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "manifest.sha256"))
	var entries map[string]string
	if err := json.Unmarshal(b, &entries); err != nil {
		t.Fatal(err)
	}
	if _, ok := entries["report.html"]; ok {
		t.Fatal("el manifiesto no debe incluir archivos de corridas viejas")
	}
	if _, ok := entries["findings.json"]; !ok {
		t.Fatal("el manifiesto debe incluir los archivos de la corrida actual")
	}
}
