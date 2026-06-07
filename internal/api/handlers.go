package api

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"deployment-api/internal/deploy"
	"deployment-api/internal/dto"
)

func HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"service": "k8s deployment api",
	})
}

func CreateDeployment(c *gin.Context) {
	var req dto.DeployRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid request body",
			"error":   err.Error(),
		})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 30*time.Second)
	defer cancel()

	response, err := deploy.CreateDeployment(ctx, req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "deployment failed",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, response)
}
