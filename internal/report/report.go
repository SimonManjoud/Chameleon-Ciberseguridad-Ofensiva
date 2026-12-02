package report

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"html/template"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/chamaleon/audit-tool/internal/core"
)

type Metrics struct {
	Jobs           int     `json:"jobs"`
	Findings       int     `json:"findings"`
	NewFindings    int     `json:"new_findings"`
	QueueWaitP50Ms float64 `json:"queue_wait_p50_ms"`
	QueueWaitP95Ms float64 `json:"queue_wait_p95_ms"`
	QueueWaitP99Ms float64 `json:"queue_wait_p99_ms"`
	CheckRunP50Ms  float64 `json:"check_run_p50_ms"`
	CheckRunP95Ms  float64 `json:"check_run_p95_ms"`
	CheckRunP99Ms  float64 `json:"check_run_p99_ms"`
	Requests       int64   `json:"requests"`
	Attempts       int64   `json:"attempts"`
	Retries        int64   `json:"retries"`
	BreakerRejects int64   `json:"breaker_rejects"`
}

type Meta struct {
	Tool            string    `json:"tool"`
	ToolVersion     string    `json:"tool_version"`
	RulesetVersion  string    `json:"ruleset_version"`
	Target          string    `json:"target"`
	StartedAt       time.Time `json:"started_at"`
	FinishedAt      time.Time `json:"finished_at"`
	AcceptanceStamp time.Time `json:"ethics_acceptance"`
	Seed            int64     `json:"seed"`
	Intrusive       bool      `json:"intrusive"`
	AllowedCIDRs    []string  `json:"allowed_cidrs,omitempty"`
	Metrics         *Metrics  `json:"metrics,omitempty"`
}

type ViewData struct {
	Meta     Meta           `json:"meta"`
	Findings []core.Finding `json:"findings"`
}

