package remediation

import (
	"strings"
	"testing"

	"github.com/chamaleon/audit-tool/internal/core"
)

func TestKBCompleta(t *testing.T) {
	g, err := NewGenerator()
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"bola", "auth:alg-none", "auth:login-rate", "misconfig:debug-json", "misconfig:env-file", "misconfig:swagger", "misconfig:headers", "misconfig:cors"} {
		if _, ok := g.entries[key]; !ok {
			t.Fatalf("falta entrada KB para %s", key)
		}
	}
}

func TestReglaParametrizada(t *testing.T) {
	g, _ := NewGenerator()
	f := &core.Finding{CheckID: "bola", Endpoint: core.Endpoint{Method: "GET", Path: "/books/v1/{book_title}"}}
	if err := g.Generate(f); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(f.DetectRule, "/books/v1/") {
		t.Fatal("la regla debe contener el prefijo real del endpoint")
	}
	if strings.Contains(f.DetectRule, "{{") {
		t.Fatal("la plantilla debe quedar renderizada")
	}
	if f.Remediation == "" || f.RuleFormat != "sigma" {
		t.Fatal("mitigación/formato incompletos")
	}
}

func TestFallbackYVersion(t *testing.T) {
	g, _ := NewGenerator()
	f := &core.Finding{CheckID: "auth", Variant: "desconocida", Endpoint: core.Endpoint{Path: "/x"}}
	if err := g.Generate(f); err != nil {
		t.Fatal("debe usar fallback por check_id")
	}
	if RulesetVersion == "" {
		t.Fatal("ruleset versionado obligatorio (R10)")
	}
	unknown := &core.Finding{CheckID: "noexiste"}
	if err := g.Generate(unknown); err == nil {
		t.Fatal("check sin contramedida debe error")
	}
}
