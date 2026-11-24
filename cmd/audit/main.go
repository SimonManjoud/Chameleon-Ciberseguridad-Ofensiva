package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/chamaleon/audit-tool/internal/engine"
	"github.com/chamaleon/audit-tool/internal/safeguards"
)

type cliConfig struct {
	target         string
	spec           string
	userA          string
	userB          string
	module         string
	output         string
	format         string
	nonInteractive bool
	seed           int64
	rate           float64
	maxRequests    int64
	maxDuration    time.Duration
}

func parseFlags(args []string) (*cliConfig, error) {
	fs := flag.NewFlagSet("chamaleon", flag.ContinueOnError)
	cfg := &cliConfig{}

	fs.StringVar(&cfg.target, "target", "", "URL objetivo autorizada")
	fs.StringVar(&cfg.spec, "spec", "", "Ruta a especificación OpenAPI opcional")
	fs.StringVar(&cfg.userA, "userA", "", "Usuario A")
	fs.StringVar(&cfg.userB, "userB", "", "Usuario B")
	fs.StringVar(&cfg.module, "module", "all", "bola|auth|misconfig|all")
	fs.StringVar(&cfg.output, "output", "reports", "Directorio de salida")
	fs.StringVar(&cfg.format, "format", "json", "json|html|json,html")
	fs.BoolVar(&cfg.nonInteractive, "non-interactive", false, "Sin prompts interactivos")
	fs.Int64Var(&cfg.seed, "seed", 1, "Semilla para reproducibilidad")
	fs.Float64Var(&cfg.rate, "rate", 20, "Peticiones por segundo")
	fs.Int64Var(&cfg.maxRequests, "max-requests", 1000, "Máximo de peticiones")
	fs.DurationVar(&cfg.maxDuration, "max-duration", 2*time.Minute, "Duración máxima")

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
	switch cfg.format {
	case "json", "html", "json,html":
	default:
		return nil, fmt.Errorf("--format inválido: %s", cfg.format)
	}

	return cfg, nil
}

func main() {
	cfg, err := parseFlags(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "error de configuración:", err)
		os.Exit(2)
	}

	acceptance, ok := safeguards.ConfirmBanner(os.Stderr, os.Stdin, cfg.target, cfg.nonInteractive)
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
		fmt.Fprintln(os.Stderr, "interrupción recibida, finalizando de forma ordenada...")
		cancel()
		<-sig
		fmt.Fprintln(os.Stderr, "segunda interrupción, salida forzada")
		os.Exit(130)
	}()

	opts := engine.Options{
		Target:      cfg.target,
		Spec:        cfg.spec,
		Module:      cfg.module,
		Output:      cfg.output,
		Format:      cfg.format,
		UserA:       cfg.userA,
		UserB:       cfg.userB,
		Seed:        cfg.seed,
		RateRPS:     cfg.rate,
		MaxRequests: cfg.maxRequests,
		MaxDuration: cfg.maxDuration,
		Acceptance:  acceptance,
	}

	code, err := engine.Run(ctx, opts)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
	}
	os.Exit(code)
}
