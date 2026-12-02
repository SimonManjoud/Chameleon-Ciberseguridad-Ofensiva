package evidence

import (
	"regexp"
	"strings"
)

// Redactor compartido (R8). Cubre valores string, numéricos, booleanos y null
// de claves sensibles en JSON, y líneas CLAVE=valor de archivos .env.
// Configurable por lista de claves para el caso JSON.
type Redactor struct {
	re    *regexp.Regexp
	envRe *regexp.Regexp
}

func NewRedactor(keys ...string) *Redactor {
	if len(keys) == 0 {
		keys = []string{
			"password", "passwd", "secret", "token", "access_token", "refresh_token",
			"auth_token", "jwt", "authorization", "api_key", "apikey", "x-api-key",
			"private_key", "client_secret", "credentials",
		}
	}
	alt := strings.Join(keys, "|")
	re := regexp.MustCompile(`(?i)"(` + alt + `)"\s*:\s*("(?:[^"\\]|\\.)*"|-?\d+(?:\.\d+)?(?:[eE][+-]?\d+)?|true|false|null)`)
	// .env y archivos de configuración: una clave sensible seguida de "=valor".
	// Se exige que la clave no tenga espacios para no redactar prosa.
	envRe := regexp.MustCompile(`(?im)^([ \t]*(?:export[ \t]+)?[A-Za-z0-9_.-]*(?:PASSWORD|PASSWD|PASS|SECRET|TOKEN|API[_-]?KEY|ACCESS[_-]?KEY|PRIVATE[_-]?KEY|CREDENTIALS?)[A-Za-z0-9_.-]*[ \t]*=[ \t]*)([^\r\n]*)`)
	return &Redactor{re: re, envRe: envRe}
}

func DefaultRedactor() *Redactor { return NewRedactor() }

func (r *Redactor) RedactBody(body []byte) []byte {
	if r == nil {
		return body
	}
	if r.re != nil {
		body = r.re.ReplaceAll(body, []byte(`"$1":"[REDACTED]"`))
	}
	if r.envRe != nil {
		body = r.envRe.ReplaceAll(body, []byte(`$1[REDACTED]`))
	}
	return body
}

// sensitiveHeaderMarkers: una cabecera se redacta si su nombre contiene alguna
// de estas subcadenas (comparación case-insensitive). Cubre Authorization,
// X-API-Key, X-Auth-Token, Cookie, Set-Cookie, X-Session-Id, etc.
var sensitiveHeaderMarkers = []string{"token", "key", "secret", "auth", "cookie", "session"}

func (r *Redactor) RedactHeader(name, value string) string {
	n := strings.ToLower(name)
	for _, marker := range sensitiveHeaderMarkers {
		if strings.Contains(n, marker) {
			return "[REDACTED]"
		}
	}
	return value
}
