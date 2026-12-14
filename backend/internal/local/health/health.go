package health

import (
	"example.invalid/api-testing-platform/backend/internal/shared/apperror"
	"example.invalid/api-testing-platform/backend/internal/shared/lifecycle"
	"example.invalid/api-testing-platform/backend/internal/shared/response"
	"github.com/gin-gonic/gin"
	"net/http"
)

func Handler(readiness *lifecycle.Readiness) gin.HandlerFunc {
	return func(c *gin.Context) {
		response.OK(c, http.StatusOK, "HEALTH_OK", "Service is healthy", gin.H{"status": "healthy"}, gin.H{})
	}
}
func ReadyHandler(readiness *lifecycle.Readiness) gin.HandlerFunc {
	return func(c *gin.Context) {
		if readiness.Ready() {
			response.OK(c, http.StatusOK, "READY", "Service is ready", gin.H{"status": "ready"}, gin.H{})
			return
		}
		response.Error(c, apperror.New(apperror.Unavailable, "NOT_READY", "Service is not ready"))
	}
}
