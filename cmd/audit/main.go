package main

import (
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
)

type cliConfig struct {
	target, spec, userA, userB, module, output, format string
	nonInteractive, iHaveAuthorization, intrusive      bool
	allowCIDR, failOn, baseline                        string
	dryRun, resume                                     bool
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
	if err := fs.Parse(args); err != nil {
		return nil, err
	}
	if cfg.target == "" {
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

func main() {
	cfg, err := parseFlags(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "error de configuración:", err)
		os.Exit(2)
	}

	// Sin TTY en stdin => no interactivo (cero prompts en CI, R9).
	nonInteractive := cfg.nonInteractive || !isTTY(os.Stdin)
	authorized := cfg.iHaveAuthorization || os.Getenv("CHAMALEON_AUTHORIZED") == "1"

	acceptance, ok := safeguards.ConfirmBanner(os.Stderr, os.Stdin, cfg.target, nonInteractive, authorized)
	if !ok {
		fmt.Fprintln(os.Stderr, "autorización rechazada; ejecución abortada")
		os.Exit(2)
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

	var cidrs []string
	if cfg.allowCIDR != "" {
		for _, c := range strings.Split(cfg.allowCIDR, ",") {
			if c = strings.TrimSpace(c); c != "" {
				cidrs = append(cidrs, c)
			}
		}
	}

	var hosts []string
	if cfg.allowHost != "" {
		for _, h := range strings.Split(cfg.allowHost, ",") {
			if h = strings.TrimSpace(h); h != "" {
				hosts = append(hosts, h)
			}
		}
	}

	code, err := engine.Run(ctx, engine.Options{
		Target: cfg.target, Spec: cfg.spec, Module: cfg.module, Output: cfg.output,
		Format: cfg.format, UserA: cfg.userA, UserB: cfg.userB, Seed: cfg.seed,
		RateRPS: cfg.rate, MaxRequests: cfg.maxRequests, MaxDuration: cfg.maxDuration,
		Acceptance: acceptance, Intrusive: cfg.intrusive, FailOn: cfg.failOn,
		DryRun: cfg.dryRun, Resume: cfg.resume, Baseline: cfg.baseline,
		AllowCIDRs: cidrs, Workers: cfg.workers, AllowHosts: hosts,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
	}
	os.Exit(code)
}