// writeAtomic: temp + rename. En Windows os.Rename usa MOVEFILE_REPLACE_EXISTING
// (reemplaza archivos); el archivo tmp debe estar CERRADO antes del rename.
func writeAtomic(path string, data []byte) error {
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func WriteJSON(dir string, meta Meta, findings []core.Finding) error {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	if findings == nil {
		findings = []core.Finding{} // 0 hallazgos => "findings": [] (no null)
	}
	b, err := json.MarshalIndent(ViewData{Meta: meta, Findings: findings}, "", "  ")
	if err != nil {
		return err
	}
	return writeAtomic(filepath.Join(dir, "findings.json"), b)
}

// htmlTpl: B-01 corregido — {{.Severity}} es string, no requiere función "string".
const htmlTpl = `<!doctype html>
<html lang="es">
<head>
<meta charset="utf-8">
<title>Reporte de Auditoría Ofensiva — Chamaleon</title>
<style>
body { font-family: Arial, sans-serif; margin: 24px; }
table { border-collapse: collapse; width: 100%; margin-bottom: 24px; }
th, td { border: 1px solid #ccc; padding: 8px; vertical-align: top; }
th { background: #f4f4f4; }
pre { white-space: pre-wrap; word-break: break-word; background: #fafafa; padding: 8px; }
.critical { color: #8b0000; font-weight: bold; }
.high { color: #b22222; font-weight: bold; }
.medium { color: #b8860b; }
.low { color: #2f4f4f; }
.badge { font-size: 0.8em; padding: 2px 6px; border-radius: 4px; background: #eee; }
</style>
</head>
<body>
<h1>Reporte de Auditoría Ofensiva</h1>
<p><strong>Herramienta:</strong> {{.Meta.Tool}} {{.Meta.ToolVersion}} · <strong>Ruleset:</strong> {{.Meta.RulesetVersion}}</p>
<p><strong>Objetivo:</strong> {{.Meta.Target}} · <strong>Intrusivo:</strong> {{.Meta.Intrusive}} · <strong>Semilla:</strong> {{.Meta.Seed}}</p>
<p><strong>Inicio:</strong> {{.Meta.StartedAt.Format "2006-01-02 15:04:05"}} · <strong>Fin:</strong> {{.Meta.FinishedAt.Format "2006-01-02 15:04:05"}}</p>
<p><strong>Aceptación ética:</strong> {{.Meta.AcceptanceStamp.Format "2006-01-02 15:04:05"}}</p>
{{if .Meta.Metrics}}
<p><strong>Métricas:</strong> jobs={{.Meta.Metrics.Jobs}} · p50/p95/p99 cola (ms)={{.Meta.Metrics.QueueWaitP50Ms}}/{{.Meta.Metrics.QueueWaitP95Ms}}/{{.Meta.Metrics.QueueWaitP99Ms}} · p50/p95/p99 check (ms)={{.Meta.Metrics.CheckRunP50Ms}}/{{.Meta.Metrics.CheckRunP95Ms}}/{{.Meta.Metrics.CheckRunP99Ms}} · requests={{.Meta.Metrics.Requests}}</p>
{{end}}
<h2>Hallazgos</h2>
{{if .Findings}}
<table>
<tr><th>ID</th><th>Check</th><th>Variante</th><th>OWASP</th><th>MITRE</th><th>Severidad</th><th>Confianza</th><th>Resumen</th><th>Remediación</th></tr>
{{range .Findings}}
<tr>
<td>{{.ID}}{{if .Known}} <span class="badge">conocido</span>{{end}}</td>
<td>{{.CheckID}}{{if .Intrusive}} <span class="badge">intrusivo</span>{{end}}</td>
<td>{{.Variant}}</td>
<td>{{.OWASP}}</td>
<td>{{range .MITRE}}{{.}} {{end}}</td>
<td class="{{.Severity}}">{{.Severity}}</td>
<td>{{.Confidence}}</td>
<td>{{.Summary}}</td>
<td><pre>{{.Remediation}}</pre></td>
</tr>
{{end}}
</table>
{{range .Findings}}
<h3>Evidencia de {{.ID}}</h3>
{{range .Evidence}}
<p><span class="badge">{{.Label}} · {{.Role}}</span> · hash {{.BodyHash}}{{if .Truncated}} · <em>truncado</em>{{end}}</p>
<pre>{{.RequestRaw}}</pre>
<pre>{{.ResponseRaw}}</pre>
<hr>
{{end}}
<details><summary>Regla de detección ({{.RuleFormat}})</summary><pre>{{.DetectRule}}</pre></details>
{{end}}
{{else}}
<p>No se registraron hallazgos.</p>
{{end}}
</body>
</html>`

func WriteHTML(dir string, meta Meta, findings []core.Finding) error {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	tpl, err := template.New("report").Parse(htmlTpl)
	if err != nil {
		return err
	}
	out := filepath.Join(dir, "report.html")
	tmp := out + ".tmp"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	if err := tpl.Execute(f, ViewData{Meta: meta, Findings: findings}); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil { // cerrar ANTES del rename (Windows)
		return err
	}
	return os.Rename(tmp, out)
}

// --- SARIF 2.1.0 (structs propios, sin dependencias) ---

type sarifLog struct {
	Schema  string     `json:"$schema"`
	Version string     `json:"version"`
	Runs    []sarifRun `json:"runs"`
}
type sarifRun struct {
	Tool    sarifTool     `json:"tool"`
	Results []sarifResult `json:"results"`
}
type sarifTool struct {
	Driver sarifDriver `json:"driver"`
}
type sarifDriver struct {
	Name           string `json:"name"`
	Version        string `json:"version"`
	InformationURI string `json:"informationUri"`
}
type sarifResult struct {
	RuleID    string          `json:"ruleId"`
	Level     string          `json:"level"`
	Message   sarifMessage    `json:"message"`
	Locations []sarifLocation `json:"locations"`
}
type sarifMessage struct {
	Text string `json:"text"`
}
type sarifLocation struct {
	PhysicalLocation sarifPhysical `json:"physicalLocation"`
}
type sarifPhysical struct {
	ArtifactLocation sarifArtifact `json:"artifactLocation"`
}
type sarifArtifact struct {
	URI string `json:"uri"`
}

func sarifLevel(s core.Severity) string {
	switch s {
	case core.SeverityCritical, core.SeverityHigh:
		return "error"
	case core.SeverityMedium:
		return "warning"
	default:
		return "note"
	}
}

func WriteSARIF(dir string, meta Meta, findings []core.Finding) error {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	log := sarifLog{
		Schema:  "https://json.schemastore.org/sarif-2.1.0.json",
		Version: "2.1.0",
		Runs: []sarifRun{{
			Tool:    sarifTool{Driver: sarifDriver{Name: meta.Tool, Version: meta.ToolVersion, InformationURI: "https://owasp.org/API-Security/editions/2023/en/0x00-toc/"}},
			Results: []sarifResult{}, // 0 hallazgos => "results": [] (no null)
		}},
	}
	for _, f := range findings {
		ruleID := f.CheckID
		if f.Variant != "" {
			ruleID += ":" + f.Variant
		}
		log.Runs[0].Results = append(log.Runs[0].Results, sarifResult{
			RuleID:    ruleID,
			Level:     sarifLevel(f.Severity),
			Message:   sarifMessage{Text: f.Summary},
			Locations: []sarifLocation{{PhysicalLocation: sarifPhysical{ArtifactLocation: sarifArtifact{URI: meta.Target + f.Endpoint.Path}}}},
		})
	}
	b, err := json.MarshalIndent(log, "", "  ")
	if err != nil {
		return err
	}
	return writeAtomic(filepath.Join(dir, "report.sarif"), b)
}

// --- JUnit (para CI) ---

type junitSuites struct {
	XMLName  xml.Name     `xml:"testsuites"`
	Name     string       `xml:"name,attr"`
	Tests    int          `xml:"tests,attr"`
	Failures int          `xml:"failures,attr"`
	Suites   []junitSuite `xml:"testsuite"`
}
type junitSuite struct {
	Name     string      `xml:"name,attr"`
	Tests    int         `xml:"tests,attr"`
	Failures int         `xml:"failures,attr"`
	Cases    []junitCase `xml:"testcase"`
}
type junitCase struct {
	Name      string        `xml:"name,attr"`
	Classname string        `xml:"classname,attr"`
	Failure   *junitFailure `xml:"failure,omitempty"`
}
type junitFailure struct {
	Message string `xml:"message,attr"`
	Type    string `xml:"type,attr"`
	Content string `xml:",chardata"`
}

func WriteJUnit(dir string, meta Meta, findings []core.Finding) error {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	suite := junitSuite{Name: meta.Tool}
	failures := 0
	for _, f := range findings {
		tc := junitCase{Name: f.CheckID + ":" + f.Variant + " " + f.Endpoint.Path, Classname: f.OWASP}
		if !f.Known {
			tc.Failure = &junitFailure{Message: f.Summary, Type: string(f.Severity), Content: f.Remediation}
			failures++
		}
		suite.Cases = append(suite.Cases, tc)
	}
	if len(findings) == 0 {
		suite.Cases = append(suite.Cases, junitCase{Name: "sin-hallazgos", Classname: meta.Tool})
	}
	suite.Tests = len(suite.Cases)
	suite.Failures = failures
	doc := junitSuites{Name: meta.Tool, Tests: suite.Tests, Failures: failures, Suites: []junitSuite{suite}}
	b, err := xml.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}
	return writeAtomic(filepath.Join(dir, "report.junit.xml"), append([]byte(xml.Header), b...))
}

// WriteManifest registra el hash de ÚNICAMENTE los archivos indicados (los
// generados en la corrida actual), evitando arrastrar artefactos de corridas
// anteriores que puedan vivir en el mismo directorio de salida.
func WriteManifest(dir string, names ...string) error {
	manifestPath := filepath.Join(dir, "manifest.sha256")
	entries := make(map[string]string, len(names))
	for _, name := range names {
		sum, err := hashFile(filepath.Join(dir, name))
		if err != nil {
			return err
		}
		entries[name] = sum
	}
	b, err := json.MarshalIndent(entries, "", "  ")
	if err != nil {
		return err
	}
	return writeAtomic(manifestPath, b)
}

// hashFile calcula el SHA-256 de un archivo cerrando el descriptor al terminar.
func hashFile(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
