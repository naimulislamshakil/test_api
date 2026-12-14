package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	localconfig "example.invalid/api-testing-platform/backend/internal/local/config"
	localdb "example.invalid/api-testing-platform/backend/internal/local/database"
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
	defer app.Listener.Close()
	localDBConfig, err := localdb.LoadConfig(nil)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if localDBConfig.Enabled {
		if db, openErr := localdb.Open(context.Background(), localDBConfig, nil); openErr != nil {
			// The local runtime stays alive but locked; no plaintext substitute is used.
			app.Readiness.SetReady(false)
			fmt.Fprintln(os.Stderr, "local database locked")
		} else if db != nil {
			defer db.Close()
		}
	}
	if cfg.Bootstrap {
		if session.IsInteractive(os.Stdout) {
			_ = app.Listener.Close()
			fmt.Fprintln(os.Stderr, "bootstrap requires an isolated parent-process pipe")
			os.Exit(1)
		}
		if err := session.WriteBootstrapWithTimeout(os.Stdout, session.Bootstrap{ProtocolVersion: app.BootstrapVersion, Port: app.Port(), Token: app.Token}, 2*time.Second); err != nil {
			_ = app.Listener.Close()
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		_ = os.Stdout.Close()
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := app.Run(ctx, cfg.Shared.ShutdownTimeout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
