package report

import (
	"crypto/sha256"
	"embed"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"html/template"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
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
	RunID           string    `json:"run_id,omitempty"`
	Target          string    `json:"target"`
	StartedAt       time.Time `json:"started_at"`
	FinishedAt      time.Time `json:"finished_at"`
	AcceptanceStamp time.Time `json:"ethics_acceptance"`
	Seed            int64     `json:"seed"`
	Intrusive       bool      `json:"intrusive"`
	AllowedCIDRs    []string  `json:"allowed_cidrs,omitempty"`
	AllowedHosts    []string  `json:"allowed_hosts,omitempty"`
	Partial         bool      `json:"partial,omitempty"`
	PartialReason   string    `json:"partial_reason,omitempty"`
	GoVersion       string    `json:"go_version,omitempty"`
	Metrics         *Metrics  `json:"metrics,omitempty"`
}

type ViewData struct {
	Meta     Meta           `json:"meta"`
	Findings []core.Finding `json:"findings"`
}

// htmlData es el modelo de la vista HTML (separado de ViewData para no alterar
// el esquema JSON de findings.json).
type htmlData struct {
	Meta     Meta
	Findings []core.Finding
	Total    int
	Counts   severityCounts
	Logo     template.URL
	Hero     template.URL
}

type severityCounts struct {
	Critical int
	High     int
	Medium   int
	Low      int
	Info     int
}

// severityRank ordena la vista HTML de mayor a menor gravedad.
func severityRank(s core.Severity) int {
	switch s {
	case core.SeverityCritical:
		return 0
	case core.SeverityHigh:
		return 1
	case core.SeverityMedium:
		return 2
	case core.SeverityLow:
		return 3
	default:
		return 4
	}
}

func severityKey(s core.Severity) string {
	if severityRank(s) == 4 {
		return "info"
	}
	return string(s)
}

func severityLabel(s core.Severity) string {
	switch s {
	case core.SeverityCritical:
		return "Crítica"
	case core.SeverityHigh:
		return "Alta"
	case core.SeverityMedium:
		return "Media"
	case core.SeverityLow:
		return "Baja"
	default:
		return "Informativa"
	}
}

func confidenceLabel(c core.Confidence) string {
	switch c {
	case core.ConfidenceHigh:
		return "Alta"
	case core.ConfidenceMedium:
		return "Media"
	case core.ConfidenceLow:
		return "Baja"
	case "":
		return "—"
	default:
		return string(c)
	}
}

// sortBySeverity devuelve una copia ordenada (estable) sin mutar la entrada:
// el orden original se conserva en findings.json / findings.ndjson.
func sortBySeverity(findings []core.Finding) []core.Finding {
	out := make([]core.Finding, len(findings))
	copy(out, findings)
	sort.SliceStable(out, func(i, j int) bool {
		return severityRank(out[i].Severity) < severityRank(out[j].Severity)
	})
	return out
}

func countSeverities(findings []core.Finding) severityCounts {
	var c severityCounts
	for _, f := range findings {
		switch f.Severity {
		case core.SeverityCritical:
			c.Critical++
		case core.SeverityHigh:
			c.High++
		case core.SeverityMedium:
			c.Medium++
		case core.SeverityLow:
			c.Low++
		default:
			c.Info++
		}
	}
	return c
}

// --- Enlaces de referencia (OWASP / CWE / MITRE) para badges clicables ---

var owaspAPI2023 = map[string]string{
	"API1:2023":  "https://owasp.org/API-Security/editions/2023/en/0xa1-broken-object-level-authorization/",
	"API2:2023":  "https://owasp.org/API-Security/editions/2023/en/0xa2-broken-authentication/",
	"API3:2023":  "https://owasp.org/API-Security/editions/2023/en/0xa3-broken-object-property-level-authorization/",
	"API4:2023":  "https://owasp.org/API-Security/editions/2023/en/0xa4-unrestricted-resource-consumption/",
	"API5:2023":  "https://owasp.org/API-Security/editions/2023/en/0xa5-broken-function-level-authorization/",
	"API6:2023":  "https://owasp.org/API-Security/editions/2023/en/0xa6-unrestricted-access-to-sensitive-business-flows/",
	"API7:2023":  "https://owasp.org/API-Security/editions/2023/en/0xa7-server-side-request-forgery/",
	"API8:2023":  "https://owasp.org/API-Security/editions/2023/en/0xa8-security-misconfiguration/",
	"API9:2023":  "https://owasp.org/API-Security/editions/2023/en/0xa9-improper-inventory-management/",
	"API10:2023": "https://owasp.org/API-Security/editions/2023/en/0xaa-unsafe-consumption-of-apis/",
}

