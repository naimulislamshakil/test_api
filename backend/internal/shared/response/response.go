// Package response implements the versioned REST response contract.
package response

import (
	"example.invalid/api-testing-platform/backend/internal/shared/apperror"
	"github.com/gin-gonic/gin"
	"net/http"
)

type Success struct {
	Success    bool   `json:"success"`
	StatusCode int    `json:"status_code"`
	Code       string `json:"code"`
	Message    string `json:"message"`
	Data       any    `json:"data"`
	Meta       any    `json:"meta"`
	RequestID  string `json:"request_id"`
}
type Problem struct {
	Type      string                `json:"type"`
	Title     string                `json:"title"`
	Status    int                   `json:"status"`
	Detail    string                `json:"detail"`
	Success   bool                  `json:"success"`
	Code      string                `json:"code"`
	Errors    []apperror.FieldError `json:"errors"`
	RequestID string                `json:"request_id"`
}

func OK(c *gin.Context, status int, code, message string, data, meta any) {
	if c.Writer.Written() {
		return
	}
	c.JSON(status, Success{true, status, code, message, data, meta, RequestID(c)})
}
func NoContent(c *gin.Context) {
	if !c.Writer.Written() {
		c.Status(http.StatusNoContent)
	}
}
func Error(c *gin.Context, err error) {
	if c.Writer.Written() {
		return
	}
	ae := apperror.From(err)
	status := ae.Status()
	if status == http.StatusUnauthorized {
		c.Header("WWW-Authenticate", `Bearer realm="local-api"`)
	}
	c.Header("Content-Type", "application/problem+json")
	c.AbortWithStatusJSON(status, Problem{"about:blank", http.StatusText(status), status, ae.Message, false, ae.Code, ae.Details, RequestID(c)})
}
func RequestID(c *gin.Context) string {
	if v, ok := c.Get("request_id"); ok {
		if id, ok := v.(string); ok {
			return id
		}
	}
	return ""
}
