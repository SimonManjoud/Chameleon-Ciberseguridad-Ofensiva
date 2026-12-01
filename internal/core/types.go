package core

import "time"

type Severity string

const (
	SeverityCritical Severity = "critical"
	SeverityHigh     Severity = "high"
	SeverityMedium   Severity = "medium"
	SeverityLow      Severity = "low"
)

type Confidence string

const (
	ConfidenceHigh   Confidence = "high"
	ConfidenceMedium Confidence = "medium"
	ConfidenceLow    Confidence = "low"
)

type Role string

const (
	RoleUserA  Role = "userA"
	RoleUserB  Role = "userB"
	RoleAnon   Role = "anonymous"
	RoleForged Role = "forged"
)

type Identity struct {
	Role     Role
	Username string
	Token    string
}

type Endpoint struct {
	Method string
	Path   string
	Params []string
	Source string
}

type Resource struct {
	Owner           Role
	OwnerUsername   string
	Name            string
	Value           string
	SensitiveMarker string
}

// Evidence: Label/Role implementan la trazabilidad baseline/attack/control (OBS-1, R12).
type Evidence struct {
	Label       string `json:"label,omitempty"`
	Role        string `json:"role,omitempty"`
	RequestRaw  string `json:"request"`
	ResponseRaw string `json:"response"`
	StatusCode  int    `json:"status_code"`
	BodyHash    string `json:"body_sha256"`
	Truncated   bool   `json:"truncated"`
}

type Finding struct {
	ID          string     `json:"id"`
	ScanID      string     `json:"scan_id"`
	CheckID     string     `json:"check_id"`
	Variant     string     `json:"variant,omitempty"`
	OWASP       string     `json:"owasp"`
	CWE         []string   `json:"cwe"`
	MITRE       []string   `json:"mitre_attck"`
	Severity    Severity   `json:"severity"`
	Confidence  Confidence `json:"confidence"`
	Intrusive   bool       `json:"intrusive"`
	Summary     string     `json:"summary"`
	Endpoint    Endpoint   `json:"endpoint"`
	Resource    string     `json:"resource,omitempty"`
	Evidence    []Evidence `json:"evidence"`
	Remediation string     `json:"remediation"`
	DetectRule  string     `json:"detection_rule"`
	RuleFormat  string     `json:"rule_format"`
	References  []string   `json:"references,omitempty"`
	Known       bool       `json:"known_from_baseline,omitempty"`
	Timestamp   time.Time  `json:"timestamp"`
}

// DedupKey: clave estable, independiente del reloj (R12). Las variantes
// scan-wide (headers/cors) colapsan a un único hallazgo por corrida.
func (f Finding) DedupKey() string {
	switch f.Variant {
	case "headers", "cors":
		return f.CheckID + "|" + f.Variant
	}
	return f.CheckID + "|" + f.Variant + "|" + f.Endpoint.Method + "|" + f.Endpoint.Path + "|" + f.Resource
}
