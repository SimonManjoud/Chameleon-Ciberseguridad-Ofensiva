package checks

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/chamaleon/audit-tool/internal/core"
	"github.com/chamaleon/audit-tool/internal/jwt"
)

type AuthCheck struct{ Red core.Redactor }

func (AuthCheck) ID() string      { return "auth" }
func (AuthCheck) OWASP() string   { return "API2:2023" }
func (AuthCheck) Intrusive() bool { return true }

func (c AuthCheck) Run(ctx context.Context, api core.TargetClient, ep core.Endpoint, ids *core.IdentityStore) ([]core.Finding, error) {
	if ep.Method == http.MethodPost && ep.Path == "/users/v1/login" {
		return c.loginRate(ctx, api, ep)
	}
	if ep.Method != http.MethodGet || ep.Path != "/users/v1/me" {
		return nil, nil
	}
	if ids == nil || ids.UserA == nil || ids.UserA.Token == "" {
		return nil, nil
	}

	anon, err := doRequest(ctx, api, ep.Method, ep.Path, "", c.Red)
	if err != nil {
		return nil, err
	}
	legit, err := doRequest(ctx, api, ep.Method, ep.Path, ids.UserA.Token, c.Red)
	if err != nil {
		return nil, err
	}
	forgedToken := ""
	if ids.Forged != nil { // guard nil (B-04)
		forgedToken = ids.Forged.Token
	}
	if forgedToken == "" {
		if forgedToken, err = jwt.ForgeNone(map[string]any{"username": ids.UserA.Username}); err != nil {
			return nil, err
		}
	}
	forged, err := doRequest(ctx, api, ep.Method, ep.Path, forgedToken, c.Red)
	if err != nil {
		return nil, err
	}

	// Oráculo (R12): baseline (legit 200, anónimo 401/403) + ataque (forjado 200)
	// + SEGUNDA señal: el cuerpo forjado reproduce la identidad legítima.
	if legit.Status != http.StatusOK || forged.Status != http.StatusOK {
		return nil, nil
	}
	if anon.Status != http.StatusUnauthorized && anon.Status != http.StatusForbidden {
		return nil, nil
	}
	second := bytes.Equal(forged.Body, legit.Body) ||
		(ids.UserA.Username != "" && bytes.Contains(forged.Body, []byte(ids.UserA.Username)))
	if !second {
		return nil, nil
	}

	anon.Evidence.Label, anon.Evidence.Role = "baseline", "anonymous"
	legit.Evidence.Label, legit.Evidence.Role = "baseline", "userA"
	forged.Evidence.Label, forged.Evidence.Role = "attack", "forged"

	return []core.Finding{{
		CheckID: "auth", Variant: "alg-none",
		OWASP: "API2:2023", CWE: []string{"CWE-347", "CWE-287"},
		MITRE:    []string{"T1606", "T1078"},
		Severity: core.SeverityHigh, Confidence: core.ConfidenceHigh,
		Intrusive: true,
		Summary: fmt.Sprintf(
			"Broken Authentication confirmada: %s aceptó un JWT forjado (alg:none) con la identidad de %s; anónimo rechazado",
			ep.Path, ids.UserA.Username),
		Endpoint:   ep,
		Evidence:   []core.Evidence{anon.Evidence, legit.Evidence, forged.Evidence},
		References: []string{"https://owasp.org/API-Security/editions/2023/en/0xa2-broken-authentication/"},
		Timestamp:  time.Now(),
	}}, nil
}

// loginRate: sonda ACOTADA (5 intentos, credenciales ficticias, no destructiva).
// Mide ausencia de bloqueo/429 (CWE-307). POST nunca se reintenta (R3).
func (c AuthCheck) loginRate(ctx context.Context, api core.TargetClient, ep core.Endpoint) ([]core.Finding, error) {
	const attempts = 5
	payload := map[string]string{"username": "chamaleon-probe", "password": "probe-wrong-password"}
	var first, last *outcome
	for i := 0; i < attempts; i++ {
		out, err := doRequestJSON(ctx, api, http.MethodPost, ep.Path, "", payload, c.Red)
		if err != nil {
			return nil, err
		}
		if out.Status == http.StatusTooManyRequests || out.Status == http.StatusForbidden {
			return nil, nil // hay limitación/bloqueo: control presente
		}
		if out.Status != http.StatusUnauthorized && out.Status != http.StatusBadRequest {
			return nil, nil // comportamiento inesperado: no afirmar nada
		}
		if i == 0 {
			first = out
		}
		last = out
	}
	first.Evidence.Label, first.Evidence.Role = "attack", "anonymous"
	last.Evidence.Label, last.Evidence.Role = "attack", "anonymous"
	return []core.Finding{{
		CheckID: "auth", Variant: "login-rate",
		OWASP: "API2:2023", CWE: []string{"CWE-307"},
		MITRE:    []string{"T1110"},
		Severity: core.SeverityMedium, Confidence: core.ConfidenceMedium,
		Intrusive: true,
		Summary: fmt.Sprintf(
			"Sin limitación de intentos de login: %d fallos consecutivos en %s sin 429 ni bloqueo (muestra acotada, no destructiva)",
			attempts, ep.Path),
		Endpoint:   ep,
		Evidence:   []core.Evidence{first.Evidence, last.Evidence},
		References: []string{"https://cwe.mitre.org/data/definitions/307.html"},
		Timestamp:  time.Now(),
	}}, nil
}
