package validation

import (
	"errors"
	"fmt"
	"strings"

	"deployment-api/internal/deploy"
)

func ValidateDeployRequest(req deploy.DeployRequest) error {
	if strings.TrimSpace(req.AppName) == "" {
		return errors.New("appName is required")
	}

	if strings.TrimSpace(req.Namespace) == "" {
		return errors.New("namespace is required")
	}

	if strings.TrimSpace(req.Image) == "" {
		return errors.New("image is required")
	}

	if req.Replicas < 1 {
		return errors.New("replicas must be greater than or equal to 1")
	}

	if req.ContainerPort < 1 || req.ContainerPort > 65535 {
		return errors.New("containerPort must be between 1 and 65535")
	}

	if req.Service.Port < 1 || req.Service.Port > 65535 {
		return errors.New("service.port must be between 1 and 65535")
	}

	if req.Service.Type == "" {
		return errors.New("service.type is required")
	}

	if req.Service.Type != "ClusterIP" && req.Service.Type != "NodePort" && req.Service.Type != "LoadBalancer" {
		return fmt.Errorf("service.type must be one of ClusterIP, NodePort, or LoadBalancer")
	}

	if strings.TrimSpace(req.Ingress.Host) == "" {
		return errors.New("ingress.host is required")
	}

	if req.Ingress.Path == "" {
		return errors.New("ingress.path is required")
	}

	if req.Autoscaling.MinReplicas < 1 {
		return errors.New("autoscaling.minReplicas must be greater than or equal to 1")
	}

	if req.Autoscaling.MaxReplicas < req.Autoscaling.MinReplicas {
		return errors.New("autoscaling.maxReplicas must be greater than or equal to autoscaling.minReplicas")
	}

	if req.Autoscaling.TargetCPUUtilizationPercentage < 1 || req.Autoscaling.TargetCPUUtilizationPercentage > 100 {
		return errors.New("autoscaling.targetCPUUtilizationPercentage must be between 1 and 100")
	}

	return nil
}
