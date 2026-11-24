package discovery

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/chamaleon/audit-tool/internal/core"
)

func Load(ctx context.Context, specPath string) ([]core.Endpoint, error) {
	if specPath != "" {
		data, err := os.ReadFile(specPath)
		if err != nil {
			return nil, fmt.Errorf("lectura de spec OpenAPI: %w", err)
		}
		return ParseOpenAPI(data)
	}

	// Perfil de laboratorio VAmPI.
	// En el anteproyecto se establecen estos endpoints relevantes.
	return DefaultVAmPIEndpoints(), nil
}

func DefaultVAmPIEndpoints() []core.Endpoint {
	return []core.Endpoint{
		{
			Method: "GET",
			Path:   "/books/v1/{book_title}",
			Params: []string{"book_title"},
			Source: "lab-profile",
		},
		{
			Method: "GET",
			Path:   "/users/v1/me",
			Source: "lab-profile",
		},
		{
			Method: "POST",
			Path:   "/users/v1/login",
			Source: "lab-profile",
		},
		{
			Method: "GET",
			Path:   "/users/v1/_debug",
			Source: "lab-profile",
		},
	}
}

func ParseOpenAPI(data []byte) ([]core.Endpoint, error) {
	var doc map[string]any
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("JSON inválido en especificación OpenAPI: %w", err)
	}

	pathsRaw, ok := doc["paths"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("la especificación no contiene paths")
	}

	var endpoints []core.Endpoint
	methodSet := map[string]bool{
		"get": true, "post": true, "put": true, "delete": true, "patch": true, "head": true, "options": true,
	}

	for path, itemRaw := range pathsRaw {
		item, ok := itemRaw.(map[string]any)
		if !ok {
			continue
		}

		commonParams := extractParameters(item["parameters"])

		for methodRaw, opRaw := range item {
			method := strings.ToLower(methodRaw)
			if !methodSet[method] {
				continue
			}

			params := append([]string{}, commonParams...)
			if op, ok := opRaw.(map[string]any); ok {
				params = append(params, extractParameters(op["parameters"])...)
			}

			endpoints = append(endpoints, core.Endpoint{
				Method: strings.ToUpper(method),
				Path:   path,
				Params: dedupe(params),
				Source: "openapi",
			})
		}
	}

	if len(endpoints) == 0 {
		return nil, fmt.Errorf("no se encontraron endpoints en la especificación")
	}

	return endpoints, nil
}

func extractParameters(raw any) []string {
	arr, ok := raw.([]any)
	if !ok {
		return nil
	}

	var out []string
	for _, pRaw := range arr {
		p, ok := pRaw.(map[string]any)
		if !ok {
			continue
		}
		in, _ := p["in"].(string)
		name, _ := p["name"].(string)
		if in == "path" && name != "" {
			out = append(out, name)
		}
	}
	return out
}

func dedupe(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, v := range in {
		if !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}