// owaspURL devuelve el enlace de la categoría; si el identificador no se
// reconoce, apunta al índice del OWASP API Top 10 2023 (nunca deja href vacío).
func owaspURL(id string) string {
	if u, ok := owaspAPI2023[strings.ToUpper(strings.TrimSpace(id))]; ok {
		return u
	}
	return "https://owasp.org/API-Security/editions/2023/en/0x00-toc/"
}

// cweURL acepta "CWE-639" o "639" y devuelve la ficha de MITRE; "" si no es válido.
func cweURL(id string) string {
	n := strings.TrimPrefix(strings.ToUpper(strings.TrimSpace(id)), "CWE-")
	if n == "" || strings.IndexFunc(n, func(r rune) bool { return r < '0' || r > '9' }) >= 0 {
		return ""
	}
	return "https://cwe.mitre.org/data/definitions/" + n + ".html"
}

// mitreURL acepta T1078 y sub-técnicas T1078.001; "" si no es válido.
func mitreURL(id string) string {
	u := strings.ToUpper(strings.TrimSpace(id))
	if !strings.HasPrefix(u, "T") || len(u) < 2 {
		return ""
	}
	parts := strings.Split(u[1:], ".")
	for _, p := range parts {
		if p == "" || strings.IndexFunc(p, func(r rune) bool { return r < '0' || r > '9' }) >= 0 {
			return ""
		}
	}
	return "https://attack.mitre.org/techniques/T" + strings.Join(parts, "/") + "/"
}

// fmtTime evita el "0001-01-01" cuando la marca de tiempo no está definida.
func fmtTime(t time.Time) string {
	if t.IsZero() {
		return "—"
	}
	return t.Format("2006-01-02 15:04:05")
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

//go:embed report.html.tmpl report.css
var reportPage embed.FS

//go:embed chameleon-logo.webp
var reportLogo []byte

//go:embed chameleon-report.webp
var reportHero []byte

// embeddedWebP solo recibe imágenes incorporadas al binario.
func embeddedWebP(image []byte) template.URL {
	return template.URL("data:image/webp;base64," + base64.StdEncoding.EncodeToString(image))
}

func WriteHTML(dir string, meta Meta, findings []core.Finding) error {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	tpl, err := template.New("report.html.tmpl").Funcs(template.FuncMap{
		"owaspURL":        owaspURL,
		"cweURL":          cweURL,
		"mitreURL":        mitreURL,
		"fmtTime":         fmtTime,
		"severityKey":     severityKey,
		"severityLabel":   severityLabel,
		"confidenceLabel": confidenceLabel,
	}).ParseFS(reportPage, "report.html.tmpl", "report.css")
	if err != nil {
		return err
	}
	out := filepath.Join(dir, "report.html")
	tmp := out + ".tmp"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	data := htmlData{Meta: meta, Findings: sortBySeverity(findings), Total: len(findings), Counts: countSeverities(findings),
		Logo: embeddedWebP(reportLogo), Hero: embeddedWebP(reportHero)}
	if data.Findings == nil {
		data.Findings = []core.Finding{} // 0 hallazgos => sección vacía, no nil
	}
	if err := tpl.Execute(f, data); err != nil {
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
type sarifRule struct {
	ID               string       `json:"id"`
	ShortDescription sarifMessage `json:"shortDescription"`
	HelpURI          string       `json:"helpUri,omitempty"`
}
type sarifDriver struct {
	Name           string      `json:"name"`
	Version        string      `json:"version"`
	InformationURI string      `json:"informationUri"`
	Rules          []sarifRule `json:"rules,omitempty"`
}
type sarifResult struct {
	RuleID              string            `json:"ruleId"`
	Level               string            `json:"level"`
	Message             sarifMessage      `json:"message"`
	Locations           []sarifLocation   `json:"locations"`
	PartialFingerprints map[string]string `json:"partialFingerprints,omitempty"`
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

	rulesSeen := map[string]bool{}
	for _, f := range findings {
		ruleID := f.CheckID
		if f.Variant != "" {
			ruleID += ":" + f.Variant
		}
		if !rulesSeen[ruleID] {
			rulesSeen[ruleID] = true
			help := ""
			if len(f.References) > 0 {
				help = f.References[0]
			}
			log.Runs[0].Tool.Driver.Rules = append(log.Runs[0].Tool.Driver.Rules, sarifRule{
				ID: ruleID, ShortDescription: sarifMessage{Text: f.CheckID + " " + f.Variant}, HelpURI: help,
			})
		}
		log.Runs[0].Results = append(log.Runs[0].Results, sarifResult{
			RuleID:              ruleID,
			Level:               sarifLevel(f.Severity),
			Message:             sarifMessage{Text: f.Summary},
			Locations:           []sarifLocation{{PhysicalLocation: sarifPhysical{ArtifactLocation: sarifArtifact{URI: meta.Target + f.Endpoint.Path}}}},
			PartialFingerprints: map[string]string{"chamaleonFindingId": f.ID},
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
