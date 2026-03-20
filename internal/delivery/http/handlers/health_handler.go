package handlers

import (
	"net/http"

	"github.com/gin-api/internal/models"
	"github.com/gin-gonic/gin"
)

// HealthCheck responds with the server's health status
func HealthCheck(c *gin.Context) {
	res := models.Response{
		Status:  http.StatusOK,
		Message: "Server is healthy",
		Data:    nil,
	}
	c.JSON(http.StatusOK, res)
}
