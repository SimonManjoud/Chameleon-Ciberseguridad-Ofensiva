package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/chamaleon/audit-tool/internal/engine"
	"github.com/chamaleon/audit-tool/internal/safeguards"
	"github.com/chamaleon/audit-tool/internal/wizard" // NUEVO
)

type cliConfig struct {
	target, spec, userA, userB, module, output, format string
	nonInteractive, iHaveAuthorization, intrusive      bool
	allowCIDR, failOn, baseline                        string
	dryRun, resume                                     bool
	wizard                                             bool // NUEVO
	seed                                               int64
	rate                                               float64
	maxRequests                                        int64
	maxDuration                                        time.Duration
	workers                                            int
	allowHost                                          string
}

func parseFlags(args []string) (*cliConfig, error) {
	fs := flag.NewFlagSet("chamaleon", flag.ContinueOnError)
	cfg := &cliConfig{}
	fs.StringVar(&cfg.target, "target", "", "URL objetivo autorizada")
	fs.StringVar(&cfg.spec, "spec", "", "OpenAPI: ruta local o URL (opcional)")
	fs.StringVar(&cfg.userA, "userA", "", "Usuario A (solo nombre; secreto por env)")
	fs.StringVar(&cfg.userB, "userB", "", "Usuario B (solo nombre; secreto por env)")
	fs.StringVar(&cfg.module, "module", "all", "bola|auth|misconfig|all")
	fs.StringVar(&cfg.output, "output", "reports", "Directorio de salida")
	fs.StringVar(&cfg.format, "format", "json", "json|html|sarif|junit|all (coma)")
	fs.BoolVar(&cfg.nonInteractive, "non-interactive", false, "Sin prompts (fail-closed)")
	fs.BoolVar(&cfg.iHaveAuthorization, "i-have-authorization", false, "Declaración explícita de autorización")
	fs.BoolVar(&cfg.intrusive, "intrusive", false, "Habilita checks intrusivos (BOLA, forja JWT, sonda login)")
	fs.StringVar(&cfg.allowCIDR, "allow-cidr", "", "Rangos autorizados explícitos (coma), p.ej. subred lab")
	fs.StringVar(&cfg.failOn, "fail-on", "low", "Umbral de severidad para exit 1: low|medium|high|critical|none")
	fs.StringVar(&cfg.baseline, "baseline", "", "findings.json previo para distinguir nuevos/conocidos")
	fs.BoolVar(&cfg.dryRun, "dry-run", false, "Muestra el plan sin tocar la red")
	fs.BoolVar(&cfg.resume, "resume", false, "Retoma desde checkpoint sin repetir")
	fs.Int64Var(&cfg.seed, "seed", 1, "Semilla reproducible")
	fs.Float64Var(&cfg.rate, "rate", 20, "Peticiones por segundo")
	fs.Int64Var(&cfg.maxRequests, "max-requests", 1000, "Máximo de peticiones")
	fs.DurationVar(&cfg.maxDuration, "max-duration", 2*time.Minute, "Duración máxima")
	fs.IntVar(&cfg.workers, "workers", 4, "Workers concurrentes (global=por-host)")
	fs.StringVar(&cfg.allowHost, "allow-host", "", "Dominios de prueba declarados (coma)")
	fs.BoolVar(&cfg.wizard, "wizard", false, "Asistente interactivo paso a paso (requiere TTY)") // NUEVO
	if err := fs.Parse(args); err != nil {
		return nil, err
	}
	// NUEVO: el asistente configura todo; combinaciones ambiguas se rechazan.
	if cfg.wizard {
		if cfg.nonInteractive {
			return nil, fmt.Errorf("--wizard no se combina con --non-interactive")
		}
		if cfg.target != "" {
			return nil, fmt.Errorf("--wizard pregunta el objetivo; no use --target")
		}
	} else if cfg.target == "" {
		return nil, fmt.Errorf("--target es obligatorio")
	}
	switch cfg.module {
	case "bola", "auth", "misconfig", "all":
	default:
		return nil, fmt.Errorf("--module inválido: %s", cfg.module)
	}
	switch cfg.failOn {
	case "low", "medium", "high", "critical", "none":
	default:
		return nil, fmt.Errorf("--fail-on inválido: %s", cfg.failOn)
	}
	return cfg, nil
}

