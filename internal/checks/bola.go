package checks

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/chamaleon/audit-tool/internal/core"
)

type BolaCheck struct{}

func (BolaCheck) ID() string      { return "bola" }
func (BolaCheck) OWASP() string   { return "API1:2023" }
func (BolaCheck) Intrusive() bool { return true }

func (BolaCheck) Run(ctx context.Context, api core.TargetClient, ep core.Endpoint, ids *core.IdentityStore) ([]core.Finding, error) {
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

		attack, err := doRequest(ctx, api, ep.Method, pathB, ids.UserA.Token)
		if err != nil {
			continue
		}

		owner, err := doRequest(ctx, api, ep.Method, pathB, ids.UserB.Token)
		if err != nil {
			continue
		}

		anon, err := doRequest(ctx, api, ep.Method, pathB, "")
		if err != nil {
			continue
		}

		if attack.Status != http.StatusOK || owner.Status != http.StatusOK {
			continue
		}
		if anon.Status != http.StatusUnauthorized && anon.Status != http.StatusForbidden {
			continue
		}

		markerFound := resB.SensitiveMarker == "" || bytes.Contains(attack.Body, []byte(resB.SensitiveMarker))
		if !markerFound {
			continue
		}

		findings = append(findings, core.Finding{
			CheckID:    "bola",
			OWASP:      "API1:2023",
			CWE:        []string{"CWE-639", "CWE-285"},
			MITRE:      []string{"T1087", "T1213"},
			Severity:   core.SeverityHigh,
			Confidence: core.ConfidenceHigh,
			Summary: fmt.Sprintf(
				"BOLA confirmada: el token de %s accedió al recurso %s perteneciente a %s",
				ids.UserA.Username,
				resB.Value,
				ids.UserB.Username,
			),
			Endpoint: ep,
			Evidence: []core.Evidence{
				attack.Evidence,
				owner.Evidence,
				anon.Evidence,
			},
			Timestamp: time.Now(),
		})
	}

	return findings, nil
}
