package config

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"

	"github.com/chamaleon/audit-tool/internal/core"
	"github.com/chamaleon/audit-tool/internal/jwt"
)

// LoadIdentities: secretos SOLO por entorno (R8). Nunca por flags.
func LoadIdentities(ctx context.Context, userA, userB string, api core.TargetClient) (*core.IdentityStore, error) {
	tokenA := os.Getenv("CHAMALEON_TOKEN_A")
	tokenB := os.Getenv("CHAMALEON_TOKEN_B")
	passA := os.Getenv("CHAMALEON_PASSWORD_A")
	passB := os.Getenv("CHAMALEON_PASSWORD_B")

	var err error
	if tokenA == "" && passA != "" && userA != "" {
		if tokenA, err = login(ctx, api, userA, passA); err != nil {
			return nil, fmt.Errorf("login userA: %w", err)
		}
	}
	if tokenB == "" && passB != "" && userB != "" {
		if tokenB, err = login(ctx, api, userB, passB); err != nil {
			return nil, fmt.Errorf("login userB: %w", err)
		}
	}

	forgedToken := ""
	if userA != "" {
		if forgedToken, err = jwt.ForgeNone(map[string]any{"username": userA, "sub": userA}); err != nil {
			return nil, fmt.Errorf("forja de token: %w", err)
		}
	}

	ids := &core.IdentityStore{
		UserA:  &core.Identity{Role: core.RoleUserA, Username: userA, Token: tokenA},
		UserB:  &core.Identity{Role: core.RoleUserB, Username: userB, Token: tokenB},
		Anon:   &core.Identity{Role: core.RoleAnon},
		Forged: &core.Identity{Role: core.RoleForged, Username: userA, Token: forgedToken},
	}

	marker := os.Getenv("CHAMALEON_SENSITIVE_MARKER")
	if marker == "" {
		marker = "secret"
	}
	if v := os.Getenv("CHAMALEON_BOOK_A"); v != "" {
		ids.Resources = append(ids.Resources, core.Resource{Owner: core.RoleUserA, OwnerUsername: userA, Name: "book", Value: v, SensitiveMarker: marker})
	}
	if v := os.Getenv("CHAMALEON_BOOK_B"); v != "" {
		ids.Resources = append(ids.Resources, core.Resource{Owner: core.RoleUserB, OwnerUsername: userB, Name: "book", Value: v, SensitiveMarker: marker})
	}
	return ids, nil
}

func login(ctx context.Context, api core.TargetClient, username, password string) (string, error) {
	payload, err := json.Marshal(map[string]string{"username": username, "password": password})
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, api.BaseURL()+"/users/v1/login", bytes.NewReader(payload))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := api.Do(ctx, req) // POST: el Proxy NUNCA lo reintenta (R3).
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, api.MaxBodyBytes()))
	if err != nil {
		return "", err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("status %d en login", resp.StatusCode)
	}
	var out map[string]any
	if err := json.Unmarshal(body, &out); err != nil {
		return "", fmt.Errorf("respuesta de login no es JSON: %w", err)
	}
	for _, k := range []string{"token", "access_token", "jwt", "auth_token"} {
		if s, ok := out[k].(string); ok && s != "" {
			return s, nil
		}
	}
	return "", fmt.Errorf("token no encontrado en respuesta de login")
}
