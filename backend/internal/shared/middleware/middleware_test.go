package middleware

import (
	"bytes"
	"example.invalid/api-testing-platform/backend/internal/shared/apperror"
	"example.invalid/api-testing-platform/backend/internal/shared/logging"
	"github.com/gin-gonic/gin"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestOriginAndHostRejectors(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(RequestID(), OriginRejector(), HostValidator("127.0.0.1", 1234))
	r.GET("/", func(c *gin.Context) { c.Status(http.StatusOK) })
	for name, tc := range map[string]struct {
		origin, host string
		want         int
	}{"origin": {"https://evil.example", "127.0.0.1:1234", http.StatusForbidden}, "host": {"", "127.0.0.1:9999", http.StatusForbidden}, "ok": {"", "127.0.0.1:1234", http.StatusOK}} {
		t.Run(name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1/", nil)
			req.Host = tc.host
			if tc.origin != "" {
				req.Header.Set("Origin", tc.origin)
			}
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Fatalf("got %d, want %d: %s", rec.Code, tc.want, rec.Body.String())
			}
		})
	}
}

func TestBearerRejectsDuplicateAndAcceptsValid(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(RequestID(), Bearer("correct"))
	r.GET("/", func(c *gin.Context) { c.Status(http.StatusOK) })
	for name, tc := range map[string]struct {
		values []string
		want   int
	}{"missing": {nil, http.StatusUnauthorized}, "duplicate": {[]string{"Bearer correct", "Bearer correct"}, http.StatusUnauthorized}, "bad": {[]string{"Bearer wrong"}, http.StatusUnauthorized}, "good": {[]string{"Bearer correct"}, http.StatusOK}} {
		t.Run(name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			for _, v := range tc.values {
				req.Header.Add("Authorization", v)
			}
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Fatalf("got %d, want %d", rec.Code, tc.want)
			}
		})
	}
}

func TestBodyLimitHandlesOversizedRead(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(BodyLimit(4))
	r.POST("/", func(c *gin.Context) {
		b, err := io.ReadAll(c.Request.Body)
		if err != nil {
			c.Status(http.StatusRequestEntityTooLarge)
			return
		}
		c.String(http.StatusOK, string(b))
	})
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/", http.NoBody)
	req.Body = io.NopCloser(&limitedReader{data: "12345"})
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("got %d", rec.Code)
	}
}

type limitedReader struct {
	data string
	pos  int
}

func (r *limitedReader) Read(p []byte) (int, error) {
	if r.pos >= len(r.data) {
		return 0, io.EOF
	}
	n := copy(p, r.data[r.pos:])
	r.pos += n
	return n, nil
}
func (r *limitedReader) Close() error { return nil }

func TestRecoveryReturnsSafeProblem(t *testing.T) {
	gin.SetMode(gin.TestMode)
	var logs bytes.Buffer
	r := gin.New()
	r.Use(RequestID(), Recovery(logging.New("info", "json", &logs)))
	r.GET("/", func(*gin.Context) { panic("secret panic details") })
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("got %d", rec.Code)
	}
	if bytes.Contains(rec.Body.Bytes(), []byte("secret panic")) || bytes.Contains(logs.Bytes(), []byte("secret panic")) {
		t.Fatal("panic details leaked")
	}
	if !bytes.Contains(logs.Bytes(), []byte("panic recovered")) {
		t.Fatal("recovery was not logged")
	}
}

func TestAllowedMethodsMatchesParameterizedRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/items/:id", func(c *gin.Context) {})
	r.POST("/items/:id", func(c *gin.Context) {})
	r.DELETE("/items/:id", func(c *gin.Context) {})
	if got := AllowedMethods(r.Routes(), "/items/42"); got != "GET, POST, DELETE" {
		t.Fatalf("got %q", got)
	}
	if got := AllowedMethods(r.Routes(), "/unknown"); got != "" {
		t.Fatalf("unknown path advertised %q", got)
	}
}

func TestOriginRejectsEmptyAndDuplicateHeaders(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(RequestID(), OriginRejector())
	r.GET("/", func(c *gin.Context) { c.Status(http.StatusOK) })
	for _, values := range [][]string{{""}, {"https://one", "https://two"}} {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		for _, value := range values {
			req.Header.Add("Origin", value)
		}
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("origin values %v got %d", values, rec.Code)
		}
	}
}

func TestErrorContractHandlesContextErrors(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(RequestID(), ErrorContract())
	r.GET("/", func(c *gin.Context) { _ = c.Error(apperror.New(apperror.Conflict, "CONFLICT", "safe conflict")) })
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusConflict {
		t.Fatalf("got %d", rec.Code)
	}
}
