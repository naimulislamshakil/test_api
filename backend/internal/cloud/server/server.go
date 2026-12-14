package server

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"strconv"
	"time"

	cloudconfig "example.invalid/api-testing-platform/backend/internal/cloud/config"
	"example.invalid/api-testing-platform/backend/internal/cloud/health"
	"example.invalid/api-testing-platform/backend/internal/shared/apperror"
	"example.invalid/api-testing-platform/backend/internal/shared/lifecycle"
	"example.invalid/api-testing-platform/backend/internal/shared/logging"
	"example.invalid/api-testing-platform/backend/internal/shared/middleware"
	"example.invalid/api-testing-platform/backend/internal/shared/response"
	"github.com/gin-gonic/gin"
)

type App struct {
	HTTP           *http.Server
	Listener       net.Listener
	Readiness      *lifecycle.Readiness
	log            *slog.Logger
	readinessCheck func(context.Context) error
}

func New(cfg cloudconfig.Config, logWriter io.Writer) (*App, error) {
	return newApp(cfg, logWriter, nil)
}

func NewWithReadiness(cfg cloudconfig.Config, logWriter io.Writer, check func(context.Context) error) (*App, error) {
	return newApp(cfg, logWriter, check)
}

func newApp(cfg cloudconfig.Config, logWriter io.Writer, readinessCheck func(context.Context) error) (*App, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if logWriter == nil {
		logWriter = os.Stderr
	}
	listener, err := net.Listen("tcp4", net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port)))
	if err != nil {
		return nil, fmt.Errorf("listen on cloud address: %w", err)
	}
	log := logging.New(cfg.Shared.LogLevel, cfg.Shared.LogFormat, logWriter).With("application", cfg.Shared.AppName, "runtime", "cloud")
	middleware.ConfigureGin()
	router := gin.New()
	router.HandleMethodNotAllowed = true
	router.RedirectTrailingSlash = false
	router.RedirectFixedPath = false
	if err := router.SetTrustedProxies(cfg.TrustedProxies); err != nil {
		_ = listener.Close()
		return nil, fmt.Errorf("disable trusted proxies: %w", err)
	}
	readiness := &lifecycle.Readiness{}
	readiness.SetReady(readinessCheck == nil)
	router.Use(middleware.RequestID(), middleware.SecurityHeaders(), middleware.AccessLog(log), middleware.Recovery(log), middleware.BodyLimit(cfg.Shared.MaxRequestBodyBytes), middleware.ErrorContract())
	router.NoRoute(func(c *gin.Context) {
		response.Error(c, apperror.New(apperror.NotFound, "NOT_FOUND", "Resource was not found"))
	})
	router.NoMethod(func(c *gin.Context) {
		if allow := middleware.AllowedMethods(router.Routes(), c.Request.URL.Path); allow != "" {
			c.Header("Allow", allow)
		}
		response.Error(c, apperror.New(apperror.MethodNotAllowed, "METHOD_NOT_ALLOWED", "Method is not allowed"))
	})
	api := router.Group("/api/v1")
	api.GET("/health", health.Handler(readiness))
	api.GET("/ready", health.ReadyHandler(readiness))
	return &App{HTTP: &http.Server{Handler: router, ReadHeaderTimeout: cfg.Shared.ReadHeaderTimeout, ReadTimeout: cfg.Shared.ReadTimeout, WriteTimeout: cfg.Shared.WriteTimeout, IdleTimeout: cfg.Shared.IdleTimeout, MaxHeaderBytes: cfg.Shared.MaxHeaderBytes}, Listener: listener, Readiness: readiness, log: log, readinessCheck: readinessCheck}, nil
}
func (a *App) Address() string { return a.Listener.Addr().String() }
func (a *App) Serve() error {
	err := a.HTTP.Serve(a.Listener)
	if err == http.ErrServerClosed {
		return nil
	}
	return err
}
func (a *App) Run(ctx context.Context, shutdownTimeout time.Duration) error {
	done := make(chan error, 1)
	monitorDone := make(chan struct{})
	monitorCtx, stopMonitor := context.WithCancel(ctx)
	if a.readinessCheck != nil && ctx.Err() == nil {
		checkCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
		err := a.readinessCheck(checkCtx)
		cancel()
		if ctx.Err() == nil {
			a.Readiness.SetReady(err == nil)
		}
	}
	if a.readinessCheck != nil {
		go a.monitorReadiness(monitorCtx, monitorDone)
	} else {
		close(monitorDone)
	}
	a.log.Info("runtime ready", "address", a.Address())
	go func() { done <- a.Serve() }()
	select {
	case serveErr := <-done:
		stopMonitor()
		<-monitorDone
		a.Readiness.SetReady(false)
		return serveErr
	case <-ctx.Done():
		stopMonitor()
		<-monitorDone
		a.Readiness.SetReady(false)
		a.log.Info("runtime shutting down")
		shutdownErr := lifecycle.Shutdown(context.Background(), a.HTTP, shutdownTimeout)
		serveErr := <-done
		if shutdownErr != nil {
			return shutdownErr
		}
		return serveErr
	}
}

func (a *App) monitorReadiness(ctx context.Context, done chan<- struct{}) {
	defer close(done)
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	check := func() {
		if ctx.Err() != nil {
			return
		}
		checkCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
		err := a.readinessCheck(checkCtx)
		cancel()
		if ctx.Err() == nil {
			a.Readiness.SetReady(err == nil)
		}
	}
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			check()
		}
	}
}
