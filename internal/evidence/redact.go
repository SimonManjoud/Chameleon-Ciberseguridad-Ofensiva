package evidence

import (
	"regexp"
	"strings"
)

// Redactor compartido (R8). Cubre valores string, numéricos, booleanos y null
// de claves sensibles. Configurable por lista de claves.
type Redactor struct {
	re *regexp.Regexp
}

func NewRedactor(keys ...string) *Redactor {
	if len(keys) == 0 {
		keys = []string{"password", "passwd", "secret", "token", "access_token", "refresh_token", "authorization", "api_key", "apikey", "credentials"}
	}
	alt := strings.Join(keys, "|")
	re := regexp.MustCompile(`(?i)"(` + alt + `)"\s*:\s*("(?:[^"\\]|\\.)*"|-?\d+(?:\.\d+)?(?:[eE][+-]?\d+)?|true|false|null)`)
	return &Redactor{re: re}
}

func DefaultRedactor() *Redactor { return NewRedactor() }

func (r *Redactor) RedactBody(body []byte) []byte {
	return r.re.ReplaceAll(body, []byte(`"$1":"[REDACTED]"`))
}

func (r *Redactor) RedactHeader(name, value string) string {
	switch strings.ToLower(name) {
	case "authorization", "proxy-authorization", "cookie", "set-cookie":
		return "[REDACTED]"
	}
	return value
}
