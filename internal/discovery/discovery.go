package discovery

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	"github.com/chamaleon/audit-tool/internal/core"
)

const maxSpecBytes = 8 << 20
const maxJSONDepth = 32

var destructivePaths = map[string]bool{"/createdb": true}

// Load: spec puede ser ruta local o URL http(s). La URL se pide vía TargetClient,
// de modo que el scope y los presupuestos se aplican también al descubrimiento.
func Load(ctx context.Context, specPath string, api core.TargetClient) ([]core.Endpoint, error) {
	if specPath != "" {
		var data []byte
		var err error
		if strings.HasPrefix(specPath, "http://") || strings.HasPrefix(specPath, "https://") {
			data, err = fetchSpec(ctx, api, specPath)
		} else {
			data, err = os.ReadFile(specPath)
		}
		if err != nil {
			return nil, fmt.Errorf("lectura de spec OpenAPI: %w", err)
		}
		return ParseOpenAPI(data)
	}
	return DefaultLabEndpoints(), nil
}

func fetchSpec(ctx context.Context, api core.TargetClient, rawURL string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	resp, err := api.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("spec respondió %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxSpecBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxSpecBytes {
		return nil, fmt.Errorf("spec excede %d bytes", maxSpecBytes)
	}
	return data, nil
}

// DefaultLabEndpoints: perfil VAmPI + candidatos de wordlist acotada (T1595.003).
func DefaultLabEndpoints() []core.Endpoint {
	return []core.Endpoint{
		{Method: "GET", Path: "/books/v1/{book_title}", Params: []string{"book_title"}, Source: "lab-profile"},
		{Method: "GET", Path: "/books/v1", Source: "lab-profile"},
		{Method: "GET", Path: "/users/v1/me", Source: "lab-profile"},
		{Method: "GET", Path: "/me", Source: "lab-profile"},
		{Method: "POST", Path: "/users/v1/login", Source: "lab-profile"},
		{Method: "GET", Path: "/users/v1/_debug", Source: "lab-profile"},
		{Method: "GET", Path: "/openapi.json", Source: "wordlist"},
		{Method: "GET", Path: "/swagger.json", Source: "wordlist"},
		{Method: "GET", Path: "/.env", Source: "wordlist"},
	}
}

// guardJSON: parser defensivo (R2) — límite de profundidad y tamaño antes de Unmarshal.
func guardJSON(data []byte) error {
	if len(data) > maxSpecBytes {
		return fmt.Errorf("spec excede %d bytes", maxSpecBytes)
	}
	depth := 0
	inStr, esc := false, false
	for _, b := range data {
		if inStr {
			switch {
			case esc:
				esc = false
			case b == '\\':
				esc = true
			case b == '"':
				inStr = false
			}
			continue
		}
		switch b {
		case '"':
			inStr = true
		case '{', '[':
			depth++
			if depth > maxJSONDepth {
				return errors.New("profundidad JSON excedida (parser defensivo)")
			}
		case '}', ']':
			depth--
		}
	}
	return nil
}

func ParseOpenAPI(data []byte) ([]core.Endpoint, error) {
	if err := guardJSON(data); err != nil {
		return nil, err
	}
	var doc map[string]any
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("JSON inválido en especificación OpenAPI: %w", err)
	}
	pathsRaw, ok := doc["paths"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("la especificación no contiene paths")
	}
	methodSet := map[string]bool{"get": true, "post": true, "put": true, "delete": true, "patch": true, "head": true, "options": true}
	var endpoints []core.Endpoint
	for path, itemRaw := range pathsRaw {
		if destructivePaths[path] {
			continue
		}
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
				Method: strings.ToUpper(method), Path: path,
				Params: dedupe(params), Source: "openapi",
			})
		}
	}
	if len(endpoints) == 0 {
		return nil, fmt.Errorf("no se encontraron endpoints en la especificación")
	}
	return endpoints, nil
}

// HarvestBooks: cosecha ACTIVA de identificadores desde la respuesta JSON de la
// API (OBS-2: sondeo activo T1595.003; recolección T1213 si son datos ajenos).
func HarvestBooks(ctx context.Context, api core.TargetClient, ids *core.IdentityStore) error {
	if ids == nil || ids.UserA == nil || ids.UserA.Token == "" {
		return nil
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimSuffix(api.BaseURL(), "/")+"/books/v1", nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+ids.UserA.Token)
	resp, err := api.Do(ctx, req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode != http.StatusOK {
		return nil
	}
	type bookItem struct {
		BookTitle string `json:"book_title"`
		Owner     string `json:"owner"` // labtarget
		User      string `json:"user"`  // VAmPI
	}
	var doc struct {
		Lower []bookItem `json:"books"`
		Upper []bookItem `json:"Books"`
	}
	if json.Unmarshal(body, &doc) != nil {
		return nil
	}
	for _, b := range append(doc.Lower, doc.Upper...) {
		if b.BookTitle == "" {
			continue
		}
		owner := b.Owner
		if owner == "" {
			owner = b.User
		}
		dup := false
		for _, r := range ids.Resources {
			if r.Value == b.BookTitle {
				dup = true
				break
			}
		}
		if dup {
			continue
		}
		role := core.RoleUserB
		if owner == ids.UserA.Username {
			role = core.RoleUserA
		}
		if owner == "" && ids.UserB != nil {
			owner = ids.UserB.Username // sin metadato de dueño: se asume el segundo usuario
		}
		ids.Resources = append(ids.Resources, core.Resource{Owner: role, OwnerUsername: owner, Name: "book", Value: b.BookTitle, SensitiveMarker: "secret"})
	}
	return nil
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
