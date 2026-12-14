package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	postgresdb "example.invalid/api-testing-platform/backend/database/postgres"
	cloudconfig "example.invalid/api-testing-platform/backend/internal/cloud/config"
	clouddb "example.invalid/api-testing-platform/backend/internal/cloud/database"
	cloudserver "example.invalid/api-testing-platform/backend/internal/cloud/server"
	"example.invalid/api-testing-platform/backend/internal/shared/buildinfo"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "version" {
		fmt.Println(buildinfo.String())
		return
	}
	cfg, err := cloudconfig.Load(nil)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	dbCfg, err := clouddb.LoadConfig(nil)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	var pool *pgxpool.Pool
	if dbCfg.Enabled {
		ctx, cancel := context.WithTimeout(context.Background(), dbCfg.StartupTimeout)
		pool, err = clouddb.OpenPool(ctx, dbCfg)
		cancel()
		if err != nil {
			fmt.Fprintln(os.Stderr, "cloud database unavailable")
			os.Exit(1)
		}
		defer pool.Close()
	}
	readinessCheck := func(ctx context.Context) error {
		if pool == nil {
			return nil
		}
		return postgresdb.CheckReadiness(ctx, pool)
	}
	app, err := cloudserver.NewWithReadiness(cfg, os.Stderr, readinessCheck)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := app.Run(ctx, cfg.Shared.ShutdownTimeout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
