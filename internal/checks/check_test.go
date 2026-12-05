package checks

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/chamaleon/audit-tool/internal/core"
	"github.com/chamaleon/audit-tool/internal/jwt"
	"github.com/chamaleon/audit-tool/internal/safeguards"
	"github.com/chamaleon/audit-tool/internal/transport"
)

func newClientCfg(t *testing.T, base string, cfg transport.Config) core.TargetClient {
	t.Helper()
	c, err := transport.NewClient(context.Background(), base, safeguards.DefaultLabScope(), cfg)
	if err != nil {
		t.Fatalf("transport.NewClient: %v", err)
	}
	return c
}

func newClient(t *testing.T, base string) core.TargetClient {
	return newClientCfg(t, base, transport.DefaultConfig(1))
}

func testIDs(forged string) *core.IdentityStore {
	return &core.IdentityStore{
		UserA:  &core.Identity{Role: core.RoleUserA, Username: "userA", Token: "tokenA"},
		UserB:  &core.Identity{Role: core.RoleUserB, Username: "userB", Token: "tokenB"},
		Anon:   &core.Identity{Role: core.RoleAnon},
		Forged: &core.Identity{Role: core.RoleForged, Username: "userA", Token: forged},
		Resources: []core.Resource{
			{Owner: core.RoleUserA, Value: "bookA", SensitiveMarker: "secret"},
			{Owner: core.RoleUserB, Value: "bookB", SensitiveMarker: "secret"},
		},
	}
}

func bearer(r *http.Request) string {
	return strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
}

// --- BOLA ---

func TestBOLAPositiveAndLabels(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if bearer(r) == "" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Write([]byte(`{"owner":"userB","secret":"SECRET_bookB"}`))
	}))
	defer srv.Close()
	ep := core.Endpoint{Method: "GET", Path: "/books/v1/{book_title}", Params: []string{"book_title"}}
	fs, err := BolaCheck{}.Run(context.Background(), newClient(t, srv.URL), ep, testIDs(""))
	if err != nil || len(fs) != 1 {
		t.Fatalf("esperado 1 hallazgo BOLA, got %d (err=%v)", len(fs), err)
	}
	if fs[0].Resource != "bookB" || fs[0].Evidence[0].Label != "attack" || fs[0].Evidence[2].Label != "control" {
		t.Fatal("resource/labels de evidencia incorrectos")
	}
}

func TestBOLANegativeForbidden(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch bearer(r) {
		case "":
			w.WriteHeader(http.StatusUnauthorized)
		case "tokenB":
			w.Write([]byte(`{"owner":"userB","secret":"SECRET_bookB"}`))
		default:
			w.WriteHeader(http.StatusForbidden) // API segura: cross-access rechazado
		}
	}))
	defer srv.Close()
	ep := core.Endpoint{Method: "GET", Path: "/books/v1/{book_title}", Params: []string{"book_title"}}
	fs, _ := BolaCheck{}.Run(context.Background(), newClient(t, srv.URL), ep, testIDs(""))
	if len(fs) != 0 {
		t.Fatal("oráculo no debe marcar sobre 403 (caso negativo)")
	}
}

func TestBOLANegativeOwnDataOnly(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch bearer(r) {
		case "":
			w.WriteHeader(http.StatusUnauthorized)
		case "tokenA":
			w.Write([]byte(`{"owner":"userA","secret":"SECRET_A"}`)) // devuelve SU propio recurso
		default:
			w.Write([]byte(`{"owner":"userB","secret":"SECRET_B"}`))
		}
	}))
	defer srv.Close()
	ep := core.Endpoint{Method: "GET", Path: "/books/v1/{book_title}", Params: []string{"book_title"}}
	fs, _ := BolaCheck{}.Run(context.Background(), newClient(t, srv.URL), ep, testIDs(""))
	if len(fs) != 0 {
		t.Fatal("cuerpos distintos ⇒ no es BOLA (segunda señal)")
	}
}

// --- AUTH alg:none ---

func authServer(t *testing.T, acceptForged bool, forged string) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tok := bearer(r)
		if tok == "tokenA" || (acceptForged && tok == forged) {
			w.Write([]byte(`{"username":"userA"}`))
			return
		}
		w.WriteHeader(http.StatusUnauthorized)
	}))
}

