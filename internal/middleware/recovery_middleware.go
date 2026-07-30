package middleware

import (
	"net/http"

	"github.com/dickyybayu/tiketin-api/internal/response"
	"github.com/gin-gonic/gin"
)

func RecoveryMiddleware() gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, recovered interface{}) {
		response.Error(c, http.StatusInternalServerError, "internal server error")
	})
}
