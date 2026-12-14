// Package middleware provides explicit security and observability middleware.
package middleware

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"

	"example.invalid/api-testing-platform/backend/internal/shared/apperror"
	"example.invalid/api-testing-platform/backend/internal/shared/logging"
	"example.invalid/api-testing-platform/backend/internal/shared/response"
	"github.com/gin-gonic/gin"
)

var ginReleaseOnce sync.Once

func ConfigureGin() { ginReleaseOnce.Do(func() { gin.SetMode(gin.ReleaseMode) }) }

func AllowedMethods(routes gin.RoutesInfo, path string) string {
	seen := make(map[string]bool)
	for _, route := range routes {
		if route.Method == "HEAD" || route.Method == "OPTIONS" {
			continue
		}
		if routePathMatches(route.Path, path) {
			seen[route.Method] = true
		}
	}
	ordered := []string{"GET", "POST", "PUT", "PATCH", "DELETE", "CONNECT", "TRACE"}
	values := make([]string, 0, len(seen))
	for _, method := range ordered {
		if seen[method] {
			values = append(values, method)
		}
	}
	return strings.Join(values, ", ")
}

func routePathMatches(pattern, path string) bool {
	p := strings.Split(strings.Trim(pattern, "/"), "/")
	v := strings.Split(strings.Trim(path, "/"), "/")
	if len(p) == 1 && p[0] == "" {
		return path == "/"
	}
	for i := 0; i < len(p); i++ {
		if i >= len(v) {
			return false
		}
		if strings.HasPrefix(p[i], "*") {
			return true
		}
		if !strings.HasPrefix(p[i], ":") && p[i] != v[i] {
			return false
		}
	}
	return len(p) == len(v)
}

func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		b := make([]byte, 16)
		if _, err := rand.Read(b); err != nil {
			response.Error(c, apperror.Wrap(apperror.Internal, "REQUEST_ID_FAILURE", "Request could not be correlated", err))
			return
		}
		id := hex.EncodeToString(b)
		c.Set("request_id", id)
		c.Header("X-Request-ID", id)
		c.Next()
	}
}

func SecurityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("Referrer-Policy", "no-referrer")
		c.Header("Cache-Control", "no-store")
		c.Header("X-Frame-Options", "DENY")
		c.Next()
	}
}

func BodyLimit(max int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.ContentLength > max {
			response.Error(c, apperror.New(apperror.PayloadTooLarge, "PAYLOAD_TOO_LARGE", "Request body is too large"))
			return
		}
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, max)
		c.Next()
	}
}

func OriginRejector() gin.HandlerFunc {
	return func(c *gin.Context) {
		present := false
		for key := range c.Request.Header {
			if strings.EqualFold(key, "Origin") {
				present = true
				break
			}
		}
		if present {
			response.Error(c, apperror.New(apperror.Forbidden, "ORIGIN_NOT_ALLOWED", "Browser-origin requests are not allowed"))
			return
		}
		c.Next()
	}
}

func HostValidator(host string, port int) gin.HandlerFunc {
	return func(c *gin.Context) {
		expected := fmt.Sprintf("%s:%d", host, port)
		actual := c.Request.Host
		if actual != expected {
			response.Error(c, apperror.New(apperror.Forbidden, "HOST_NOT_ALLOWED", "Host is not allowed"))
			return
		}
		c.Next()
	}
}

func Bearer(token string) gin.HandlerFunc {
	return func(c *gin.Context) {
		values, ok := c.Request.Header["Authorization"]
		if !ok || len(values) != 1 {
			response.Error(c, apperror.New(apperror.Unauthorized, "UNAUTHORIZED", "Authentication is required"))
			return
		}
		parts := strings.Fields(values[0])
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || len(parts[1]) != len(token) || subtle.ConstantTimeCompare([]byte(parts[1]), []byte(token)) != 1 {
			response.Error(c, apperror.New(apperror.Unauthorized, "UNAUTHORIZED", "Authentication is required"))
			return
		}
		c.Next()
	}
}

func Recovery(log *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				c.Abort()
				log.Error("handler panic", "request_id", response.RequestID(c), "error", "panic recovered")
				if !c.Writer.Written() {
					response.Error(c, apperror.New(apperror.Internal, "INTERNAL_ERROR", "An unexpected internal error occurred"))
				}
			}
		}()
		c.Next()
	}
}

func AccessLog(log *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		started := time.Now()
		c.Next()
		route := c.FullPath()
		if route == "" {
			route = "unmatched"
		}
		attrs := logging.RedactAttrs(slog.String("request_id", response.RequestID(c)), slog.String("method", c.Request.Method), slog.String("route", route), slog.Int("status", c.Writer.Status()), slog.Duration("duration", time.Since(started)))
		log.LogAttrs(c.Request.Context(), slog.LevelInfo, "http request", attrs...)
	}
}

func ErrorContract() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		if len(c.Errors) > 0 && !c.Writer.Written() {
			response.Error(c, c.Errors.Last().Err)
		}
	}
}
