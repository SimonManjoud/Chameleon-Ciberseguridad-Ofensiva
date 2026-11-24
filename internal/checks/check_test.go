package checks

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/chamaleon/audit-tool/internal/core"
	"github.com/chamaleon/audit-tool/internal/jwt"
	"github.com/chamaleon/audit-tool/internal/safeguards"
	"github.com/chamaleon/audit-tool/internal/transport"
)

func newTestClient(t *testing.T, base string) core.TargetClient {
	t.Helper()
	scope := safeguards.DefaultLabScope()
	cfg := transport.DefaultConfig(1)
	c, err := transport.NewClient(context.Background(), base, scope, cfg)
	if err != nil {
		t.Fatalf("transport.NewClient: %v", err)
	}
	return c
}

func newFakeVampi(t *testing.T, forgedToken string) *httptest.Server {
	t.Helper()

	mux := http.NewServeMux()

	mux.HandleFunc("/books/v1/", func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		token := strings.TrimPrefix(auth, "Bearer ")
		if token == "" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		title := strings.TrimPrefix(r.URL.Path, "/books/v1/")
		owner := "userA"
		if strings.Contains(title, "bookB") {
			owner = "userB"
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"owner":"` + owner + `","secret":"SECRET_` + title + `"}`))
	})

	mux.HandleFunc("/users/v1/me", func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		token := strings.TrimPrefix(auth, "Bearer ")

		if token == "tokenA" || token == forgedToken {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"username":"userA"}`))
			return
		}

		w.WriteHeader(http.StatusUnauthorized)
	})

	mux.HandleFunc("/users/v1/_debug", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`[{"username":"userA","password":"passA"}]`))
	})

	return httptest.NewServer(mux)
}

func TestBOLAFinding(t *testing.T) {
	forged, _ := jwt.ForgeNone(map[string]any{"username": "userA"})
	srv := newFakeVampi(t, forged)
	defer srv.Close()

	client := newTestClient(t, srv.URL)
	ids := &core.IdentityStore{
		UserA:  &core.Identity{Role: core.RoleUserA, Username: "userA", Token: "tokenA"},
		UserB:  &core.Identity{Role: core.RoleUserB, Username: "userB", Token: "tokenB"},
		Anon:   &core.Identity{Role: core.RoleAnon},
		Forged: &core.Identity{Role: core.RoleForged, Username: "userA", Token: forged},
		Resources: []core.Resource{
			{Owner: core.RoleUserA, Value: "bookA", SensitiveMarker: "secret"},
			{Owner: core.RoleUserB, Value: "bookB", SensitiveMarker: "secret"},
		},
	}

	ep := core.Endpoint{
		Method: "GET",
		Path:   "/books/v1/{book_title}",
		Params: []string{"book_title"},
	}

	fs, err := BolaCheck{}.Run(context.Background(), client, ep, ids)
	if err != nil {
		t.Fatalf("BolaCheck.Run: %v", err)
	}
	if len(fs) != 1 {
		t.Fatalf("esperado 1 hallazgo BOLA, obtenidos %d", len(fs))
	}
	if fs[0].OWASP != "API1:2023" {
		t.Fatalf("OWASP inesperado: %s", fs[0].OWASP)
	}
}

func TestAuthFinding(t *testing.T) {
	forged, _ := jwt.ForgeNone(map[string]any{"username": "userA"})
	srv := newFakeVampi(t, forged)
	defer srv.Close()

	client := newTestClient(t, srv.URL)
	ids := &core.IdentityStore{
		UserA:  &core.Identity{Role: core.RoleUserA, Username: "userA", Token: "tokenA"},
		Anon:   &core.Identity{Role: core.RoleAnon},
		Forged: &core.Identity{Role: core.RoleForged, Username: "userA", Token: forged},
	}

	ep := core.Endpoint{
		Method: "GET",
		Path:   "/users/v1/me",
	}

	fs, err := AuthCheck{}.Run(context.Background(), client, ep, ids)
	if err != nil {
		t.Fatalf("AuthCheck.Run: %v", err)
	}
	if len(fs) != 1 {
		t.Fatalf("esperado 1 hallazgo Auth, obtenidos %d", len(fs))
	}
	if fs[0].OWASP != "API2:2023" {
		t.Fatalf("OWASP inesperado: %s", fs[0].OWASP)
	}
}

func TestMisconfigFinding(t *testing.T) {
	forged, _ := jwt.ForgeNone(map[string]any{"username": "userA"})
	srv := newFakeVampi(t, forged)
	defer srv.Close()

	client := newTestClient(t, srv.URL)

	ep := core.Endpoint{
		Method: "GET",
		Path:   "/users/v1/_debug",
	}

	fs, err := MisconfigCheck{}.Run(context.Background(), client, ep, nil)
	if err != nil {
		t.Fatalf("MisconfigCheck.Run: %v", err)
	}
	if len(fs) != 1 {
		t.Fatalf("esperado 1 hallazgo Misconfig, obtenidos %d", len(fs))
	}
	if fs[0].OWASP != "API8:2023" {
		t.Fatalf("OWASP inesperado: %s", fs[0].OWASP)
	}
}
