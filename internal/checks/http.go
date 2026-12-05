package checks

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"

	"github.com/chamaleon/audit-tool/internal/core"
	"github.com/chamaleon/audit-tool/internal/evidence"
)

type outcome struct {
	Status    int
	Header    http.Header
	Body      []byte // cuerpo ORIGINAL en memoria: solo para el oráculo, nunca se persiste
	Truncated bool
	Evidence  core.Evidence
}

func doRequest(ctx context.Context, api core.TargetClient, method, path string, role core.Role, token string, red core.Redactor) (*outcome, error) {
	return doRequestJSON(ctx, api, method, path, role, token, nil, red)
}

func doRequestJSON(ctx context.Context, api core.TargetClient, method, path string, role core.Role, token string, payload any, red core.Redactor) (*outcome, error) {
	if red == nil {
		red = evidence.DefaultRedactor()
	}
	u := strings.TrimSuffix(api.BaseURL(), "/") + path
	var pb []byte
	var rdr io.Reader
	if payload != nil {
		var err error
		pb, err = json.Marshal(payload)
		if err != nil {
			return nil, err
		}
		rdr = bytes.NewReader(pb)
	}
	req, err := http.NewRequestWithContext(ctx, method, u, rdr)
	if err != nil {
		return nil, err
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if pb != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := api.Do(core.WithRequestRole(ctx, role), req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	limit := api.MaxBodyBytes() // R2: límite configurable, no hardcodeado
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, err
	}
	truncated := int64(len(body)) > limit
	if truncated {
		body = body[:limit]
	}

	redBody := red.RedactBody(body)
	if len(redBody) > 4096 {
		redBody = redBody[:4096]
		truncated = true
	}
	// R10: hash sobre los bytes EXACTOS almacenados (tras la línea en blanco).
	sum := sha256.Sum256(redBody)

	rawReq := fmt.Sprintf("%s %s\n", method, path)
	if token != "" {
		rawReq += "Authorization: Bearer [REDACTED]\n"
	}
	if pb != nil {
		rawReq += "Content-Type: application/json\n\n" + string(red.RedactBody(pb))
	}
	return &outcome{
		Status:    resp.StatusCode,
		Header:    resp.Header.Clone(),
		Body:      body,
		Truncated: truncated,
		Evidence: core.Evidence{
			RequestRaw:  rawReq,
			ResponseRaw: formatResponse(resp, redBody, red),
			StatusCode:  resp.StatusCode,
			BodyHash:    hex.EncodeToString(sum[:]),
			Truncated:   truncated,
		},
	}, nil
}

func formatResponse(resp *http.Response, redBody []byte, red core.Redactor) string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "HTTP %d\n", resp.StatusCode)
	keys := make([]string, 0, len(resp.Header))
	for k := range resp.Header {
		keys = append(keys, k)
	}
	sort.Strings(keys) // orden determinista (reproducibilidad)
	for _, k := range keys {
		for _, v := range resp.Header[k] {
			fmt.Fprintf(&sb, "%s: %s\n", k, red.RedactHeader(k, v))
		}
	}
	sb.WriteByte('\n') // el cuerpo empieza aquí; BodyHash = sha256 de lo que sigue
	sb.Write(redBody)
	return sb.String()
}

func substitute(path, param, value string) string {
	return strings.ReplaceAll(path, "{"+param+"}", url.PathEscape(value))
}
