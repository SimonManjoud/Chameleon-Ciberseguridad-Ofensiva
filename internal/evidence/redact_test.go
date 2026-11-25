package evidence

import (
	"strings"
	"testing"
)

func TestRedactsStringAndNumericSecrets(t *testing.T) {
	r := DefaultRedactor()
	in := []byte(`{"password":"secreto","secret":42,"password":123456,"token":true,"nested":{"api_key":"abc"}}`)
	out := string(r.RedactBody(in))
	for _, leak := range []string{"secreto", "42", "123456", "abc"} {
		if strings.Contains(out, leak) {
			t.Fatalf("fuga de valor sensible %q en %s", leak, out)
		}
	}
	if !strings.Contains(out, "[REDACTED]") {
		t.Fatal("debe redactar")
	}
}

func TestRedactHeader(t *testing.T) {
	r := DefaultRedactor()
	if r.RedactHeader("Authorization", "Bearer xyz") != "[REDACTED]" {
		t.Fatal("Authorization debe redactarse")
	}
	if r.RedactHeader("Content-Type", "application/json") != "application/json" {
		t.Fatal("headers no sensibles se conservan")
	}
}

func FuzzRedactor(f *testing.F) {
	f.Add([]byte(`{"password":"x"}`))
	f.Fuzz(func(t *testing.T, b []byte) {
		_ = DefaultRedactor().RedactBody(b) // no debe paniquear
	})
}
