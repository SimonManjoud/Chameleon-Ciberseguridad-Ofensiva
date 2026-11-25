package discovery

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/chamaleon/audit-tool/internal/core"
	"github.com/chamaleon/audit-tool/internal/safeguards"
	"github.com/chamaleon/audit-tool/internal/transport"
)

func TestParseOpenAPIParams(t *testing.T) {
	spec := `{"paths":{"/books/v1/{book_title}":{"get":{"parameters":[{"in":"path","name":"book_title"}]}}}}`
	eps, err := ParseOpenAPI([]byte(spec))
	if err != nil || len(eps) != 1 {
		t.Fatalf("parse: %v (%d endpoints)", err, len(eps))
	}
	if eps[0].Params[0] != "book_title" {
		t.Fatal("parámetro de path no extraído")
	}
}

func TestSpecViaURL(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"paths":{"/users/v1/me":{"get":{}}}}`))
	}))
	defer srv.Close()
	c, err := transport.NewClient(context.Background(), srv.URL, safeguards.DefaultLabScope(), transport.DefaultConfig(1))
	if err != nil {
		t.Fatal(err)
	}
	eps, err := Load(context.Background(), srv.URL+"/openapi.json", c)
	if err != nil || len(eps) != 1 {
		t.Fatalf("spec por URL debe funcionar (B-09): %v", err)
	}
}

func TestDepthGuard(t *testing.T) {
	deep := strings.Repeat("[", maxJSONDepth+5) + strings.Repeat("]", maxJSONDepth+5)
	if _, err := ParseOpenAPI([]byte(deep)); err == nil {
		t.Fatal("profundidad excesiva debe rechazarse")
	}
}

func TestHarvestBooks(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"books":[{"book_title":"bookA","owner":"user_a"},{"book_title":"bookB","owner":"user_b"}]}`))
	}))
	defer srv.Close()
	c, _ := transport.NewClient(context.Background(), srv.URL, safeguards.DefaultLabScope(), transport.DefaultConfig(1))
	ids := &core.IdentityStore{UserA: &core.Identity{Role: core.RoleUserA, Username: "user_a", Token: "t"}}
	if err := HarvestBooks(context.Background(), c, ids); err != nil {
		t.Fatal(err)
	}
	if len(ids.Resources) != 2 || len(ids.ResourceByOwner(core.RoleUserB)) != 1 {
		t.Fatal("cosecha de IDs debe asignar dueños correctamente")
	}
}

func FuzzParseOpenAPI(f *testing.F) {
	f.Add([]byte(`{"paths":{}}`))
	f.Fuzz(func(t *testing.T, b []byte) {
		_, _ = ParseOpenAPI(b) // no debe paniquear
	})
}
