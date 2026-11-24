package checks

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"

	"github.com/chamaleon/audit-tool/internal/core"
)

type outcome struct {
	Status    int
	Header    http.Header
	Body      []byte
	Truncated bool
	Evidence  core.Evidence
}

var sensitiveJSONValue = regexp.MustCompile(`(?i)"(password|passwd|secret|token|access_token|authorization)"\s*:\s*"[^"]*"`)

func doRequest(ctx context.Context, api core.TargetClient, method, path string, token string) (*outcome, error) {
	u := strings.TrimSuffix(api.BaseURL(), "/") + path

	req, err := http.NewRequestWithContext(ctx, method, u, nil)
	if err != nil {
		return nil, err
	}

	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := api.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	limit := int64(1 << 20)
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, err
	}

	truncated := int64(len(body)) > limit
	if truncated {
		body = body[:limit]
	}

	sum := sha256.Sum256(body)

	rawReq := fmt.Sprintf("%s %s\n", method, path)
	if token != "" {
		rawReq += "Authorization: Bearer [REDACTED]\n"
	}

	rawResp := formatResponse(resp, body)

	return &outcome{
		Status:    resp.StatusCode,
		Header:    resp.Header.Clone(),
		Body:      body,
		Truncated: truncated,
		Evidence: core.Evidence{
			RequestRaw:  rawReq,
			ResponseRaw: rawResp,
			StatusCode:  resp.StatusCode,
			BodyHash:    hex.EncodeToString(sum[:]),
			Truncated:   truncated,
		},
	}, nil
}

func formatResponse(resp *http.Response, body []byte) string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "HTTP %d\n", resp.StatusCode)

	for k, vals := range resp.Header {
		if strings.EqualFold(k, "Set-Cookie") {
			continue
		}
		fmt.Fprintf(&sb, "%s: %s\n", k, strings.Join(vals, ", "))
	}

	red := redactBody(body)
	if len(red) > 4096 {
		red = red[:4096]
	}
	sb.Write(red)

	return sb.String()
}

func redactBody(body []byte) []byte {
	return sensitiveJSONValue.ReplaceAll(body, []byte(`"$1":"[REDACTED]"`))
}

func substitute(path, param, value string) string {
	return strings.ReplaceAll(path, "{"+param+"}", url.PathEscape(value))
}
