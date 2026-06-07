package api

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"deployment-api/internal/deploy"
	"deployment-api/internal/k8s"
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

	clientset, err := k8s.NewClientSet()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "failed to create kubernetes client",
			"error":   err.Error(),
		})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 30*time.Second)
	defer cancel()

	if err := k8s.ApplyManifests(ctx, clientset, manifests); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "failed to apply manifests",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":   "deployment applied successfully",
		"namespace": req.Namespace,
		"appName":   req.AppName,
		"image":     req.Image,
		"resources": manifests.GeneratedResource,
	})
}