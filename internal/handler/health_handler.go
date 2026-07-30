package handler

import (
	"net/http"

	"github.com/dickyybayu/tiketin-api/internal/response"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type HealthHandler struct {
	db *gorm.DB
}

func NewHealthHandler(db *gorm.DB) *HealthHandler {
	return &HealthHandler{db: db}
}

func (h *HealthHandler) Check(c *gin.Context) {
	sqlDB, err := h.db.DB()
	if err != nil {
		response.Error(c, http.StatusServiceUnavailable, "database connection is unavailable")
		return
	}

	if err := sqlDB.Ping(); err != nil {
		response.Error(c, http.StatusServiceUnavailable, "database is not responding")
		return
	}

	response.Success(c, http.StatusOK, "service is running", gin.H{
		"server":   "healthy",
		"database": "connected",
	})
}
