// Package wizard implementa el asistente interactivo (paso a paso).
// Es una capa de UI sobre engine.Options: no duplica escaneo, scope ni
// secretos. Preserva R8 (secretos solo en el entorno del proceso, sin eco),
// R9 (solo TTY; fail-closed ante EOF) y §2 (scope antes de red; banner con
// marca de tiempo). Los prompts van a stderr: stdout sigue siendo de datos.
package wizard

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/chamaleon/audit-tool/internal/engine"
	"github.com/chamaleon/audit-tool/internal/safeguards"
	"github.com/chamaleon/audit-tool/internal/transport"
)

const header = `Configura y ejecuta la auditoría sobre el laboratorio autorizado.
Los secretos se piden con entrada oculta y NO se guardan en disco.
Ctrl+C cancela en cualquier momento antes de ejecutar.
`

type wizard struct {
	in       *bufio.Reader // única fuente de lectura de stdin (evita doble buffer)
	raw      io.Reader     // para detectar si es *os.File (entrada oculta real)
	out      io.Writer
	probe    func(context.Context, string) error // inyectable en tests
	progress func(Progress)
}

// Progress describes the public status of the terminal prompts.
type Progress struct {
	Target               string
	Module               string
	AwaitingConfirmation bool
}

// Run devuelve las opciones de la auditoría tras la confirmación final.
func Run(in io.Reader, out io.Writer, progress func(Progress)) (engine.Options, bool) {
	w := &wizard{in: bufio.NewReader(in), raw: in, out: out, probe: defaultProbe, progress: progress}
	return w.run()
}

func (w *wizard) run() (engine.Options, bool) {
	opts := engine.Options{
		Module: "all", Output: "reportes", Format: "all",
		Seed: 1, RateRPS: 20, MaxRequests: 1000, MaxDuration: 2 * time.Minute,
		Workers: 4, FailOn: "low", Intrusive: true,
	}
	PrintLogo(w.out)
	fmt.Fprint(w.out, header)

	// Paso 1: objetivo (validación local de scope, SIN tráfico al objetivo).
	target, ok := w.askTarget()
	if !ok {
		return engine.Options{}, false
	}
	opts.Target = target
	if w.progress != nil {
		w.progress(Progress{Target: target})
	}

	// Paso 2: banner ético (mismo texto que el modo flags).
	ts, ok := w.askBanner(target)
	if !ok {
		return engine.Options{}, false
	}
	opts.Acceptance = ts

	// Paso 3: conectividad (recién ahora hay autorización registrada).
	if err := w.probe(context.Background(), target); err != nil {
		fmt.Fprintf(w.out, "\n[aviso] El objetivo no responde: %v\n", err)
		fmt.Fprintln(w.out, "  Sugerencias: docker compose up -d  y  curl "+target+"/createdb (solo la primera vez).")
		if !w.yesNo("¿Continuar de todos modos?", false) {
			return engine.Options{}, false
		}
	} else {
		fmt.Fprintln(w.out, "[ok] El objetivo responde.")
	}

	// Paso 4: spec OpenAPI opcional.
	opts.Spec, ok = w.askSpec()
	if !ok {
		return engine.Options{}, false
	}

	// Paso 5: módulos + modo intrusivo.
	opts.Module = w.askModule()
	if opts.Module == "misconfig" {
		opts.Intrusive = false
	} else {
		opts.Intrusive = w.yesNo("¿Habilitar pruebas intrusivas (BOLA / JWT / login)? PoC no destructivo, recomendado en laboratorio", true)
	}
	if !opts.Intrusive && (opts.Module == "bola" || opts.Module == "auth") {
		fmt.Fprintln(w.out, "[aviso] bola/auth son intrusivos; sin modo intrusivo se ejecuta solo misconfig.")
		opts.Module = "misconfig"
	}

	// Paso 6: identidades y secretos (R8: sin eco, solo entorno del proceso).
	opts.UserA = w.ask("Usuario A", "name1")
	opts.UserB = w.ask("Usuario B", "name2")
	w.askSecret("CHAMALEON_TOKEN_A", "CHAMALEON_PASSWORD_A", "Contraseña de "+opts.UserA)
	w.askSecret("CHAMALEON_TOKEN_B", "CHAMALEON_PASSWORD_B", "Contraseña de "+opts.UserB)

	if opts.Intrusive && opts.Module != "misconfig" {
		if !hasSecret("A") || (opts.Module != "auth" && !hasSecret("B")) {
			fmt.Fprintln(w.out, "[aviso] Faltan credenciales para BOLA/auth (use este asistente o variables de entorno).")
			if w.yesNo("¿Ejecutar solo misconfig (pasivo)?", true) {
				opts.Module, opts.Intrusive = "misconfig", false
			} else {
				return engine.Options{}, false
			}
		}
	}
	if w.progress != nil {
		w.progress(Progress{Target: target, Module: opts.Module})
	}

	// Paso 7: salida.
	opts.Output = w.ask("Directorio de reportes", opts.Output)
	opts.Format = w.askFormat()

	// Paso 8: resumen + confirmación final.
	w.summary(opts)
	if w.progress != nil {
		w.progress(Progress{Target: target, Module: opts.Module, AwaitingConfirmation: true})
	}
	if !w.yesNo("¿Ejecutar la auditoría ahora?", true) {
		return engine.Options{}, false
	}
	return opts, true
}

