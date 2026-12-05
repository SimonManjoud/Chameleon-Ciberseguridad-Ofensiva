package checks

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/chamaleon/audit-tool/internal/core"
)

type MisconfigCheck struct{ Red core.Redactor }

func (MisconfigCheck) ID() string      { return "misconfig" }
func (MisconfigCheck) OWASP() string   { return "API8:2023" }
func (MisconfigCheck) Intrusive() bool { return false } // pasivo: GET anónimo

func (c MisconfigCheck) Run(ctx context.Context, api core.TargetClient, ep core.Endpoint, ids *core.IdentityStore) ([]core.Finding, error) {
	if ep.Method != http.MethodGet || len(ep.Params) > 0 {
		return nil, nil
	}
	out, err := doRequest(ctx, api, ep.Method, ep.Path, core.RoleAnon, "", c.Red)
	if err != nil {
		return nil, err
	}
	if out.Status != http.StatusOK {
		return nil, nil
	}
	out.Evidence.Label, out.Evidence.Role = "attack", "anonymous"

	var fs []core.Finding
	lower := strings.ToLower(ep.Path)
	switch {
	case strings.Contains(lower, "debug"):
		if hasSensitive(out.Body) {
			sev := core.SeverityHigh
			if bytes.Contains(out.Body, []byte("password")) {
				sev = core.SeverityCritical
			}
			// OBS-2: secretos en JSON de depuración = recolección desde repositorio
			// expuesto (T1213) + descubrimiento activo (T1595.003). NO T1552.001.
			fs = append(fs, c.finding(ep, out, "debug-json",
				[]string{"CWE-489", "CWE-200"}, []string{"T1595.003", "T1213"},
				sev, core.ConfidenceHigh,
				fmt.Sprintf("Endpoint de depuración %s expone datos sensibles sin autenticación", ep.Path)))
		}
	case strings.HasSuffix(lower, ".env") || strings.Contains(lower, "config"):
		if looksLikeConfigFile(out.Body) {
			// OBS-2: archivo de configuración DESCARGABLE sí es T1552.001.
			fs = append(fs, c.finding(ep, out, "env-file",
				[]string{"CWE-538", "CWE-200"}, []string{"T1595.003", "T1552.001"},
				core.SeverityCritical, core.ConfidenceHigh,
				fmt.Sprintf("Archivo de configuración descargable %s expuesto (credenciales en archivo)", ep.Path)))
		}
	case strings.Contains(lower, "swagger") || strings.Contains(lower, "openapi"):
		if bytes.Contains(out.Body, []byte("paths")) || bytes.Contains(out.Body, []byte("swagger")) {
			fs = append(fs, c.finding(ep, out, "swagger",
				[]string{"CWE-200"}, []string{"T1595.003"},
				core.SeverityLow, core.ConfidenceMedium,
				fmt.Sprintf("Especificación Swagger/OpenAPI expuesta públicamente en %s", ep.Path)))
		}
	}

	// Cabeceras y CORS: hallazgos scan-wide; el engine los deduplica por clave estable.
	if out.Header.Get("X-Content-Type-Options") == "" {
		fs = append(fs, c.finding(ep, out, "headers",
			[]string{"CWE-693"}, []string{"T1595.002"},
			core.SeverityLow, core.ConfidenceHigh,
			"Falta cabecera de seguridad X-Content-Type-Options"))
	}
	if out.Header.Get("Access-Control-Allow-Origin") == "*" {
		fs = append(fs, c.finding(ep, out, "cors",
			[]string{"CWE-942"}, []string{"T1595.002"},
			core.SeverityMedium, core.ConfidenceHigh,
			"CORS permisivo (Access-Control-Allow-Origin: *)"))
	}
	return fs, nil
}

func (MisconfigCheck) finding(ep core.Endpoint, out *outcome, variant string, cwe, mitre []string, sev core.Severity, conf core.Confidence, summary string) core.Finding {
	return core.Finding{
		CheckID: "misconfig", Variant: variant, OWASP: "API8:2023",
		CWE: cwe, MITRE: mitre, Severity: sev, Confidence: conf,
		Summary: summary, Endpoint: ep,
		Evidence:   []core.Evidence{out.Evidence},
		References: []string{"https://owasp.org/API-Security/editions/2023/en/0xa8-security-misconfiguration/"},
		Timestamp:  time.Now(),
	}
}

func hasSensitive(body []byte) bool {
	for _, k := range []string{"password", "secret", "token", "api_key"} {
		if bytes.Contains(body, []byte(k)) {
			return true
		}
	}
	return false
}

func looksLikeConfigFile(body []byte) bool {
	if !bytes.Contains(body, []byte("=")) {
		return false
	}
	for _, k := range []string{"PASSWORD", "SECRET", "KEY", "TOKEN"} {
		if bytes.Contains(body, []byte(k)) {
			return true
		}
	}
	return false
}
