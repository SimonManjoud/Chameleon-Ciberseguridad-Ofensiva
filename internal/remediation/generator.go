package remediation

import (
	_ "embed"
	"encoding/json"
	"fmt"

	"github.com/chamaleon/audit-tool/internal/core"
)

//go:embed kb.json
var kbData []byte

type kbEntry struct {
	Mitigation    string `json:"mitigation"`
	DetectionRule string `json:"detection_rule"`
	RuleFormat    string `json:"rule_format"`
}

type Generator struct {
	entries map[string]kbEntry
}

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
	entry, ok := g.entries[f.CheckID]
	if !ok {
		return fmt.Errorf("no hay contramedida para check %s", f.CheckID)
	}
	f.Remediation = entry.Mitigation
	f.DetectRule = entry.DetectionRule
	f.RuleFormat = entry.RuleFormat
	return nil
}