func isTTY(f *os.File) bool {
	st, err := f.Stat()
	return err == nil && st.Mode()&os.ModeCharDevice != 0
}

func splitList(csv string) []string {
	var out []string
	for _, v := range strings.Split(csv, ",") {
		if v = strings.TrimSpace(v); v != "" {
			out = append(out, v)
		}
	}
	return out
}

// pause evita que la ventana se cierre al instante tras un doble clic.
func pause() {
	if isTTY(os.Stdin) {
		fmt.Fprint(os.Stderr, "\nPresione Enter para cerrar la ventana...")
		_, _ = bufio.NewReader(os.Stdin).ReadString('\n')
	}
}

func main() {
	// NUEVO: sin argumentos + TTY (doble clic del .exe) => asistente automático.
	autoWizard := len(os.Args) == 1 && isTTY(os.Stdin)
	var cfg *cliConfig
	if !autoWizard {
		var err error
		cfg, err = parseFlags(os.Args[1:])
		if err != nil {
			fmt.Fprintln(os.Stderr, "error de configuración:", err)
			os.Exit(2)
		}
	}
	wizardMode := autoWizard || (cfg != nil && cfg.wizard)

	var opts engine.Options
	if wizardMode {
		// NUEVO: fail-closed (R9): el asistente exige terminal interactiva.
		if !isTTY(os.Stdin) {
			fmt.Fprintln(os.Stderr, "error: --wizard requiere una terminal interactiva; en CI use los flags")
			os.Exit(2)
		}
		var ok bool
		opts, ok = wizard.Run(os.Stdin, os.Stderr)
		if !ok {
			fmt.Fprintln(os.Stderr, "asistente cancelado; no se ejecutó ninguna prueba")
			pause()
			os.Exit(2)
		}
	} else {
		// Camino original por flags: idéntico al actual.
		nonInteractive := cfg.nonInteractive || !isTTY(os.Stdin)
		authorized := cfg.iHaveAuthorization || os.Getenv("CHAMALEON_AUTHORIZED") == "1"
		if isTTY(os.Stderr) { // solo en terminal: los logs de CI quedan limpios
			wizard.PrintLogo(os.Stderr)
		}
		acceptance, ok := safeguards.ConfirmBanner(os.Stderr, os.Stdin, cfg.target, nonInteractive, authorized)
		if !ok {
			fmt.Fprintln(os.Stderr, "autorización rechazada; ejecución abortada")
			os.Exit(2)
		}
		opts = engine.Options{
			Target: cfg.target, Spec: cfg.spec, Module: cfg.module, Output: cfg.output,
			Format: cfg.format, UserA: cfg.userA, UserB: cfg.userB, Seed: cfg.seed,
			RateRPS: cfg.rate, MaxRequests: cfg.maxRequests, MaxDuration: cfg.maxDuration,
			Acceptance: acceptance, Intrusive: cfg.intrusive, FailOn: cfg.failOn,
			DryRun: cfg.dryRun, Resume: cfg.resume, Baseline: cfg.baseline,
			AllowCIDRs: splitList(cfg.allowCIDR), Workers: cfg.workers, AllowHosts: splitList(cfg.allowHost),
		}
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	sig := make(chan os.Signal, 2)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sig
		fmt.Fprintln(os.Stderr, "interrupción: drenando, flush y checkpoint...")
		cancel()
		<-sig
		fmt.Fprintln(os.Stderr, "segunda interrupción: salida forzada")
		os.Exit(130)
	}()

	code, err := engine.Run(ctx, opts)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
	}
	if wizardMode { // NUEVO: cierre amigable para doble clic.
		fmt.Fprintf(os.Stderr, "\nReportes en: %s\n", opts.Output)
		pause()
	}
	os.Exit(code)
}