func TestAuthPositive(t *testing.T) {
	forged, _ := jwt.ForgeNone(map[string]any{"username": "userA"})
	srv := authServer(t, true, forged)
	defer srv.Close()
	ep := core.Endpoint{Method: "GET", Path: "/users/v1/me"}
	fs, err := AuthCheck{}.Run(context.Background(), newClient(t, srv.URL), ep, testIDs(forged))
	if err != nil || len(fs) != 1 || fs[0].Variant != "alg-none" {
		t.Fatalf("esperado hallazgo alg-none, got %d (err=%v)", len(fs), err)
	}
}

func TestAuthNegativeRejectsForged(t *testing.T) {
	forged, _ := jwt.ForgeNone(map[string]any{"username": "userA"})
	srv := authServer(t, false, forged) // API segura: rechaza forjado
	defer srv.Close()
	ep := core.Endpoint{Method: "GET", Path: "/users/v1/me"}
	fs, _ := AuthCheck{}.Run(context.Background(), newClient(t, srv.URL), ep, testIDs(forged))
	if len(fs) != 0 {
		t.Fatal("oráculo no debe marcar si el forjado es rechazado")
	}
}

// --- AUTH login-rate ---

func TestAuthLoginRatePositive(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized) // sin bloqueo nunca
	}))
	defer srv.Close()
	ep := core.Endpoint{Method: "POST", Path: "/users/v1/login"}
	fs, err := AuthCheck{}.Run(context.Background(), newClient(t, srv.URL), ep, nil)
	if err != nil || len(fs) != 1 || fs[0].Variant != "login-rate" {
		t.Fatalf("esperado login-rate, got %d (err=%v)", len(fs), err)
	}
	if fs[0].Confidence != core.ConfidenceMedium {
		t.Fatal("muestra acotada ⇒ confianza media (severidad ≠ confianza)")
	}
}

func TestAuthLoginRatePositive200Failure(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"fail","message":"Username or password incorrect."}`)) // estilo VAmPI
	}))
	defer srv.Close()
	ep := core.Endpoint{Method: "POST", Path: "/users/v1/login"}
	fs, err := AuthCheck{}.Run(context.Background(), newClient(t, srv.URL), ep, nil)
	if err != nil || len(fs) != 1 || fs[0].Variant != "login-rate" {
		t.Fatalf("esperado login-rate con 200/fail, got %d (err=%v)", len(fs), err)
	}
}

func TestAuthLoginRateIgnoresSuccessfulLogin(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"auth_token":"token","status":"success"}`))
	}))
	defer srv.Close()
	ep := core.Endpoint{Method: "POST", Path: "/users/v1/login"}
	fs, err := AuthCheck{}.Run(context.Background(), newClient(t, srv.URL), ep, nil)
	if err != nil || len(fs) != 0 {
		t.Fatalf("un login exitoso no debe marcar falta de rate-limit, got %d (err=%v)", len(fs), err)
	}
}

func TestAuthLoginRateNegativeBlocked(t *testing.T) {
	var n int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&n, 1) > 3 {
			w.WriteHeader(http.StatusTooManyRequests) // hay rate limiting
			return
		}
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer srv.Close()
	ep := core.Endpoint{Method: "POST", Path: "/users/v1/login"}
	fs, _ := AuthCheck{}.Run(context.Background(), newClient(t, srv.URL), ep, nil)
	if len(fs) != 0 {
		t.Fatal("con 429 no debe marcarse ausencia de bloqueo")
	}
}

// --- MISCONFIG variantes + OBS-2 ---

func runMisconfig(t *testing.T, path string, h http.HandlerFunc) []core.Finding {
	t.Helper()
	srv := httptest.NewServer(h)
	defer srv.Close()
	fs, err := MisconfigCheck{}.Run(context.Background(), newClient(t, srv.URL), core.Endpoint{Method: "GET", Path: path}, nil)
	if err != nil {
		t.Fatal(err)
	}
	return fs
}

func byVariant(fs []core.Finding, v string) *core.Finding {
	for i := range fs {
		if fs[i].Variant == v {
			return &fs[i]
		}
	}
	return nil
}

