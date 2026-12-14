package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	localconfig "example.invalid/api-testing-platform/backend/internal/local/config"
	localserver "example.invalid/api-testing-platform/backend/internal/local/server"
	"example.invalid/api-testing-platform/backend/internal/local/session"
	"example.invalid/api-testing-platform/backend/internal/shared/buildinfo"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "version" {
		fmt.Println(buildinfo.String())
		return
	}
	cfg, err := localconfig.Load(nil)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	app, err := localserver.New(cfg, os.Stderr)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if cfg.Bootstrap {
		if err := session.WriteBootstrap(os.Stdout, session.Bootstrap{ProtocolVersion: app.BootstrapVersion, Port: app.Port(), Token: app.Token}); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := app.Run(ctx, cfg.Shared.ShutdownTimeout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
