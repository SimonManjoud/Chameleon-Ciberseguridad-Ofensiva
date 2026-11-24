package safeguards

import (
	"context"
	"testing"
)

func TestScopeBlocksOutOfScopeHost(t *testing.T) {
	s := DefaultLabScope()
	if _, err := s.ResolveAndValidate(context.Background(), "http://169.254.169.254/"); err == nil {
		t.Fatal("la IP de metadata debe estar bloqueada")
	}
	if _, err := s.ResolveAndValidate(context.Background(), "http://example.com/"); err == nil {
		t.Fatal("un host fuera del allowlist debe fallar")
	}
	if _, err := s.ResolveAndValidate(context.Background(), "http://127.0.0.1:5000/"); err != nil {
		t.Fatalf("127.0.0.1 debe estar permitido en laboratorio: %v", err)
	}
}