// --- pasos ---

func (w *wizard) askTarget() (string, bool) {
	scope := safeguards.DefaultLabScope()
	for {
		raw := w.ask("Objetivo (IP/URL del laboratorio; IPv6 use [::1])", "http://127.0.0.1:5000")
		target, err := normalizeTarget(raw)
		if err == nil {
			if _, err2 := scope.ResolveAndValidate(context.Background(), target); err2 != nil {
				err = err2
			}
		}
		if err != nil {
			fmt.Fprintf(w.out, "[error] %v\n", err)
			fmt.Fprintln(w.out, "  Permitidos por defecto: 127.0.0.1, localhost, ::1. Otros destinos: modo flags con --allow-cidr/--allow-host.")
			if !w.yesNo("¿Intentar con otro objetivo?", true) {
				return "", false
			}
			continue
		}
		fmt.Fprintf(w.out, "[ok] Objetivo dentro del scope: %s\n", target)
		return target, true
	}
}

func (w *wizard) askBanner(target string) (time.Time, bool) {
	fmt.Fprint(w.out, safeguards.Banner(target))
	line, err := w.in.ReadString('\n')
	if err != nil || !strings.EqualFold(strings.TrimSpace(line), "s") {
		fmt.Fprintln(w.out, "autorización rechazada; ejecución abortada")
		return time.Time{}, false
	}
	ts := time.Now()
	fmt.Fprintf(w.out, "Aceptación registrada: %s\n", ts.Format(time.RFC3339))
	return ts, true
}

func (w *wizard) askSpec() (string, bool) {
	for {
		fmt.Fprint(w.out, "Ruta o URL de OpenAPI (Enter para perfil de laboratorio): ")
		source, err := readPlain(w.in)
		if err != nil {
			return "", false
		}
		if source == "" {
			return "", true
		}
		if err := validateSpecSource(source); err != nil {
			fmt.Fprintf(w.out, "[error] %v. Pulsa Enter para usar el perfil de laboratorio.\n", err)
			continue
		}
		return source, true
	}
}

func validateSpecSource(source string) error {
	if strings.Contains(source, "://") {
		address, err := url.Parse(source)
		if err != nil || address.Hostname() == "" ||
			(!strings.HasPrefix(source, "http://") && !strings.HasPrefix(source, "https://")) {
			return fmt.Errorf("escribe la URL completa del documento OpenAPI con http:// o https://")
		}
		return nil
	}
	info, err := os.Stat(source)
	if err != nil || !info.Mode().IsRegular() {
		return fmt.Errorf("indica un archivo local accesible o la URL completa del documento OpenAPI con http:// o https://")
	}
	return nil
}

func (w *wizard) askModule() string {
	for {
		m := strings.ToLower(w.ask("Módulos (bola|auth|misconfig|all)", "all"))
		if m == "todos" {
			m = "all"
		}
		switch m {
		case "bola", "auth", "misconfig", "all":
			return m
		}
		fmt.Fprintln(w.out, "[error] módulo inválido:", m)
	}
}

func (w *wizard) askFormat() string {
	for {
		f := strings.ToLower(w.ask("Formatos (json|html|sarif|junit|all)", "all"))
		switch f {
		case "json", "html", "sarif", "junit", "all":
			return f
		}
		fmt.Fprintln(w.out, "[error] formato inválido:", f)
	}
}

