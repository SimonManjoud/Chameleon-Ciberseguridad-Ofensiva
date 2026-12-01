package discovery

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/chamaleon/audit-tool/internal/core"
	"github.com/chamaleon/audit-tool/internal/safeguards"
	"github.com/chamaleon/audit-tool/internal/transport"
)

func TestHarvestVAmPIFormat(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"Books":[{"book_title":"bookTitle7","user":"name2"},{"book_title":"bookTitle3","user":"name1"}]}`))
	}))
	defer srv.Close()
	c, _ := transport.NewClient(context.Background(), srv.URL, safeguards.DefaultLabScope(), transport.DefaultConfig(1))
	ids := &core.IdentityStore{UserA: &core.Identity{Role: core.RoleUserA, Username: "name1", Token: "t"}}
	if err := HarvestBooks(context.Background(), c, ids); err != nil {
		t.Fatal(err)
	}
	if len(ids.Resources) != 2 || len(ids.ResourceByOwner(core.RoleUserB)) != 1 {
		t.Fatalf("cosecha VAmPI incorrecta: %+v", ids.Resources)
	}
}

func TestHarvestVAmPIRecordsRealOwner(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"Books":[{"book_title":"bookTitle7","user":"name2"},{"book_title":"bookTitle3","user":"name1"},{"book_title":"bookTitle9","user":"admin"}]}`))
	}))
	defer srv.Close()
	c, _ := transport.NewClient(context.Background(), srv.URL, safeguards.DefaultLabScope(), transport.DefaultConfig(1))
	ids := &core.IdentityStore{
		UserA: &core.Identity{Role: core.RoleUserA, Username: "name1", Token: "t"},
		UserB: &core.Identity{Role: core.RoleUserB, Username: "name2", Token: "t2"},
	}
	if err := HarvestBooks(context.Background(), c, ids); err != nil {
		t.Fatal(err)
	}
	owners := map[string]string{}
	for _, r := range ids.Resources {
		owners[r.Value] = r.OwnerUsername
	}
	for book, want := range map[string]string{"bookTitle3": "name1", "bookTitle7": "name2", "bookTitle9": "admin"} {
		if owners[book] != want {
			t.Fatalf("dueño de %s = %q, esperado %q", book, owners[book], want)
		}
	}
}

func TestCreatedbExcluded(t *testing.T) {
	eps, err := ParseOpenAPI([]byte(`{"paths":{"/createdb":{"get":{}},"/me":{"get":{}}}}`))
	if err != nil {
		t.Fatal(err)
	}
	for _, ep := range eps {
		if ep.Path == "/createdb" {
			t.Fatal("/createdb es destructivo y NO debe sondearse")
		}
	}
	if len(eps) != 1 {
		t.Fatalf("esperado solo /me, got %d", len(eps))
	}
}
