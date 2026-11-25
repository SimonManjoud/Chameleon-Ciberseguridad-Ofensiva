package transport

import (
	"testing"
	"time"
)

func TestBreakerOpensAndSingleProbe(t *testing.T) {
	b := NewBreaker(2, 20*time.Millisecond)
	b.Failure()
	b.Failure() // abre
	if b.Allow() {
		t.Fatal("abierto debe rechazar")
	}
	time.Sleep(25 * time.Millisecond)
	if !b.Allow() {
		t.Fatal("tras cooldown debe permitir una sonda")
	}
	if b.Allow() {
		t.Fatal("semi-abierto admite UNA sola sonda")
	}
	b.Success()
	if !b.Allow() {
		t.Fatal("tras éxito debe cerrar")
	}
}
