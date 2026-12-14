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

func TestProblemStatusMediaTypeAcrossCategories(t *testing.T) {
	cases := []struct {
		name   string
		kind   apperror.Kind
		status int
	}{{"400", apperror.InvalidRequest, 400}, {"401", apperror.Unauthorized, 401}, {"403", apperror.Forbidden, 403}, {"404", apperror.NotFound, 404}, {"405", apperror.MethodNotAllowed, 405}, {"413", apperror.PayloadTooLarge, 413}, {"415", apperror.UnsupportedMediaType, 415}, {"500", apperror.Internal, 500}, {"503", apperror.Unavailable, 503}}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gin.SetMode(gin.TestMode)
			r := gin.New()
			r.GET("/", func(c *gin.Context) { Error(c, NewProblemForTest(tc.kind)) })
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
			if rec.Code != tc.status || rec.Header().Get("Content-Type") != "application/problem+json" {
				t.Fatalf("got status=%d content-type=%q", rec.Code, rec.Header().Get("Content-Type"))
			}
		})
	}
}

func NewProblemForTest(kind apperror.Kind) error {
	codes := map[apperror.Kind]string{apperror.InvalidRequest: "BAD_REQUEST", apperror.Unauthorized: "UNAUTHORIZED", apperror.Forbidden: "FORBIDDEN", apperror.NotFound: "NOT_FOUND", apperror.MethodNotAllowed: "METHOD_NOT_ALLOWED", apperror.PayloadTooLarge: "PAYLOAD_TOO_LARGE", apperror.UnsupportedMediaType: "UNSUPPORTED_MEDIA_TYPE", apperror.Internal: "INTERNAL_ERROR", apperror.Unavailable: "UNAVAILABLE"}
	return apperror.New(kind, codes[kind], "safe public message")
}
