package main

import "testing"

func TestParseFlagsRequiresTarget(t *testing.T) {
	if _, err := parseFlags([]string{}); err == nil {
		t.Fatal("debe exigir --target")
	}
}

func TestParseFlagsRejectsBadModule(t *testing.T) {
	if _, err := parseFlags([]string{"--target", "http://127.0.0.1:5000", "--module", "sqli"}); err == nil {
		t.Fatal("module inválido debe fallar")
	}
}

// R8/SEG-05: no existe flag de secreto; --password debe rechazarse.
func TestParseFlagsRejectsSecretFlag(t *testing.T) {
	if _, err := parseFlags([]string{"--target", "http://127.0.0.1:5000", "--password", "x"}); err == nil {
		t.Fatal("los secretos no pueden ir por flags")
	}
}

func TestParseFlagsRejectsBadFailOn(t *testing.T) {
	if _, err := parseFlags([]string{"--target", "http://127.0.0.1:5000", "--fail-on", "bogus"}); err == nil {
		t.Fatal("fail-on inválido debe fallar")
	}
}

// WIZ-06: --wizard no exige --target.
func TestParseFlagsWizardNeedsNoTarget(t *testing.T) {
	if _, err := parseFlags([]string{"--wizard"}); err != nil {
		t.Fatal("--wizard no debe exigir --target")
	}
}

// WIZ-07: --wizard + --non-interactive es contradictorio ⇒ fail-closed (R9).
func TestParseFlagsWizardRejectsNonInteractive(t *testing.T) {
	if _, err := parseFlags([]string{"--wizard", "--non-interactive"}); err == nil {
		t.Fatal("wizard + non-interactive debe fallar")
	}
}

func TestParseFlagsSupportsDashboardAndHTML(t *testing.T) {
	cfg, err := parseFlags([]string{"--target", "http://127.0.0.1:5000", "--serve", "--serve-port", "8081", "--format", "html"})
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.serve || cfg.servePort != 8081 || cfg.format != "html" {
		t.Fatalf("configuración inesperada: %+v", cfg)
	}
}

func TestParseFlagsRejectsDashboardWithDryRun(t *testing.T) {
	if _, err := parseFlags([]string{"--target", "http://127.0.0.1:5000", "--serve", "--dry-run"}); err == nil {
		t.Fatal("--dry-run no debe abrir el servidor")
	}
}
