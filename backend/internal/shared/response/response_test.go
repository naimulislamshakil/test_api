package response

import (
	"encoding/json"
	"example.invalid/api-testing-platform/backend/internal/shared/apperror"
	"github.com/gin-gonic/gin"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSuccessAndProblemContracts(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(func(c *gin.Context) { c.Set("request_id", "req-123"); c.Next() })
	r.GET("/ok", func(c *gin.Context) {
		OK(c, http.StatusOK, "HEALTH_OK", "Service is healthy", map[string]string{"status": "healthy"}, map[string]any{})
	})
	r.GET("/err", func(c *gin.Context) {
		Error(c, apperror.New(apperror.Unauthorized, "UNAUTHORIZED", "Authentication is required"))
	})
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/ok", nil))
	var success Success
	if err := json.Unmarshal(rec.Body.Bytes(), &success); err != nil {
		t.Fatal(err)
	}
	if !success.Success || success.StatusCode != 200 || success.RequestID != "req-123" {
		t.Fatalf("unexpected success: %+v", success)
	}
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/err", nil))
	if rec.Code != http.StatusUnauthorized || rec.Header().Get("Content-Type") != "application/problem+json" {
		t.Fatalf("unexpected problem headers: %d %q", rec.Code, rec.Header().Get("Content-Type"))
	}
	var problem Problem
	if err := json.Unmarshal(rec.Body.Bytes(), &problem); err != nil {
		t.Fatal(err)
	}
	if problem.Status != rec.Code || problem.Success || problem.Code != "UNAUTHORIZED" {
		t.Fatalf("unexpected problem: %+v", problem)
	}
}

func TestNoContentHasNoBody(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/", func(c *gin.Context) { NoContent(c) })
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusNoContent || rec.Body.Len() != 0 {
		t.Fatalf("expected empty 204, got %d %q", rec.Code, rec.Body.String())
	}
}
