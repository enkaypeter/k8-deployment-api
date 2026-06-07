package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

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

	c.JSON(http.StatusAccepted, gin.H{
		"message":   "deployment request accepted",
		"namespace": req.Namespace,
		"appName":   req.AppName,
		"image":     req.Image,
		"resources": []string{
			"Namespace/" + req.Namespace,
			"ServiceAccount/" + req.AppName + "-sa",
			"ConfigMap/" + req.AppName + "-config",
			"Secret/" + req.AppName + "-secret",
			"Deployment/" + req.AppName,
			"Service/" + req.AppName,
			"Ingress/" + req.AppName,
			"HorizontalPodAutoscaler/" + req.AppName,
			"PodDisruptionBudget/" + req.AppName,
			"NetworkPolicy/" + req.AppName,
			"Role/" + req.AppName + "-role",
			"RoleBinding/" + req.AppName + "-rolebinding",
		},
	})
}
