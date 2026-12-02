package remediation

import (
	"testing"

	"github.com/chamaleon/audit-tool/internal/core"
)

func TestGenerateDedupesReferences(t *testing.T) {
	g, err := NewGenerator()
	if err != nil {
		t.Fatalf("NewGenerator: %v", err)
	}
	dup := "https://owasp.org/API-Security/editions/2023/en/0xa1-broken-object-level-authorization/"
	f := &core.Finding{
		CheckID:    "bola",
		References: []string{dup, dup},
		Endpoint:   core.Endpoint{Method: "GET", Path: "/books/v1/x"},
	}
	if err := g.Generate(f); err != nil {
		t.Fatalf("Generate: %v", err)
	}
	seen := map[string]int{}
	for _, r := range f.References {
		seen[r]++
	}
	for r, n := range seen {
		if n > 1 {
			t.Fatalf("referencia duplicada %q (x%d)", r, n)
		}
	}
}
