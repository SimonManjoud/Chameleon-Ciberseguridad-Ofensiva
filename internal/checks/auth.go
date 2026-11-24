package checks

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/chamaleon/audit-tool/internal/core"
	"github.com/chamaleon/audit-tool/internal/jwt"
)

type AuthCheck struct{}

func (AuthCheck) ID() string      { return "auth" }
func (AuthCheck) OWASP() string   { return "API2:2023" }
func (AuthCheck) Intrusive() bool { return true }

func (AuthCheck) Run(ctx context.Context, api core.TargetClient, ep core.Endpoint, ids *core.IdentityStore) ([]core.Finding, error) {
	if ep.Method != http.MethodGet || ep.Path != "/users/v1/me" {
		return nil, nil
	}
	if ids == nil || ids.UserA == nil || ids.UserA.Token == "" {
		return nil, nil
	}

	anon, err := doRequest(ctx, api, ep.Method, ep.Path, "")
	if err != nil {
		return nil, err
	}

	legit, err := doRequest(ctx, api, ep.Method, ep.Path, ids.UserA.Token)
	if err != nil {
		return nil, err
	}

	forgedToken := ids.Forged.Token
	if forgedToken == "" {
		forgedToken, err = jwt.ForgeNone(map[string]any{"username": ids.UserA.Username})
		if err != nil {
			return nil, err
		}
	}

	forged, err := doRequest(ctx, api, ep.Method, ep.Path, forgedToken)
	if err != nil {
		return nil, err
	}

	if legit.Status != http.StatusOK || forged.Status != http.StatusOK {
		return nil, nil
	}
	if anon.Status != http.StatusUnauthorized && anon.Status != http.StatusForbidden {
		return nil, nil
	}

	return []core.Finding{
		{
			CheckID:    "auth",
			OWASP:      "API2:2023",
			CWE:        []string{"CWE-347", "CWE-287"},
			MITRE:      []string{"T1606", "T1078"},
			Severity:   core.SeverityHigh,
			Confidence: core.ConfidenceHigh,
			Summary: fmt.Sprintf(
				"Broken Authentication confirmada: el endpoint %s aceptó un token JWT forjado (alg:none) y rechazó acceso anónimo",
				ep.Path,
			),
			Endpoint: ep,
			Evidence: []core.Evidence{
				anon.Evidence,
				legit.Evidence,
				forged.Evidence,
			},
			Timestamp: time.Now(),
		},
	}, nil
}
