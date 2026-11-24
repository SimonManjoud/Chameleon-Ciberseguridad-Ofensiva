package main

import (
	"testing"
)

func TestParseFlagsRequiresTarget(t *testing.T) {
	// Ahora parseFlags solo recibe el slice de strings (los argumentos)
	if _, err := parseFlags([]string{}); err == nil {
		t.Fatal("debe exigir --target")
	}
}

func TestParseFlagsRejectsBadModule(t *testing.T) {
	// Pasamos directamente los argumentos simulando la línea de comandos
	args := []string{
		"--target", "http://127.0.0.1:5000",
		"--module", "sqli", // "sqli" es inválido, debe fallar
	}
	if _, err := parseFlags(args); err == nil {
		t.Fatal("module inválido debe fallar")
	}
}
