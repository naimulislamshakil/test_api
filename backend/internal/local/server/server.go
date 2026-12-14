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

	localconfig "example.invalid/api-testing-platform/backend/internal/local/config"
	"example.invalid/api-testing-platform/backend/internal/local/health"
	"example.invalid/api-testing-platform/backend/internal/local/session"
	"example.invalid/api-testing-platform/backend/internal/shared/apperror"
	"example.invalid/api-testing-platform/backend/internal/shared/lifecycle"
	"example.invalid/api-testing-platform/backend/internal/shared/logging"
	"example.invalid/api-testing-platform/backend/internal/shared/middleware"
	"example.invalid/api-testing-platform/backend/internal/shared/response"
	"github.com/gin-gonic/gin"
)

type App struct {
	HTTP             *http.Server
	Listener         net.Listener
	Readiness        *lifecycle.Readiness
	Token            string
	BootstrapVersion string
	log              *slog.Logger
}

func New(cfg localconfig.Config, logWriter io.Writer) (*App, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if logWriter == nil {
		logWriter = os.Stderr
	}
	listener, err := net.Listen("tcp4", net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port)))
	if err != nil {
		return nil, fmt.Errorf("listen on local loopback: %w", err)
	}
	addr, ok := listener.Addr().(*net.TCPAddr)
	if !ok || !addr.IP.IsLoopback() || !addr.IP.Equal(net.IPv4(127, 0, 0, 1)) {
		_ = listener.Close()
		return nil, fmt.Errorf("local listener is not IPv4 loopback")
	}
	token, err := session.NewToken()
	if err != nil {
		_ = listener.Close()
		return nil, err
	}
	log := logging.New(cfg.Shared.LogLevel, cfg.Shared.LogFormat, logWriter).With("application", cfg.Shared.AppName, "runtime", "local")
	middleware.ConfigureGin()
	router := gin.New()
	router.HandleMethodNotAllowed = true
	router.RedirectTrailingSlash = false
	router.RedirectFixedPath = false
	if err := router.SetTrustedProxies(nil); err != nil {
		_ = listener.Close()
		return nil, fmt.Errorf("disable trusted proxies: %w", err)
	}
	readiness := &lifecycle.Readiness{}
	readiness.SetReady(true)
	router.Use(middleware.RequestID(), middleware.SecurityHeaders(), middleware.AccessLog(log), middleware.Recovery(log), middleware.BodyLimit(cfg.Shared.MaxRequestBodyBytes), middleware.ErrorContract(), middleware.HostValidator(cfg.Host, addr.Port), middleware.OriginRejector(), middleware.Bearer(token))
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
	return &App{HTTP: &http.Server{Handler: router, ReadHeaderTimeout: cfg.Shared.ReadHeaderTimeout, ReadTimeout: cfg.Shared.ReadTimeout, WriteTimeout: cfg.Shared.WriteTimeout, IdleTimeout: cfg.Shared.IdleTimeout, MaxHeaderBytes: cfg.Shared.MaxHeaderBytes}, Listener: listener, Readiness: readiness, Token: token, BootstrapVersion: cfg.BootstrapVersion, log: log}, nil
}

func (a *App) Address() string { return a.Listener.Addr().String() }
func (a *App) Port() int       { return a.Listener.Addr().(*net.TCPAddr).Port }
func (a *App) Serve() error {
	err := a.HTTP.Serve(a.Listener)
	if err == http.ErrServerClosed {
		return nil
	}
	return err
}
func (a *App) Run(ctx context.Context, shutdownTimeout time.Duration) error {
	done := make(chan error, 1)
	a.log.Info("runtime ready", "address", a.Address())
	go func() { done <- a.Serve() }()
	select {
	case serveErr := <-done:
		a.Readiness.SetReady(false)
		return serveErr
	case <-ctx.Done():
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
