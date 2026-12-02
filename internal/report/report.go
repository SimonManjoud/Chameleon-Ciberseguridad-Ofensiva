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

// htmlTpl: reporte autocontenido (CSS/JS embebidos, sin CDNs ni recursos
// externos). Contadores calculados en Go; filtros y evidencia colapsable en JS
// puro. Todo el contenido dinámico pasa por el escapado de html/template.
const htmlTpl = `<!doctype html>
<html lang="es">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Reporte de Auditoría Ofensiva — Chamaleon</title>
<style>
:root{
  --bg:#f5f6f8; --surface:#fff; --ink:#111827; --muted:#6b7280; --line:#e5e7eb;
  --brand:#0f766e; --brand-soft:#ccfbf1;
  --mono:ui-monospace,SFMono-Regular,Consolas,"Liberation Mono",monospace;
  --shadow:0 1px 2px rgba(17,24,39,.06),0 8px 24px rgba(17,24,39,.05);
}
*{box-sizing:border-box}
html{-webkit-text-size-adjust:100%}
body{margin:0;background:var(--bg);color:var(--ink);font:15px/1.55 -apple-system,BlinkMacSystemFont,"Segoe UI",Roboto,Helvetica,Arial,sans-serif}
h1,h2,h3{margin:0;line-height:1.2;letter-spacing:-.01em}
a{color:var(--brand);text-decoration:none}
a:hover{text-decoration:underline}
code,pre{font-family:var(--mono)}
.hero{background:radial-gradient(1100px 320px at 8% -30%,#115e59 0%,transparent 62%),linear-gradient(135deg,#0b3b38,#0f172a);color:#e6fffb;padding:30px 24px 24px}
.hero-inner{max-width:1180px;margin:0 auto;display:flex;flex-wrap:wrap;gap:18px;align-items:flex-end;justify-content:space-between}
.brand{font-weight:700;font-size:.78rem;letter-spacing:.16em;text-transform:uppercase;color:#5eead4}
.hero h1{font-size:1.7rem;margin-top:8px;color:#fff}
.hero .target{margin:8px 0 0;font-family:var(--mono);font-size:.86rem;color:#a7f3d0;word-break:break-all}
.chips{display:flex;flex-wrap:wrap;gap:8px;justify-content:flex-end}
.chip{background:rgba(255,255,255,.1);border:1px solid rgba(94,234,212,.25);color:#d1fae5;border-radius:999px;padding:4px 11px;font-size:.76rem;white-space:nowrap}
.chip.warn{background:#78350f;border-color:#b45309;color:#fde68a}
.wrap{max-width:1180px;margin:0 auto;padding:24px}
.summary{display:grid;grid-template-columns:repeat(auto-fit,minmax(132px,1fr));gap:12px;margin-bottom:22px}
.card{--card-color:#cbd5e1;display:block;width:100%;text-align:left;font:inherit;cursor:pointer;background:var(--surface);border:1px solid var(--line);border-left:4px solid var(--card-color);border-radius:12px;padding:13px 16px;box-shadow:var(--shadow);transition:transform .12s ease,box-shadow .12s ease}
.card:hover{transform:translateY(-1px);box-shadow:0 2px 4px rgba(17,24,39,.08),0 12px 28px rgba(17,24,39,.08)}
.card:focus-visible{outline:2px solid var(--brand);outline-offset:2px}
.card .label{display:block;font-size:.7rem;text-transform:uppercase;letter-spacing:.09em;color:var(--muted);font-weight:700}
.card .value{display:block;font-size:2rem;font-weight:700;line-height:1.15;color:var(--card-color);margin-top:2px}
.card.total{--card-color:#0f172a}
.card.critical{--card-color:#7e22ce}
.card.high{--card-color:#b91c1c}
.card.medium{--card-color:#b45309}
.card.low{--card-color:#0369a1}
.card.info{--card-color:#475569}
.meta{display:grid;grid-template-columns:repeat(auto-fit,minmax(200px,1fr));gap:12px 20px;background:var(--surface);border:1px solid var(--line);border-radius:12px;padding:16px 18px;margin:0 0 26px;box-shadow:var(--shadow)}
.meta dt{font-size:.7rem;text-transform:uppercase;letter-spacing:.08em;color:var(--muted);font-weight:700}
.meta dd{margin:2px 0 0;font-size:.9rem;word-break:break-word}
.section-head{display:flex;flex-wrap:wrap;gap:12px;align-items:center;justify-content:space-between;margin-bottom:14px}
.section-head h2{font-size:1.25rem}
.filters{display:flex;flex-wrap:wrap;gap:10px;align-items:center;position:sticky;top:8px;z-index:5;background:rgba(245,246,248,.88);backdrop-filter:blur(8px);padding:7px 10px;border:1px solid var(--line);border-radius:999px}
.filters label{display:inline-flex;align-items:center;gap:6px;font-size:.78rem;color:var(--muted)}
select{font:inherit;font-size:.82rem;padding:5px 10px;border:1px solid var(--line);border-radius:999px;background:#fff;color:var(--ink)}
select:focus-visible{outline:2px solid var(--brand);outline-offset:1px}
#visible-count{font-size:.78rem;color:var(--muted);padding-left:2px}
.table-wrap{background:var(--surface);border:1px solid var(--line);border-radius:12px;box-shadow:var(--shadow);overflow-x:auto;margin-bottom:10px}
#findings-table{width:100%;border-collapse:collapse;font-size:.82rem}
#findings-table thead th{background:#f8fafc;text-align:left;font-size:.67rem;text-transform:uppercase;letter-spacing:.07em;color:var(--muted);padding:10px 12px;border-bottom:1px solid var(--line);white-space:nowrap}
#findings-table tbody td{padding:10px 12px;border-bottom:1px solid #f1f5f9;vertical-align:top}
#findings-table tbody tr:last-child td{border-bottom:0}
#findings-table tbody tr:hover{background:#fbfcfd}
.finding-row[hidden]{display:none}
.cell-id{font-family:var(--mono);font-size:.72rem;color:var(--muted);white-space:nowrap}
.cell-summary{min-width:220px}
.cell-remediation{color:var(--muted);min-width:200px;max-width:340px}
.cell-remediation span{display:-webkit-box;-webkit-line-clamp:3;-webkit-box-orient:vertical;overflow:hidden}
.reflink{font-size:.78rem;white-space:nowrap}
.detail-title{font-size:1.1rem;margin:22px 0 12px}
.finding{--sev:#475569;--sev-bg:#f1f5f9;--sev-line:#cbd5e1;background:var(--surface);border:1px solid var(--line);border-left:4px solid var(--sev);border-radius:12px;padding:16px 18px;margin-bottom:14px;box-shadow:var(--shadow);scroll-margin-top:16px}
.finding[hidden]{display:none}
.finding.critical{--sev:#7e22ce;--sev-bg:#f3e8ff;--sev-line:#d8b4fe}
.finding.high{--sev:#b91c1c;--sev-bg:#fee2e2;--sev-line:#fca5a5}
.finding.medium{--sev:#b45309;--sev-bg:#fef3c7;--sev-line:#fcd34d}
.finding.low{--sev:#0369a1;--sev-bg:#e0f2fe;--sev-line:#7dd3fc}
.finding.info{--sev:#475569;--sev-bg:#f1f5f9;--sev-line:#cbd5e1}
.finding-head{display:flex;gap:12px;align-items:flex-start}
.finding-title{flex:1 1 auto;min-width:0}
.finding-title h3{font-size:1.02rem}
.finding-title .endpoint{display:inline-block;margin-top:7px;font-size:.8rem;color:#334155;background:#f8fafc;border:1px solid var(--line);border-radius:6px;padding:2px 8px;word-break:break-all}
.method{font-weight:700;color:#0f766e;margin-right:6px}
.finding-id{font-family:var(--mono);font-size:.74rem;color:var(--muted);white-space:nowrap}
.pill{flex:0 0 auto;display:inline-block;font-size:.7rem;font-weight:700;letter-spacing:.06em;text-transform:uppercase;padding:3px 9px;border-radius:999px;background:var(--sev-bg);color:var(--sev);border:1px solid var(--sev-line);margin-top:2px}
.tags{display:flex;flex-wrap:wrap;gap:6px;margin-top:12px}
.tag{display:inline-block;font-size:.72rem;padding:3px 8px;border-radius:6px;background:#f8fafc;border:1px solid var(--line);color:#334155;line-height:1.5}
a.tag:hover{background:#f0fdfa;border-color:#99f6e4;color:#0f766e;text-decoration:none}
.tag.owasp{background:#fff7ed;border-color:#fed7aa;color:#9a3412}
.tag.mitre{background:#eff6ff;border-color:#bfdbfe;color:#1e40af}
.tag.warn{background:#fef3c7;border-color:#fcd34d;color:#92400e}
.tag.ok{background:#dcfce7;border-color:#86efac;color:#166534}
.finding-meta{display:flex;flex-wrap:wrap;gap:6px 16px;margin-top:10px;font-size:.78rem;color:var(--muted)}
.finding-meta b{color:#334155;font-weight:600}
.remediation{margin-top:12px;background:#f8fafc;border:1px solid var(--line);border-radius:10px;padding:10px 12px}
.remediation .mini-label{font-size:.68rem;text-transform:uppercase;letter-spacing:.08em;color:var(--muted);font-weight:700}
.remediation p{margin:4px 0 0;font-size:.9rem;white-space:pre-line}
details.disclosure{margin-top:10px;border:1px solid var(--line);border-radius:10px;background:#fcfcfd;padding:0 12px}
details.disclosure>summary{list-style:none;cursor:pointer;display:flex;align-items:center;gap:8px;padding:10px 0;font-size:.84rem;font-weight:600;color:#334155}
details.disclosure>summary::-webkit-details-marker{display:none}
details.disclosure>summary::before{content:"▸";display:inline-block;color:var(--sev);transition:transform .15s ease}
details.disclosure[open]>summary::before{transform:rotate(90deg)}
details.disclosure>summary:hover{color:var(--sev)}
details.disclosure>*:not(summary){margin-bottom:12px}
pre{margin:0;padding:12px;background:#0f172a;color:#e2e8f0;border-radius:8px;font-size:.78rem;line-height:1.45;overflow:auto;white-space:pre-wrap;word-break:break-word}
.ev{border-top:1px dashed var(--line);padding-top:12px;margin-top:12px}
.ev:first-of-type{border-top:0;padding-top:0;margin-top:0}
.ev-head{display:flex;flex-wrap:wrap;gap:8px;align-items:center;margin-bottom:8px;font-size:.76rem;color:var(--muted)}
.io{display:grid;grid-template-columns:1fr 1fr;gap:10px;align-items:start}
.io-label{font-size:.66rem;text-transform:uppercase;letter-spacing:.08em;color:var(--muted);font-weight:700;margin-bottom:4px}
.hash{font-family:var(--mono);font-size:.7rem;color:#94a3b8;word-break:break-all}
.refs{margin:0;padding-left:18px;font-size:.8rem}
.refs li{margin:2px 0;word-break:break-all}
.empty{background:var(--surface);border:1px dashed var(--line);border-radius:12px;padding:30px;text-align:center;color:var(--muted)}
footer{max-width:1180px;margin:0 auto;padding:6px 24px 34px;color:#94a3b8;font-size:.76rem}
@media (max-width:860px){.io{grid-template-columns:1fr}}
@media (max-width:720px){.hero{padding:24px 14px 20px}.wrap{padding:16px 14px}.filters{position:static}}
@media print{body{background:#fff}.filters{display:none}.finding{box-shadow:none;break-inside:avoid}pre{background:#f8fafc;color:#111827;border:1px solid var(--line)}}
</style>
</head>
<body>
<header class="hero">
<div class="hero-inner">
<div>
<div class="brand">Chamaleon</div>
<h1>Reporte de Auditoría Ofensiva</h1>
<p class="target">{{.Meta.Target}}</p>
</div>
<div class="chips">
<span class="chip">Ruleset {{.Meta.RulesetVersion}}</span>
<span class="chip">Semilla {{.Meta.Seed}}</span>
<span class="chip">{{.Meta.Tool}} {{.Meta.ToolVersion}}</span>
{{if .Meta.Intrusive}}<span class="chip warn">Modo intrusivo</span>{{else}}<span class="chip">Solo lectura</span>{{end}}
</div>
</div>
</header>

<main class="wrap">
<section class="summary" aria-label="Resumen por severidad">
<button type="button" class="card total" data-filter-severity=""><span class="label">Total</span><span class="value" id="count-total">{{.Total}}</span></button>
<button type="button" class="card critical" data-filter-severity="critical"><span class="label">Critical</span><span class="value" id="count-critical">{{.Counts.Critical}}</span></button>
<button type="button" class="card high" data-filter-severity="high"><span class="label">High</span><span class="value" id="count-high">{{.Counts.High}}</span></button>
<button type="button" class="card medium" data-filter-severity="medium"><span class="label">Medium</span><span class="value" id="count-medium">{{.Counts.Medium}}</span></button>
<button type="button" class="card low" data-filter-severity="low"><span class="label">Low</span><span class="value" id="count-low">{{.Counts.Low}}</span></button>
<button type="button" class="card info" data-filter-severity="info"><span class="label">Info</span><span class="value" id="count-info">{{.Counts.Info}}</span></button>
</section>

<dl class="meta">
<div><dt>Objetivo</dt><dd>{{.Meta.Target}}</dd></div>
<div><dt>Inicio</dt><dd>{{fmtTime .Meta.StartedAt}}</dd></div>
<div><dt>Fin</dt><dd>{{fmtTime .Meta.FinishedAt}}</dd></div>
<div><dt>Aceptación ética</dt><dd>{{fmtTime .Meta.AcceptanceStamp}}</dd></div>
{{if .Meta.Metrics}}
<div><dt>Jobs</dt><dd>{{.Meta.Metrics.Jobs}}</dd></div>
<div><dt>Peticiones</dt><dd>{{.Meta.Metrics.Requests}}</dd></div>
<div><dt>p95 cola</dt><dd>{{printf "%.1f ms" .Meta.Metrics.QueueWaitP95Ms}}</dd></div>
<div><dt>p95 check</dt><dd>{{printf "%.1f ms" .Meta.Metrics.CheckRunP95Ms}}</dd></div>
{{end}}
</dl>

<div class="section-head">
<h2>Resumen de hallazgos</h2>
<div class="filters" id="filters">
<label>Severidad
<select id="filter-severity">
<option value="">Todas</option>
<option value="critical">Critical</option>
<option value="high">High</option>
<option value="medium">Medium</option>
<option value="low">Low</option>
<option value="info">Info</option>
</select>
</label>
<label>Módulo
<select id="filter-module">
<option value="">Todos</option>
<option value="bola">bola</option>
<option value="auth">auth</option>
<option value="misconfig">misconfig</option>
</select>
</label>
<span id="visible-count"></span>
</div>
</div>

{{if .Findings}}
<div class="table-wrap">
<table id="findings-table">
<thead>
<tr><th>ID</th><th>Check</th><th>Variante</th><th>OWASP</th><th>MITRE</th><th>Severidad</th><th>Confianza</th><th>Resumen</th><th>Remediación</th></tr>
</thead>
<tbody>
{{range .Findings}}
{{$f := .}}
<tr class="finding-row" data-id="{{$f.ID}}" data-severity="{{$f.Severity}}" data-module="{{$f.CheckID}}">
<td><a class="cell-id" href="#finding-{{$f.ID}}">#{{$f.ID}}</a></td>
<td>{{$f.CheckID}}{{if $f.Intrusive}} <span class="tag warn">intrusivo</span>{{end}}</td>
<td>{{if $f.Variant}}{{$f.Variant}}{{else}}—{{end}}</td>
<td><a class="reflink" href="{{owaspURL $f.OWASP}}" target="_blank" rel="noopener noreferrer">{{$f.OWASP}}</a></td>
<td>{{range $f.MITRE}}{{$u := mitreURL .}}{{if $u}}<a class="reflink" href="{{$u}}" target="_blank" rel="noopener noreferrer">{{.}}</a>{{else}}<span class="reflink">{{.}}</span>{{end}} {{end}}</td>
<td><span class="pill {{$f.Severity}}">{{$f.Severity}}</span></td>
<td>{{$f.Confidence}}</td>
<td class="cell-summary">{{$f.Summary}}</td>
<td class="cell-remediation"><span title="{{$f.Remediation}}">{{$f.Remediation}}</span></td>
</tr>
{{end}}
</tbody>
</table>
</div>

<h2 class="detail-title">Detalle y evidencia</h2>
<div id="findings">
{{range .Findings}}
{{$f := .}}
<article id="finding-{{$f.ID}}" class="finding {{$f.Severity}}" data-id="{{$f.ID}}" data-severity="{{$f.Severity}}" data-module="{{$f.CheckID}}">
<div class="finding-head">
<span class="pill {{$f.Severity}}">{{$f.Severity}}</span>
<div class="finding-title">
<h3>{{$f.Summary}}</h3>
<span class="endpoint"><span class="method">{{$f.Endpoint.Method}}</span>{{$f.Endpoint.Path}}</span>
</div>
<span class="finding-id">#{{$f.ID}}</span>
</div>

<div class="tags">
<a class="tag owasp" href="{{owaspURL $f.OWASP}}" target="_blank" rel="noopener noreferrer">{{$f.OWASP}}</a>
{{range $f.CWE}}{{$u := cweURL .}}{{if $u}}<a class="tag" href="{{$u}}" target="_blank" rel="noopener noreferrer">{{.}}</a>{{else}}<span class="tag">{{.}}</span>{{end}}{{end}}
{{range $f.MITRE}}{{$u := mitreURL .}}{{if $u}}<a class="tag mitre" href="{{$u}}" target="_blank" rel="noopener noreferrer">{{.}}</a>{{else}}<span class="tag mitre">{{.}}</span>{{end}}{{end}}
{{if $f.Known}}<span class="tag ok">conocido</span>{{end}}
{{if $f.Intrusive}}<span class="tag warn">intrusivo</span>{{end}}
</div>

<div class="finding-meta">
<span><b>Check</b> {{$f.CheckID}}{{if $f.Variant}} · {{$f.Variant}}{{end}}</span>
<span><b>Confianza</b> {{$f.Confidence}}</span>
{{if $f.Resource}}<span><b>Recurso</b> {{$f.Resource}}</span>{{end}}
<span><b>Capturas</b> {{len $f.Evidence}}</span>
</div>

{{if $f.Remediation}}
<div class="remediation">
<div class="mini-label">Remediación</div>
<p>{{$f.Remediation}}</p>
</div>
{{end}}

{{if $f.Evidence}}
<details class="disclosure">
<summary>Evidencia ({{len $f.Evidence}} capturas)</summary>
{{range $f.Evidence}}
<div class="ev">
<div class="ev-head">
{{if .Label}}<span class="tag">{{.Label}}</span>{{end}}
{{if .Role}}<span>{{.Role}}</span>{{end}}
{{if .StatusCode}}<span>HTTP {{.StatusCode}}</span>{{end}}
<span class="hash">sha256 {{.BodyHash}}</span>
{{if .Truncated}}<span class="tag warn">truncado</span>{{end}}
</div>
<div class="io">
<div><div class="io-label">Request</div><pre>{{.RequestRaw}}</pre></div>
<div><div class="io-label">Response</div><pre>{{.ResponseRaw}}</pre></div>
</div>
</div>
{{end}}
</details>
{{end}}

{{if $f.DetectRule}}
<details class="disclosure">
<summary>Regla de detección ({{$f.RuleFormat}})</summary>
<pre>{{$f.DetectRule}}</pre>
</details>
{{end}}

{{if $f.References}}
<details class="disclosure">
<summary>Referencias</summary>
<ul class="refs">
{{range $f.References}}<li><a href="{{.}}" target="_blank" rel="noopener noreferrer">{{.}}</a></li>
{{end}}
</ul>
</details>
{{end}}
</article>
{{end}}
</div>
{{else}}
<p class="empty">No se registraron hallazgos.</p>
{{end}}
</main>

<footer>Generado por {{.Meta.Tool}} {{.Meta.ToolVersion}} · {{fmtTime .Meta.FinishedAt}} · Reporte autocontenido, sin recursos externos.</footer>

<script>
(function () {
  var sevSel = document.getElementById("filter-severity");
  var modSel = document.getElementById("filter-module");
  var visible = document.getElementById("visible-count");
  if (!sevSel || !modSel) { return; }
  var buckets = Array.prototype.slice.call(document.querySelectorAll(".summary [data-filter-severity]"));
  var rows = Array.prototype.slice.call(document.querySelectorAll(".finding-row"));
  var details = Array.prototype.slice.call(document.querySelectorAll(".finding"));
  function matches(el, sev, mod) {
    return (!sev || el.getAttribute("data-severity") === sev) &&
           (!mod || el.getAttribute("data-module") === mod);
  }
  function apply() {
    var sev = sevSel.value;
    var mod = modSel.value;
    var source = rows.length ? rows : details;
    var ids = {};
    source.forEach(function (el) {
      if (matches(el, sev, mod)) { ids[el.getAttribute("data-id")] = true; }
    });
    rows.forEach(function (el) { el.hidden = !ids[el.getAttribute("data-id")]; });
    details.forEach(function (el) { el.hidden = !ids[el.getAttribute("data-id")]; });
    if (visible) {
      visible.textContent = Object.keys(ids).length + " de " + source.length + " hallazgos";
    }
    buckets.forEach(function (c) {
      var target = c.getAttribute("data-filter-severity");
      c.setAttribute("aria-pressed", target === sev ? "true" : "false");
    });
  }
  buckets.forEach(function (c) {
    c.addEventListener("click", function () {
      sevSel.value = c.getAttribute("data-filter-severity");
      apply();
    });
  });
  sevSel.addEventListener("change", apply);
  modSel.addEventListener("change", apply);
  apply();
})();
</script>
</body>
</html>`

func WriteHTML(dir string, meta Meta, findings []core.Finding) error {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	tpl, err := template.New("report").Funcs(template.FuncMap{
		"owaspURL": owaspURL,
		"cweURL":   cweURL,
		"mitreURL": mitreURL,
		"fmtTime":  fmtTime,
	}).Parse(htmlTpl)
	if err != nil {
		return err
	}
	out := filepath.Join(dir, "report.html")
	tmp := out + ".tmp"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	data := htmlData{Meta: meta, Findings: sortBySeverity(findings), Total: len(findings), Counts: countSeverities(findings)}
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
