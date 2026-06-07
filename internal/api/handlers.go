package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"deployment-api/internal/k8s"
	"deployment-api/internal/deploy"
	"deployment-api/internal/validation"
)

func HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"service": "k8s deployment api",
	})
}

func CreateDeployment(c *gin.Context) {
	var req deploy.DeployRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid request body",
			"error":   err.Error(),
		})
		return
	}

	if err := validation.ValidateDeployRequest(req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "validation failed",
			"error":   err.Error(),
		})
		return
	}

	manifests, err := k8s.GenerateManifests(req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "failed to generate manifests",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusAccepted, gin.H{
		"message":   "deployment manifests generated successfully",
		"namespace": req.Namespace,
		"appName":   req.AppName,
		"image":     req.Image,
		"resources": manifests.GeneratedResource,
	})

}