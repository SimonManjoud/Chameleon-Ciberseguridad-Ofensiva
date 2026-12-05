package checks

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/chamaleon/audit-tool/internal/core"
)

type BolaCheck struct{ Red core.Redactor }

func (BolaCheck) ID() string      { return "bola" }
func (BolaCheck) OWASP() string   { return "API1:2023" }
func (BolaCheck) Intrusive() bool { return true }

// ownerFromBody extrae el dueño real declarado por la API (owner/user).
// Evita atribuir la propiedad al usuario equivocado cuando el recurso
// pertenece a un tercero (p. ej. admin) y no al usuario B.
func ownerFromBody(body []byte) string {
	var doc map[string]any
	if json.Unmarshal(body, &doc) != nil {
		return ""
	}
	for _, k := range []string{"owner", "user"} {
		if s, ok := doc[k].(string); ok && s != "" {
			return s
		}
	}
	return ""
}

func (c BolaCheck) Run(ctx context.Context, api core.TargetClient, ep core.Endpoint, ids *core.IdentityStore) ([]core.Finding, error) {
	if ep.Method != http.MethodGet || len(ep.Params) == 0 {
		return nil, nil
	}
	if ids == nil || ids.UserA == nil || ids.UserB == nil {
		return nil, nil
	}
	if ids.UserA.Token == "" || ids.UserB.Token == "" {
		return nil, nil
	}
	resourcesB := ids.ResourceByOwner(core.RoleUserB)
	if len(resourcesB) == 0 {
		return nil, nil
	}
	var findings []core.Finding
	for _, resB := range resourcesB {
		pathB := substitute(ep.Path, ep.Params[0], resB.Value)
		attack, err := doRequest(ctx, api, ep.Method, pathB, core.RoleUserA, ids.UserA.Token, c.Red)
		if err != nil {
			continue
		}
		owner, err := doRequest(ctx, api, ep.Method, pathB, core.RoleUserB, ids.UserB.Token, c.Red)
		if err != nil {
			continue
		}
		anon, err := doRequest(ctx, api, ep.Method, pathB, core.RoleAnon, "", c.Red)
		if err != nil {
			continue
		}
		if attack.Status != http.StatusOK || owner.Status != http.StatusOK {
			continue
		}
		if anon.Status != http.StatusUnauthorized && anon.Status != http.StatusForbidden {
			continue
		}
		// SEGUNDA señal (R12): cuerpo idéntico + marcador sensible. Un 200 solo no basta.
		sameBody := len(attack.Body) > 0 && bytes.Equal(attack.Body, owner.Body)
		marker := resB.SensitiveMarker == "" || bytes.Contains(attack.Body, []byte(resB.SensitiveMarker))
		if !sameBody || !marker {
			continue
		}
		// Dueño real declarado por la respuesta; fallback a metadatos de cosecha.
		realOwner := ownerFromBody(attack.Body)
		if realOwner == "" {
			realOwner = resB.OwnerUsername
		}
		if realOwner == "" {
			realOwner = ids.UserB.Username
		}
		// Si el recurso es del propio atacante, no es BOLA.
		if realOwner == ids.UserA.Username {
			continue
		}
		attack.Evidence.Label, attack.Evidence.Role = "attack", "userA"
		anon.Evidence.Label, anon.Evidence.Role = "control", "anonymous"
		// La segunda petición solo es "dueño" si userB es realmente el dueño.
		baselineLabel, secondSignal := "baseline", "cuerpo idéntico al del dueño"
		if realOwner != ids.UserB.Username {
			baselineLabel, secondSignal = "corroboration", "cuerpo idéntico al de otro usuario no dueño"
		}
		owner.Evidence.Label, owner.Evidence.Role = baselineLabel, "userB"
		findings = append(findings, core.Finding{
			CheckID: "bola",
			OWASP:   "API1:2023", CWE: []string{"CWE-639", "CWE-285"},
			// T1213: recolección de datos de otros usuarios. El descubrimiento de IDs
			// de objeto se mapea en reconocimiento (T1595.003); T1087 (Account
			// Discovery) no aplica a objetos de negocio, solo a cuentas.
			MITRE:    []string{"T1213"},
			Severity: core.SeverityHigh, Confidence: core.ConfidenceHigh,
			Intrusive: true,
			Summary: fmt.Sprintf(
				"BOLA confirmada: el token de %s accedió al recurso %s perteneciente a %s (%s)",
				ids.UserA.Username, resB.Value, realOwner, secondSignal),
			Endpoint:   ep,
			Resource:   resB.Value,
			Evidence:   []core.Evidence{attack.Evidence, owner.Evidence, anon.Evidence},
			References: []string{"https://owasp.org/API-Security/editions/2023/en/0xa1-broken-object-level-authorization/"},
			Timestamp:  time.Now(),
		})
	}
	return findings, nil
}
