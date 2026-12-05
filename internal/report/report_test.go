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
	fs := []core.Finding{{ID: "abc", CheckID: "bola", Variant: "", OWASP: "API1:2023", CWE: []string{"CWE-639"}, MITRE: []string{"T1087"}, Severity: core.SeverityHigh, Confidence: core.ConfidenceHigh, Summary: "BOLA confirmada", Endpoint: core.Endpoint{Method: "GET", Path: "/books/v1/{book_title}"}, Evidence: []core.Evidence{{Label: "attack", Role: "userA", StatusCode: 200, RequestRaw: "GET /x", ResponseRaw: "HTTP 200\n\n{}", BodyHash: "h"}}}}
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
	if !strings.Contains(string(b), `class="pill high"`) {
		t.Fatal("la severidad debe renderizarse como clase CSS")
	}
	if n := strings.Count(string(b), `src="data:image/webp;base64,`); n != 2 {
		t.Fatalf("el reporte debe incluir el logo y la foto para uso sin conexión; encontrados: %d", n)
	}
}

// La barra de resumen debe incluir contadores por severidad y el total.
func TestWriteHTMLCounters(t *testing.T) {
	dir := t.TempDir()
	meta, fs := sample() // 1 hallazgo High
	if err := WriteHTML(dir, meta, fs); err != nil {
		t.Fatalf("WriteHTML: %v", err)
	}
	b, err := os.ReadFile(filepath.Join(dir, "report.html"))
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	for _, want := range []string{
		`id="count-total">1<`,
		`id="count-high">1<`,
		`id="count-critical">0<`,
		`id="filter-severity"`,
		`id="filter-module"`,
	} {
		if !strings.Contains(s, want) {
			t.Fatalf("el reporte debe incluir %q", want)
		}
	}
}

// Con 0 hallazgos el HTML no debe fallar y debe mostrar contadores en 0.
func TestWriteHTMLZeroFindings(t *testing.T) {
	dir := t.TempDir()
	meta, _ := sample()
	if err := WriteHTML(dir, meta, nil); err != nil {
		t.Fatalf("WriteHTML con 0 hallazgos: %v", err)
	}
	b, err := os.ReadFile(filepath.Join(dir, "report.html"))
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	if !strings.Contains(s, `id="count-total">0<`) {
		t.Fatal("el total debe ser 0")
	}
	if !strings.Contains(s, "No se registraron hallazgos.") {
		t.Fatal("debe indicar que no hubo hallazgos")
	}
	if !strings.Contains(s, `id="filter-severity"`) || !strings.Contains(s, `id="filter-module"`) {
		t.Fatal("los filtros deben renderizarse aunque no haya hallazgos")
	}
}

// El contenido dinámico debe seguir escapándose (no inyección de HTML).
func TestWriteHTMLEscapesFindingContent(t *testing.T) {
	dir := t.TempDir()
	meta, fs := sample()
	fs[0].Summary = `<script>alert(1)</script>`
	if err := WriteHTML(dir, meta, fs); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "report.html"))
	if strings.Contains(string(b), `<script>alert(1)</script>`) {
		t.Fatal("el contenido de un hallazgo debe escaparse, no inyectarse")
	}
}

// La tabla de resumen (columnas originales) debe existir y compartir data-id
// con la tarjeta de detalle, para que los filtros oculten ambas a la vez.
func TestWriteHTMLSummaryTable(t *testing.T) {
	dir := t.TempDir()
	meta, fs := sample()
	if err := WriteHTML(dir, meta, fs); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "report.html"))
	s := string(b)
	if !strings.Contains(s, `<table id="findings-table">`) {
		t.Fatal("debe existir la tabla de resumen")
	}
	for _, h := range []string{
		"<th>ID</th>", "<th>Check</th>", "<th>Variante</th>", "<th>OWASP</th>",
		"<th>MITRE</th>", "<th>Severidad</th>", "<th>Confianza</th>",
		"<th>Resumen</th>", "<th>Remediación</th>",
	} {
		if !strings.Contains(s, h) {
			t.Fatalf("la tabla de resumen debe tener la columna %q", h)
		}
	}
	if !strings.Contains(s, `class="finding-row"`) {
		t.Fatal("la tabla debe tener filas filtrables")
	}
	if n := strings.Count(s, `data-id="abc"`); n != 2 {
		t.Fatalf("fila y tarjeta deben compartir data-id (encontrados %d)", n)
	}
}

// La vista HTML ordena de mayor a menor gravedad sin mutar el slice original.
func TestWriteHTMLSortsBySeverity(t *testing.T) {
	dir := t.TempDir()
	meta, _ := sample()
	fs := []core.Finding{
		{ID: "low1", CheckID: "misconfig", OWASP: "API8:2023", Severity: core.SeverityLow, Summary: "baja"},
		{ID: "crit1", CheckID: "misconfig", OWASP: "API8:2023", Severity: core.SeverityCritical, Summary: "crítica"},
		{ID: "high1", CheckID: "bola", OWASP: "API1:2023", Severity: core.SeverityHigh, Summary: "alta"},
	}
	if err := WriteHTML(dir, meta, fs); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "report.html"))
	s := string(b)
	iCrit, iHigh, iLow := strings.Index(s, "#crit1"), strings.Index(s, "#high1"), strings.Index(s, "#low1")
	if iCrit < 0 || iHigh < 0 || iLow < 0 || !(iCrit < iHigh && iHigh < iLow) {
		t.Fatalf("orden esperado critical < high < low, got %d/%d/%d", iCrit, iHigh, iLow)
	}
	if fs[0].ID != "low1" {
		t.Fatal("WriteHTML no debe reordenar el slice recibido")
	}
}

// La evidencia debe quedar en un <details> colapsable (no siempre visible).
func TestWriteHTMLCollapsibleEvidence(t *testing.T) {
	dir := t.TempDir()
	meta, fs := sample()
	if err := WriteHTML(dir, meta, fs); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "report.html"))
	s := string(b)
	if !strings.Contains(s, `<details class="disclosure">`) {
		t.Fatal("la evidencia debe usar <details>")
	}
	if !strings.Contains(s, "<summary>Evidencia (1 capturas)</summary>") {
		t.Fatal("el <details> debe resumir cuántas capturas incluye")
	}
}

// OWASP / CWE / MITRE deben ser enlaces clicables a su ficha oficial.
func TestWriteHTMLReferenceBadges(t *testing.T) {
	dir := t.TempDir()
	meta, fs := sample()
	if err := WriteHTML(dir, meta, fs); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "report.html"))
	s := string(b)
	for _, want := range []string{
		`href="https://owasp.org/API-Security/editions/2023/en/0xa1-broken-object-level-authorization/"`,
		`href="https://cwe.mitre.org/data/definitions/639.html"`,
		`href="https://attack.mitre.org/techniques/T1087/"`,
		`target="_blank" rel="noopener noreferrer"`,
	} {
		if !strings.Contains(s, want) {
			t.Fatalf("el reporte debe incluir %q", want)
		}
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
