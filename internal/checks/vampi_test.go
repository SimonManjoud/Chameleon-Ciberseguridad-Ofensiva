package checks

import (
	"context"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/chamaleon/audit-tool/internal/core"
)

func TestAuthWeakSecretPositive(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tok := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if tok == "" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if tok == "tokenA" {
			w.Write([]byte(`{"username":"userA"}`))
			return
		}
		parts := strings.Split(tok, ".")
		if len(parts) != 3 {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		hb, err := base64.RawURLEncoding.DecodeString(parts[0])
		if err != nil || !strings.Contains(string(hb), "HS256") {
			w.WriteHeader(http.StatusUnauthorized) // rechaza alg:none
			return
		}
		w.Write([]byte(`{"username":"userA"}`)) // acepta HS256 (clave débil)
	}))
	defer srv.Close()
	ep := core.Endpoint{Method: "GET", Path: "/me"}
	fs, err := AuthCheck{}.Run(context.Background(), newClient(t, srv.URL), ep, testIDs(""))
	if err != nil || len(fs) != 1 || fs[0].Variant != "weak-secret" {
		t.Fatalf("esperado weak-secret, got %d (err=%v)", len(fs), err)
	}
}

func TestAuthWeakSecretNegative(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tok := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if tok == "tokenA" {
			w.Write([]byte(`{"username":"userA"}`))
			return
		}
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer srv.Close()
	ep := core.Endpoint{Method: "GET", Path: "/me"}
	fs, _ := AuthCheck{}.Run(context.Background(), newClient(t, srv.URL), ep, testIDs(""))
	if len(fs) != 0 {
		t.Fatal("no debe marcar si rechaza alg:none y todas las re-firmas")
	}
}
