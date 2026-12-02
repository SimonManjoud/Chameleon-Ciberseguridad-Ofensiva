package remediation

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"
	"text/template"

	"github.com/chamaleon/audit-tool/internal/core"
)

//go:embed kb.json
var kbData []byte

// RulesetVersion viaja a cada reporte (R10).
const RulesetVersion = "2026.11.1"

type kbEntry struct {
	Mitigation    string   `json:"mitigation"`
	DetectionRule string   `json:"detection_rule"`
	RuleFormat    string   `json:"rule_format"`
	References    []string `json:"references"`
}

type Generator struct{ entries map[string]kbEntry }

func NewGenerator() (*Generator, error) {
	var entries map[string]kbEntry
	if err := json.Unmarshal(kbData, &entries); err != nil {
		return nil, fmt.Errorf("kb.json inválido: %w", err)
	}
	return &Generator{entries: entries}, nil
}

func (g *Generator) Generate(f *core.Finding) error {
	if f == nil {
		return fmt.Errorf("finding nulo")
	}
	key := f.CheckID
	if f.Variant != "" {
		key = f.CheckID + ":" + f.Variant
	}
	entry, ok := g.entries[key]
	if !ok {
		entry, ok = g.entries[f.CheckID]
	}
	if !ok {
		return fmt.Errorf("no hay contramedida para %s", key)
	}
	f.Remediation = entry.Mitigation
	f.RuleFormat = entry.RuleFormat
	f.References = dedupRefs(append(f.References, entry.References...)...)

	prefix := f.Endpoint.Path
	if i := strings.Index(prefix, "{"); i >= 0 {
		prefix = prefix[:i]
	}
	tpl, err := template.New("rule").Parse(entry.DetectionRule)
	if err != nil {
		return fmt.Errorf("plantilla de regla inválida: %w", err)
	}
	var sb strings.Builder
	data := struct{ Path, PathPrefix, Method, CheckID, Variant string }{
		f.Endpoint.Path, prefix, f.Endpoint.Method, f.CheckID, f.Variant,
	}
	if err := tpl.Execute(&sb, data); err != nil {
		return err
	}
	f.DetectRule = sb.String()
	return nil
}

func dedupRefs(refs ...string) []string {
	seen := map[string]bool{}
	var out []string
	for _, r := range refs {
		if r != "" && !seen[r] {
			seen[r] = true
			out = append(out, r)
		}
	}
	return out
}
