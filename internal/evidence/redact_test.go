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

func TestRedactsEnvFile(t *testing.T) {
	r := DefaultRedactor()
	in := []byte("DB_PASSWORD=labpass\nSECRET_KEY=labsecret\nexport AUTH_TOKEN=xyz\nAPI_KEY=abc\nDEBUG=true\n")
	out := string(r.RedactBody(in))
	for _, leak := range []string{"labpass", "labsecret", "xyz", "abc"} {
		if strings.Contains(out, leak) {
			t.Fatalf("fuga de secreto .env %q en %s", leak, out)
		}
	}
	if !strings.Contains(out, "DEBUG=true") {
		t.Fatalf("no debe redactar claves no sensibles: %s", out)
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

func TestRedactHeaderSensitiveSubstrings(t *testing.T) {
	r := DefaultRedactor()
	sensitive := []string{"X-API-Key", "X-Auth-Token", "X-Secret", "Set-Cookie", "X-Session-Id", "Proxy-Authorization"}
	for _, h := range sensitive {
		if got := r.RedactHeader(h, "valor-secreto"); got != "[REDACTED]" {
			t.Fatalf("%s debe redactarse, got %q", h, got)
		}
	}
}

func TestRedactsExpandedJSONKeys(t *testing.T) {
	r := DefaultRedactor()
	in := []byte(`{"auth_token":"aaa111","jwt":"bbb222","private_key":"ccc333","client_secret":"ddd444","x-api-key":"eee555"}`)
	out := string(r.RedactBody(in))
	for _, leak := range []string{"aaa111", "bbb222", "ccc333", "ddd444", "eee555"} {
		if strings.Contains(out, leak) {
			t.Fatalf("fuga de valor sensible %q en %s", leak, out)
		}
	}
	if strings.Count(out, "[REDACTED]") != 5 {
		t.Fatalf("deben redactarse las 5 claves: %s", out)
	}
}

func FuzzRedactor(f *testing.F) {
	f.Add([]byte(`{"password":"x"}`))
	f.Fuzz(func(t *testing.T, b []byte) {
		_ = DefaultRedactor().RedactBody(b) // no debe paniquear
	})
}
