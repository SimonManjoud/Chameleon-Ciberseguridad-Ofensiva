package main

//go:generate go run github.com/tc-hib/go-winres@v0.3.3 make --arch amd64,arm64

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

	"github.com/chamaleon/audit-tool/internal/dashboard"
	"github.com/chamaleon/audit-tool/internal/engine"
	"github.com/chamaleon/audit-tool/internal/safeguards"
	"github.com/chamaleon/audit-tool/internal/wizard" // NUEVO
)

type cliConfig struct {
	target, spec, userA, userB, module, output, format string
	nonInteractive, iHaveAuthorization, intrusive      bool
	allowCIDR, failOn, baseline                        string
	dryRun, resume, serve                              bool
	wizard                                             bool // NUEVO
	seed                                               int64
	rate                                               float64
	maxRequests                                        int64
	maxDuration                                        time.Duration
	workers                                            int
	servePort                                          int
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
	fs.BoolVar(&cfg.serve, "serve", false, "Muestra el escaneo en http://localhost:8080 hasta Ctrl+C")
	fs.IntVar(&cfg.servePort, "serve-port", dashboard.DefaultPort, "Puerto local del dashboard con --serve")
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
	if cfg.serve && cfg.dryRun {
		return nil, fmt.Errorf("--serve y --dry-run son incompatibles")
	}
	if cfg.serve && (cfg.servePort < 1 || cfg.servePort > 65535) {
		return nil, fmt.Errorf("--serve-port debe estar entre 1 y 65535")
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
	os.Exit(run())
}

func run() int {
	// NUEVO: sin argumentos + TTY (doble clic del .exe) => asistente automático.
	autoWizard := len(os.Args) == 1 && isTTY(os.Stdin)
	var cfg *cliConfig
	if !autoWizard {
		var err error
		cfg, err = parseFlags(os.Args[1:])
		if err != nil {
			fmt.Fprintln(os.Stderr, "error de configuración:", err)
			return 2
		}
	}
	wizardMode := autoWizard || (cfg != nil && cfg.wizard)
	if wizardMode && !isTTY(os.Stdin) {
		fmt.Fprintln(os.Stderr, "error: --wizard requiere una terminal interactiva; en CI use los flags")
		return 2
	}

	var scan *dashboard.Scan
	var server *dashboard.Server
	if wizardMode && (autoWizard || cfg.serve) {
		scan = dashboard.NewWizardScan()
		var err error
		if autoWizard {
			server, err = startWizardDashboard(scan)
		} else {
			server, err = dashboard.Start(scan, cfg.servePort)
		}
		if err != nil {
			if !autoWizard {
				fmt.Fprintln(os.Stderr, "error:", err)
				return 2
			}
			fmt.Fprintln(os.Stderr, "[dashboard] no se pudo iniciar:", err)
			scan = nil
		} else {
			defer server.Close()
			fmt.Fprintln(os.Stderr, "[dashboard]", server.URL)
			if autoWizard && isTTY(os.Stderr) {
				if err := openWizardDashboard(server.URL); err != nil {
					fmt.Fprintln(os.Stderr, "[dashboard] puedes abrir la dirección en tu navegador")
				}
			}
		}
	}

	var opts engine.Options
	if wizardMode {
		var onProgress func(wizard.Progress)
		if scan != nil {
			onProgress = func(p wizard.Progress) {
				scan.Configure(p.Target, p.Module, p.AwaitingConfirmation)
			}
		}
		var ok bool
		opts, ok = wizard.Run(os.Stdin, os.Stderr, onProgress)
		if !ok {
			fmt.Fprintln(os.Stderr, "asistente cancelado; no se ejecutó ninguna prueba")
			if scan != nil {
				scan.CancelSetup()
			}
			pause()
			return 2
		}
		if scan != nil {
			scan.Begin()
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
			return 2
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
	defer signal.Stop(sig)
	go func() {
		<-sig
		fmt.Fprintln(os.Stderr, "interrupción: drenando, flush y checkpoint...")
		cancel()
		<-sig
		fmt.Fprintln(os.Stderr, "segunda interrupción: salida forzada")
		os.Exit(130)
	}()

	if !wizardMode && cfg.serve {
		scan = dashboard.NewScan(opts.Target, opts.Module)
		var err error
		server, err = dashboard.Start(scan, cfg.servePort)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			return 2
		}
		defer server.Close()
		fmt.Fprintln(os.Stderr, "[dashboard]", server.URL)
	}
	if scan != nil {
		opts.Observer = scan
	}
	code, err := engine.Run(ctx, opts)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
	}
	if wizardMode { // NUEVO: cierre amigable para doble clic.
		if err == nil {
			fmt.Fprintf(os.Stderr, "\nReportes en: %s\n", opts.Output)
		}
		if server == nil {
			pause()
		}
	}
	if server != nil {
		scan.Finish(err, ctx.Err() != nil)
		if ctx.Err() == nil {
			if err != nil {
				fmt.Fprintln(os.Stderr, "[dashboard] estado del error disponible hasta Ctrl+C")
			} else {
				fmt.Fprintln(os.Stderr, "[dashboard] resultados disponibles hasta Ctrl+C")
			}
			select {
			case <-ctx.Done():
			case err := <-server.Done():
				if err != nil {
					fmt.Fprintln(os.Stderr, "error del dashboard:", err)
					return 2
				}
			}
		}
	}
	return code
}

func startWizardDashboard(scan *dashboard.Scan) (*dashboard.Server, error) {
	for _, port := range []int{dashboard.DefaultPort, dashboard.DefaultPort + 1} {
		if server, err := dashboard.Start(scan, port); err == nil {
			return server, nil
		}
	}
	return dashboard.Start(scan, 0)
}