// askSecret: si el secreto ya está en el entorno, se reutiliza sin preguntar.
// Si no, se pide SIN ECO y se inyecta al entorno del proceso (R8: nunca a
// flags, disco ni reportes; config.LoadIdentities lo recoge sin cambios).
func (w *wizard) askSecret(tokenEnv, passEnv, label string) {
	if os.Getenv(tokenEnv) != "" || os.Getenv(passEnv) != "" {
		fmt.Fprintf(w.out, "%s: [detectado en el entorno, se reutiliza]\n", label)
		return
	}
	fmt.Fprintf(w.out, "%s (entrada oculta; Enter para omitir): ", label)
	var s string
	if f, ok := w.raw.(*os.File); ok && isTTY(f) {
		s, _ = readSecret(f, w.in)
		fmt.Fprintln(w.out) // salto de línea tras la entrada oculta
	} else {
		s = w.line()
	}
	if s == "" {
		fmt.Fprintln(w.out, "  [omitida] No se capturó contraseña (Enter vacío).")
		return
	}
	_ = os.Setenv(passEnv, s)
	fmt.Fprintf(w.out, "  [ok] Contraseña capturada (%d caracteres; no se muestra ni se guarda).\n", len([]rune(s)))
}

func hasSecret(suffix string) bool {
	return os.Getenv("CHAMALEON_TOKEN_"+suffix) != "" || os.Getenv("CHAMALEON_PASSWORD_"+suffix) != ""
}

func (w *wizard) summary(o engine.Options) {
	spec := o.Spec
	if spec == "" {
		spec = "(perfil de laboratorio)"
	}
	fmt.Fprintln(w.out, "\n--- Resumen de la ejecución ---")
	fmt.Fprintf(w.out, "Objetivo: %s\nMódulos: %s (intrusivo=%v)\nUsuarios: %s / %s\n"+
		"Secretos: solo en memoria del proceso (R8)\nSpec: %s\nSalida: %s (%s)\n"+
		"Presupuesto: %d peticiones, %s, %.0f rps, %d workers\nUmbral (--fail-on): %s\n",
		o.Target, o.Module, o.Intrusive, o.UserA, o.UserB, spec, o.Output, o.Format,
		o.MaxRequests, o.MaxDuration, o.RateRPS, o.Workers, o.FailOn)
}

// --- helpers de entrada ---

func (w *wizard) ask(label, def string) string {
	if def != "" {
		fmt.Fprintf(w.out, "%s [%s]: ", label, def)
	} else {
		fmt.Fprintf(w.out, "%s: ", label)
	}
	if v := w.line(); v != "" {
		return v
	}
	return def
}

// yesNo: EOF = NO (fail-closed, R9). Enter = valor por defecto.
func (w *wizard) yesNo(label string, def bool) bool {
	hint := "s/N"
	if def {
		hint = "S/n"
	}
	fmt.Fprintf(w.out, "%s [%s]: ", label, hint)
	line, err := w.in.ReadString('\n')
	if err != nil {
		return false
	}
	switch strings.ToLower(strings.TrimSpace(line)) {
	case "":
		return def
	case "s", "si", "sí", "y", "yes":
		return true
	default:
		return false
	}
}

func (w *wizard) line() string {
	s, _ := w.in.ReadString('\n')
	return strings.TrimSpace(s)
}

func readPlain(r *bufio.Reader) (string, error) {
	s, err := r.ReadString('\n')
	return strings.TrimSpace(s), err
}

func isTTY(f *os.File) bool {
	st, err := f.Stat()
	return err == nil && st.Mode()&os.ModeCharDevice != 0
}

// normalizeTarget: acepta IP desnuda y completa esquema/puerto de laboratorio.
func normalizeTarget(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", fmt.Errorf("objetivo vacío")
	}
	if !strings.Contains(raw, "://") {
		raw = "http://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil {
		return "", fmt.Errorf("URL inválida: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", fmt.Errorf("esquema no permitido: %s", u.Scheme)
	}
	h := u.Hostname()
	if h == "" {
		return "", fmt.Errorf("falta el host")
	}
	if u.Port() == "" && u.Scheme == "http" && (h == "localhost" || net.ParseIP(h).IsLoopback()) {
		u.Host += ":5000" // puerto por defecto de VAmPI
	}
	u.Path, u.RawQuery, u.Fragment = "", "", ""
	return u.String(), nil
}

// defaultProbe: GET / vía el Proxy de transporte (scope y presupuesto arriba).
func defaultProbe(ctx context.Context, target string) error {
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	cfg := transport.DefaultConfig(1)
	cfg.MaxRequests, cfg.MaxRetries, cfg.RateRPS, cfg.Timeout = 1, 0, 10, 5*time.Second
	c, err := transport.NewClient(ctx, target, safeguards.DefaultLabScope(), cfg)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimSuffix(target, "/")+"/", nil)
	if err != nil {
		return err
	}
	resp, err := c.Do(ctx, req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	return nil
}
