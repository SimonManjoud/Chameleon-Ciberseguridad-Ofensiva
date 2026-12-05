package wizard

import (
	"bufio"
	"bytes"
	"context"
	"os"
	"strings"
	"testing"
)

func scripted(t *testing.T, lines ...string) (*wizard, *bytes.Buffer) {
	t.Helper()
	for _, k := range []string{"CHAMALEON_TOKEN_A", "CHAMALEON_TOKEN_B", "CHAMALEON_PASSWORD_A", "CHAMALEON_PASSWORD_B"} {
		t.Setenv(k, "") // aísla y restaura el entorno al terminar
	}
	in := strings.NewReader(strings.Join(lines, "\n") + "\n")
	var out bytes.Buffer
	return &wizard{in: bufio.NewReader(in), raw: in, out: &out,
		probe: func(context.Context, string) error { return nil }}, &out
}

// WIZ-01: camino feliz con defaults; secretos solo al entorno, nunca a la salida.
func TestWizardHappyPath(t *testing.T) {
	w, out := scripted(t, "", "s", "", "", "", "", "", "pass1", "pass2", "", "", "")
	opts, ok := w.run()
	if !ok {
		t.Fatal("el asistente debe confirmar")
	}
	if opts.Target != "http://127.0.0.1:5000" || opts.Module != "all" || !opts.Intrusive {
		t.Fatalf("opts inesperadas: %+v", opts)
	}
	if opts.UserA != "name1" || opts.UserB != "name2" || opts.Acceptance.IsZero() {
		t.Fatalf("usuarios/aceptación incorrectos: %+v", opts)
	}
	if os.Getenv("CHAMALEON_PASSWORD_A") != "pass1" || os.Getenv("CHAMALEON_PASSWORD_B") != "pass2" {
		t.Fatal("secretos deben quedar SOLO en el entorno del proceso (R8)")
	}
	if strings.Contains(out.String(), "pass1") || strings.Contains(out.String(), "pass2") {
		t.Fatal("R8: el secreto no debe aparecer en la salida del asistente")
	}
}

func TestWizardPublishesPublicContextBeforeConfirmation(t *testing.T) {
	w, _ := scripted(t, "", "s", "", "misconfig", "", "", "", "", "", "html", "n")
	var stages []Progress
	w.progress = func(p Progress) { stages = append(stages, p) }
	if _, ok := w.run(); ok {
		t.Fatal("rechazar la confirmación final debe cancelar la auditoría")
	}
	if len(stages) != 3 || stages[0].Target != "http://127.0.0.1:5000" || stages[0].Module != "" ||
		stages[1].Module != "misconfig" || stages[1].AwaitingConfirmation || !stages[2].AwaitingConfirmation {
		t.Fatalf("estado del asistente: %+v", stages)
	}
}

// WIZ-02: banner rechazado ⇒ abortado.
func TestWizardBannerRejected(t *testing.T) {
	w, _ := scripted(t, "", "n")
	if _, ok := w.run(); ok {
		t.Fatal("rechazar el banner debe abortar")
	}
}

func TestWizardRetriesOpenAPIInput(t *testing.T) {
	w, out := scripted(t, "", "s", "127.0.0.1:5000/some-route", "", "misconfig", "", "", "", "", "", "html", "s")
	opts, ok := w.run()
	if !ok || opts.Spec != "" || opts.Module != "misconfig" || opts.Format != "html" {
		t.Fatalf("el perfil de laboratorio debe quedar seleccionado tras reintentar: %+v", opts)
	}
	if !strings.Contains(out.String(), "Pulsa Enter para usar el perfil de laboratorio") {
		t.Fatal("el asistente debe explicar cómo corregir la entrada")
	}
}

// WIZ-03: objetivo fuera de scope ⇒ error; sin reintento ⇒ abortado (§2).
func TestWizardOutOfScope(t *testing.T) {
	w, _ := scripted(t, "http://example.com", "n")
	if _, ok := w.run(); ok {
		t.Fatal("fuera de scope debe abortar")
	}
}

// WIZ-04: EOF en stdin ⇒ fail-closed en el banner (R9).
func TestWizardEOFFailClosed(t *testing.T) {
	in := strings.NewReader("")
	var out bytes.Buffer
	w := &wizard{in: bufio.NewReader(in), raw: in, out: &out,
		probe: func(context.Context, string) error { return nil }}
	if _, ok := w.run(); ok {
		t.Fatal("EOF debe abortar (fail-closed)")
	}
}

// WIZ-05: normalización de IP desnuda al laboratorio.
func TestNormalizeTarget(t *testing.T) {
	cases := map[string]string{
		"127.0.0.1":         "http://127.0.0.1:5000",
		"localhost:5000":    "http://localhost:5000",
		"http://localhost":  "http://localhost:5000",
		"https://localhost": "https://localhost",
	}
	for in, want := range cases {
		got, err := normalizeTarget(in)
		if err != nil || got != want {
			t.Fatalf("%q => %q (err=%v), esperado %q", in, got, err, want)
		}
	}
	if _, err := normalizeTarget("ftp://127.0.0.1"); err == nil {
		t.Fatal("esquema no http(s) debe fallar")
	}
}
