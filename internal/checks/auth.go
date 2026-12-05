package checks

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/chamaleon/audit-tool/internal/core"
	"github.com/chamaleon/audit-tool/internal/jwt"
)

type AuthCheck struct{ Red core.Redactor }

func (AuthCheck) ID() string      { return "auth" }
func (AuthCheck) OWASP() string   { return "API2:2023" }
func (AuthCheck) Intrusive() bool { return true }

// weakJWTSecrets: diccionario ACOTADO de claves HS256 débiles comunes.
// Incluye "random" (clave por defecto de VAmPI). Orden fijo => reproducible.
var weakJWTSecrets = []string{"secret", "random", "password", "changeme", "key", "jwt", "123456", "admin"}

func (c AuthCheck) Run(ctx context.Context, api core.TargetClient, ep core.Endpoint, ids *core.IdentityStore) ([]core.Finding, error) {
	if ep.Method == http.MethodPost && ep.Path == "/users/v1/login" {
		return c.loginRate(ctx, api, ep)
	}
	if ep.Method != http.MethodGet || (ep.Path != "/users/v1/me" && ep.Path != "/me") {
		return nil, nil
	}
	if ids == nil || ids.UserA == nil || ids.UserA.Token == "" {
		return nil, nil
	}
	anon, err := doRequest(ctx, api, ep.Method, ep.Path, core.RoleAnon, "", c.Red)
	if err != nil {
		return nil, err
	}
	legit, err := doRequest(ctx, api, ep.Method, ep.Path, core.RoleUserA, ids.UserA.Token, c.Red)
	if err != nil {
		return nil, err
	}
	if legit.Status != http.StatusOK {
		return nil, nil
	}
	if anon.Status != http.StatusUnauthorized && anon.Status != http.StatusForbidden {
		return nil, nil
	}
	anon.Evidence.Label, anon.Evidence.Role = "baseline", "anonymous"
	legit.Evidence.Label, legit.Evidence.Role = "baseline", "userA"

	// Vector 1: alg:none (CWE-347).
	forgedToken := ""
	if ids.Forged != nil {
		forgedToken = ids.Forged.Token
	}
	if forgedToken == "" {
		if forgedToken, err = jwt.ForgeNone(map[string]any{"username": ids.UserA.Username, "sub": ids.UserA.Username}); err != nil {
			return nil, err
		}
	}
	forged, err := doRequest(ctx, api, ep.Method, ep.Path, core.RoleForged, forgedToken, c.Red)
	if err != nil {
		return nil, err
	}
	if forged.Status == http.StatusOK && c.secondSignal(forged, legit, ids) {
		forged.Evidence.Label, forged.Evidence.Role = "attack", "forged"
		return []core.Finding{{
			CheckID: "auth", Variant: "alg-none",
			OWASP: "API2:2023", CWE: []string{"CWE-347", "CWE-287"},
			MITRE:    []string{"T1606", "T1078"},
			Severity: core.SeverityHigh, Confidence: core.ConfidenceHigh, Intrusive: true,
			Summary:    fmt.Sprintf("Broken Authentication confirmada: %s aceptó un JWT forjado (alg:none) con la identidad de %s; anónimo rechazado", ep.Path, ids.UserA.Username),
			Endpoint:   ep,
			Evidence:   []core.Evidence{anon.Evidence, legit.Evidence, forged.Evidence},
			References: []string{"https://owasp.org/API-Security/editions/2023/en/0xa2-broken-authentication/"},
			Timestamp:  time.Now(),
		}}, nil
	}

	// Vector 2: re-firma con diccionario acotado de claves débiles (CWE-326).
	// Es el fallo real de VAmPI. NO se registra la clave usada (R8).
	payload := map[string]any{
		"sub": ids.UserA.Username, "username": ids.UserA.Username,
		"exp": time.Now().Add(time.Hour).Unix(),
	}
	for _, secret := range weakJWTSecrets {
		tok, err := jwt.SignHS256(payload, secret)
		if err != nil {
			continue
		}
		out, err := doRequest(ctx, api, ep.Method, ep.Path, core.RoleForged, tok, c.Red)
		if err != nil {
			return nil, err
		}
		if out.Status == http.StatusOK && c.secondSignal(out, legit, ids) {
			out.Evidence.Label, out.Evidence.Role = "attack", "forged"
			return []core.Finding{{
				CheckID: "auth", Variant: "weak-secret",
				OWASP: "API2:2023", CWE: []string{"CWE-347", "CWE-321"},
				MITRE:    []string{"T1606", "T1078"},
				Severity: core.SeverityHigh, Confidence: core.ConfidenceHigh, Intrusive: true,
				Summary:    fmt.Sprintf("Broken Authentication confirmada: %s aceptó un JWT re-firmado con una clave HS256 débil de diccionario, suplantando a %s; anónimo rechazado", ep.Path, ids.UserA.Username),
				Endpoint:   ep,
				Evidence:   []core.Evidence{anon.Evidence, legit.Evidence, out.Evidence},
				References: []string{"https://owasp.org/API-Security/editions/2023/en/0xa2-broken-authentication/", "https://cwe.mitre.org/data/definitions/321.html"},
				Timestamp:  time.Now(),
			}}, nil
		}
	}
	return nil, nil
}

func (AuthCheck) secondSignal(out, legit *outcome, ids *core.IdentityStore) bool {
	return bytes.Equal(out.Body, legit.Body) ||
		(ids.UserA.Username != "" && bytes.Contains(out.Body, []byte(ids.UserA.Username)))
}

// isLoginFailure distingue un intento fallido real. Algunas APIs (VAmPI)
// responden 200 con {"status":"fail"} en lugar de 401; si el 200 trae un
// token o status "success", no es un fallo y no sirve para medir bloqueo.
func isLoginFailure(out *outcome) bool {
	switch out.Status {
	case http.StatusUnauthorized, http.StatusBadRequest, http.StatusUnprocessableEntity:
		return true
	case http.StatusOK:
		var body map[string]any
		if json.Unmarshal(out.Body, &body) == nil {
			for _, k := range []string{"token", "access_token", "auth_token", "jwt"} {
				if s, ok := body[k].(string); ok && s != "" {
					return false
				}
			}
			if s, ok := body["status"].(string); ok && strings.EqualFold(s, "success") {
				return false
			}
		}
		return true
	default:
		return false
	}
}

func (c AuthCheck) loginRate(ctx context.Context, api core.TargetClient, ep core.Endpoint) ([]core.Finding, error) {
	const attempts = 5
	payload := map[string]string{"username": "chamaleon-probe", "password": "probe-wrong-password"}
	var first, last *outcome
	for i := 0; i < attempts; i++ {
		out, err := doRequestJSON(ctx, api, http.MethodPost, ep.Path, core.RoleAnon, "", payload, c.Red)
		if err != nil {
			return nil, err
		}
		if out.Status == http.StatusTooManyRequests || out.Status == http.StatusForbidden {
			return nil, nil
		}
		if out.Status >= http.StatusInternalServerError {
			return nil, nil
		}
		if !isLoginFailure(out) {
			return nil, nil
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
		Severity: core.SeverityMedium, Confidence: core.ConfidenceMedium, Intrusive: true,
		Summary:    fmt.Sprintf("Sin limitación de intentos de login: %d fallos consecutivos en %s sin 429 ni bloqueo (muestra acotada, no destructiva)", attempts, ep.Path),
		Endpoint:   ep,
		Evidence:   []core.Evidence{first.Evidence, last.Evidence},
		References: []string{"https://cwe.mitre.org/data/definitions/307.html"},
		Timestamp:  time.Now(),
	}}, nil
}
