package checks

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/chamaleon/audit-tool/internal/core"
)

type BolaCheck struct{ Red core.Redactor }

func (BolaCheck) ID() string      { return "bola" }
func (BolaCheck) OWASP() string   { return "API1:2023" }
func (BolaCheck) Intrusive() bool { return true }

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
		attack, err := doRequest(ctx, api, ep.Method, pathB, ids.UserA.Token, c.Red)
		if err != nil {
			continue
		}
		owner, err := doRequest(ctx, api, ep.Method, pathB, ids.UserB.Token, c.Red)
		if err != nil {
			continue
		}
		anon, err := doRequest(ctx, api, ep.Method, pathB, "", c.Red)
		if err != nil {
			continue
		}
		if attack.Status != http.StatusOK || owner.Status != http.StatusOK {
			continue
		}
		if anon.Status != http.StatusUnauthorized && anon.Status != http.StatusForbidden {
			continue
		}
		// SEGUNDA señal (R12): el no-dueño recibe EXACTAMENTE el mismo recurso
		// que el dueño, y el marcador sensible está presente. Un 200 solo no basta.
		sameBody := len(attack.Body) > 0 && bytes.Equal(attack.Body, owner.Body)
		marker := resB.SensitiveMarker == "" || bytes.Contains(attack.Body, []byte(resB.SensitiveMarker))
		if !sameBody || !marker {
			continue
		}
		attack.Evidence.Label, attack.Evidence.Role = "attack", "userA"
		owner.Evidence.Label, owner.Evidence.Role = "baseline", "userB"
		anon.Evidence.Label, anon.Evidence.Role = "control", "anonymous"

		ownerName := resB.OwnerUsername
		if ownerName == "" {
			ownerName = ids.UserB.Username
		}
		findings = append(findings, core.Finding{
			CheckID: "bola",
			OWASP:   "API1:2023", CWE: []string{"CWE-639", "CWE-285"},
			MITRE:    []string{"T1087", "T1213"},
			Severity: core.SeverityHigh, Confidence: core.ConfidenceHigh,
			Intrusive: true,
			Summary: fmt.Sprintf(
				"BOLA confirmada: el token de %s accedió al recurso %s perteneciente a %s (cuerpo idéntico al del dueño)",
				ids.UserA.Username, resB.Value, ownerName),
			Endpoint:   ep,
			Resource:   resB.Value,
			Evidence:   []core.Evidence{attack.Evidence, owner.Evidence, anon.Evidence},
			References: []string{"https://owasp.org/API-Security/editions/2023/en/0xa1-broken-object-level-authorization/"},
			Timestamp:  time.Now(),
		})
	}
	return findings, nil
}
