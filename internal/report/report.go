package report

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"html/template"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/chamaleon/audit-tool/internal/core"
)

type Meta struct {
	Tool            string    `json:"tool"`
	RulesetVersion  string    `json:"ruleset_version"`
	Target          string    `json:"target"`
	StartedAt       time.Time `json:"started_at"`
	FinishedAt      time.Time `json:"finished_at"`
	AcceptanceStamp time.Time `json:"ethics_acceptance"`
	Seed            int64     `json:"seed"`
}

type ViewData struct {
	Meta     Meta
	Findings []core.Finding
}

func WriteJSON(dir string, meta Meta, findings []core.Finding) error {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	out := filepath.Join(dir, "findings.json")

	data := ViewData{Meta: meta, Findings: findings}
	b, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}

	tmp := out + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, out)
}

const htmlTpl = `<!doctype html>
<html lang="es">
<head>
<meta charset="utf-8">
<title>Reporte de Auditoría Ofensiva</title>
<style>
body { font-family: Arial, sans-serif; margin: 24px; }
table { border-collapse: collapse; width: 100%; margin-bottom: 24px; }
th, td { border: 1px solid #ccc; padding: 8px; vertical-align: top; }
th { background: #f4f4f4; }
pre { white-space: pre-wrap; word-break: break-word; }
.critical { color: #8b0000; font-weight: bold; }
.high { color: #b22222; font-weight: bold; }
.medium { color: #b8860b; }
.low { color: #2f4f4f; }
</style>
</head>
<body>
<h1>Reporte de Auditoría Ofensiva</h1>
<p><strong>Objetivo:</strong> {{.Meta.Target}}</p>
<p><strong>Inicio:</strong> {{.Meta.StartedAt.Format "2006-01-02 15:04:05"}}</p>
<p><strong>Fin:</strong> {{.Meta.FinishedAt.Format "2006-01-02 15:04:05"}}</p>
<p><strong>Aceptación ética:</strong> {{.Meta.AcceptanceStamp.Format "2006-01-02 15:04:05"}}</p>
<p><strong>Semilla:</strong> {{.Meta.Seed}}</p>

<h2>Hallazgos</h2>
{{if .Findings}}
<table>
<tr>
<th>ID</th><th>Check</th><th>OWASP</th><th>Severidad</th><th>Confianza</th><th>Resumen</th><th>Remediación</th>
</tr>
{{range .Findings}}
<tr>
<td>{{.ID}}</td>
<td>{{.CheckID}}</td>
<td>{{.OWASP}}</td>
<td class="{{string .Severity}}">{{.Severity}}</td>
<td>{{.Confidence}}</td>
<td>{{.Summary}}</td>
<td><pre>{{.Remediation}}</pre></td>
</tr>
{{end}}
</table>

{{range .Findings}}
<h3>Evidencia de {{.ID}}</h3>
{{range .Evidence}}
<pre>{{.RequestRaw}}</pre>
<pre>{{.ResponseRaw}}</pre>
<hr>
{{end}}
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

	tpl := template.Must(template.New("report").Parse(htmlTpl))
	out := filepath.Join(dir, "report.html")
	tmp := out + ".tmp"

	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	defer f.Close()

	data := ViewData{Meta: meta, Findings: findings}
	if err := tpl.Execute(f, data); err != nil {
		return err
	}

	return os.Rename(tmp, out)
}

func WriteManifest(dir string) error {
	manifestPath := filepath.Join(dir, "manifest.sha256")
	entries := map[string]string{}

	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if filepath.Base(path) == "manifest.sha256" {
			return nil
		}

		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()

		h := sha256.New()
		if _, err := io.Copy(h, f); err != nil {
			return err
		}

		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		entries[rel] = hex.EncodeToString(h.Sum(nil))
		return nil
	})
	if err != nil {
		return err
	}

	b, err := json.MarshalIndent(entries, "", "  ")
	if err != nil {
		return err
	}

	tmp := manifestPath + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, manifestPath)
}
