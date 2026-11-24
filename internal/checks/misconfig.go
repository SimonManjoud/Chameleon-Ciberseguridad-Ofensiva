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

type MisconfigCheck struct{}

func (MisconfigCheck) ID() string      { return "misconfig" }
func (MisconfigCheck) OWASP() string   { return "API8:2023" }
func (MisconfigCheck) Intrusive() bool { return false }

func (MisconfigCheck) Run(ctx context.Context, api core.TargetClient, ep core.Endpoint, ids *core.IdentityStore) ([]core.Finding, error) {
	if ep.Method != http.MethodGet {
		return nil, nil
	}

	isRelevant := strings.Contains(ep.Path, "_debug") ||
		strings.Contains(ep.Path, ".env") ||
		strings.Contains(ep.Path, "swagger")
	if !isRelevant {
		return nil, nil
	}

	out, err := doRequest(ctx, api, ep.Method, ep.Path, "")
	if err != nil {
		return nil, err
	}

	if out.Status != http.StatusOK {
		return nil, nil
	}

	exposed := bytes.Contains(out.Body, []byte("password")) ||
		bytes.Contains(out.Body, []byte("secret")) ||
		bytes.Contains(out.Body, []byte("token"))

	if !exposed {
		return nil, nil
	}

	severity := core.SeverityHigh
	if bytes.Contains(out.Body, []byte("password")) {
		severity = core.SeverityCritical
	}

	cors := out.Header.Get("Access-Control-Allow-Origin") == "*"
	missingNosniff := out.Header.Get("X-Content-Type-Options") == ""

	summary := fmt.Sprintf(
		"Security Misconfiguration confirmada: el endpoint %s expone información sensible sin autenticación",
		ep.Path,
	)
	if cors {
		summary += "; CORS permisivo (Access-Control-Allow-Origin: *)"
	}
	if missingNosniff {
		summary += "; falta X-Content-Type-Options"
	}

	return []core.Finding{
		{
			CheckID:    "misconfig",
			OWASP:      "API8:2023",
			CWE:        []string{"CWE-16", "CWE-209", "CWE-942"},
			MITRE:      []string{"T1595.003"},
			Severity:   severity,
			Confidence: core.ConfidenceHigh,
			Summary:    summary,
			Endpoint:   ep,
			Evidence:   []core.Evidence{out.Evidence},
			Timestamp:  time.Now(),
		},
	}, nil
}
