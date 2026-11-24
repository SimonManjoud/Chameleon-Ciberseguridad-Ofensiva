package jwt

import "testing"

func TestForgeNoneRoundtrip(t *testing.T) {
	tok, err := ForgeNone(map[string]any{"username": "user_a"})
	if err != nil {
		t.Fatal(err)
	}
	p, err := PayloadOf(tok)
	if err != nil {
		t.Fatal(err)
	}
	if p["username"] != "user_a" {
		t.Fatalf("payload inesperado: %v", p)
	}
}