func TestMisconfigDebugJSONMapping(t *testing.T) {
	fs := runMisconfig(t, "/users/v1/_debug", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`[{"user":"a","password":"x"}]`))
	})
	f := byVariant(fs, "debug-json")
	if f == nil {
		t.Fatal("debe detectar debug-json")
	}
	joined := strings.Join(f.MITRE, ",")
	if !strings.Contains(joined, "T1213") || !strings.Contains(joined, "T1595.003") {
		t.Fatal("OBS-2: debug JSON ⇒ T1595.003 + T1213")
	}
	if strings.Contains(joined, "T1552.001") {
		t.Fatal("OBS-2: secretos en JSON NO son T1552.001")
	}
	if f.Severity != core.SeverityCritical {
		t.Fatal("password expuesta ⇒ critical")
	}
}

func TestMisconfigEnvFileMapping(t *testing.T) {
	fs := runMisconfig(t, "/.env", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("DB_PASSWORD=labpass\nSECRET_KEY=labsecret\n"))
	})
	f := byVariant(fs, "env-file")
	if f == nil {
		t.Fatal("debe detectar env-file")
	}
	if !strings.Contains(strings.Join(f.MITRE, ","), "T1552.001") {
		t.Fatal("OBS-2: archivo descargable SÍ es T1552.001")
	}
}

func TestMisconfigSwaggerNoSecrets(t *testing.T) {
	// Regresión B-08: swagger sin palabras "password/secret" también debe marcarse.
	fs := runMisconfig(t, "/swagger.json", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"swagger":"2.0","paths":{}}`))
	})
	if byVariant(fs, "swagger") == nil {
		t.Fatal("swagger expuesto debe ser hallazgo aunque no filtre secretos")
	}
}

func TestMisconfigHeadersAndCORS(t *testing.T) {
	fs := runMisconfig(t, "/api/status", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Write([]byte(`{"ok":true}`))
	})
	if byVariant(fs, "headers") == nil || byVariant(fs, "cors") == nil {
		t.Fatal("cabeceras ausentes y CORS * deben ser hallazgos propios")
	}
}

func TestMisconfigNegativeNotFound(t *testing.T) {
	fs := runMisconfig(t, "/users/v1/_debug", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	})
	if len(fs) != 0 {
		t.Fatal("404 ⇒ sin hallazgos")
	}
}

// --- Evidencia: truncamiento, redacción y hash verificable ---

func TestTruncationRegistered(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(strings.Repeat("a", 100)))
	}))
	defer srv.Close()
	cfg := transport.DefaultConfig(1)
	cfg.MaxResponseBytes = 16
	out, err := doRequest(context.Background(), newClientCfg(t, srv.URL, cfg), "GET", "/x", core.RoleAnon, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if !out.Truncated || !out.Evidence.Truncated {
		t.Fatal("el truncamiento debe quedar registrado en la evidencia (R2)")
	}
}

func TestEvidenceRedactionAndHash(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"password":123456,"secret":"topsecret"}`))
	}))
	defer srv.Close()
	out, err := doRequest(context.Background(), newClient(t, srv.URL), "GET", "/x", core.RoleUserA, "tok", nil)
	if err != nil {
		t.Fatal(err)
	}
	raw := out.Evidence.ResponseRaw
	if strings.Contains(raw, "123456") || strings.Contains(raw, "topsecret") {
		t.Fatal("B-05: secretos numéricos/string no deben filtrarse a la evidencia")
	}
	if strings.Contains(out.Evidence.RequestRaw, "tok") {
		t.Fatal("Authorization debe ir redactado")
	}
	// R10: el hash debe recomputarse desde el cuerpo almacenado (tras "\n\n").
	idx := strings.Index(raw, "\n\n")
	if idx < 0 {
		t.Fatal("la evidencia debe separar cabeceras y cuerpo con línea en blanco")
	}
	body := raw[idx+2:]
	sum := sha256.Sum256([]byte(body))
	if hex.EncodeToString(sum[:]) != out.Evidence.BodyHash {
		t.Fatal("BodyHash debe ser verificable sobre los bytes almacenados")
	}
}
