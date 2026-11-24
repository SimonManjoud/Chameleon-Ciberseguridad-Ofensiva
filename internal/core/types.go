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
	Name            string
	Value           string
	SensitiveMarker string
}

type Evidence struct {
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
	OWASP       string     `json:"owasp"`
	CWE         []string   `json:"cwe"`
	MITRE       []string   `json:"mitre_attck"`
	Severity    Severity   `json:"severity"`
	Confidence  Confidence `json:"confidence"`
	Summary     string     `json:"summary"`
	Endpoint    Endpoint   `json:"endpoint"`
	Evidence    []Evidence `json:"evidence"`
	Remediation string     `json:"remediation"`
	DetectRule  string     `json:"detection_rule"`
	RuleFormat  string     `json:"rule_format"`
	Timestamp   time.Time  `json:"timestamp"`
}
