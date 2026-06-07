package validation

import (
	"strings"
	"testing"

	"deployment-api/internal/dto"
)

func validDeployRequest() dto.DeployRequest {
	return dto.DeployRequest{
		AppName:       "nginx-teaser",
		Namespace:     "test-ns",
		Image:         "nginx:latest",
		Replicas:      2,
		ContainerPort: 80,
		Env: map[string]string{
			"APP_ENV": "development",
		},
		Service: dto.ServiceConfig{
			Type: "ClusterIP",
			Port: 80,
		},
		Ingress: dto.IngressConfig{
			Host: "demo.local",
			Path: "/",
		},
		Resources: dto.ResourceConfig{
			CPU:    "250m",
			Memory: "256Mi",
		},
		Autoscaling: dto.AutoscalingConfig{
			MinReplicas:                    1,
			MaxReplicas:                    5,
			TargetCPUUtilizationPercentage: 70,
		},
	}
}

func TestValidateDeployRequest_ValidRequest(t *testing.T) {
	req := validDeployRequest()

	err := ValidateDeployRequest(req)

	if err != nil {
		t.Fatalf("expected no validation error, got %v", err)
	}
}

func TestValidateDeployRequest_MissingAppName(t *testing.T) {
	req := validDeployRequest()
	req.AppName = ""

	err := ValidateDeployRequest(req)

	if err == nil {
		t.Fatal("expected validation error, got nil")
	}

	if !strings.Contains(err.Error(), "appName is required") {
		t.Fatalf("expected appName validation error, got %v", err)
	}
}

func TestValidateDeployRequest_InvalidContainerPort(t *testing.T) {
	req := validDeployRequest()
	req.ContainerPort = 70000

	err := ValidateDeployRequest(req)

	if err == nil {
		t.Fatal("expected validation error, got nil")
	}

	if !strings.Contains(err.Error(), "containerPort must be between 1 and 65535") {
		t.Fatalf("expected containerPort validation error, got %v", err)
	}
}

func TestValidateDeployRequest_InvalidServiceType(t *testing.T) {
	req := validDeployRequest()
	req.Service.Type = "InvalidType"

	err := ValidateDeployRequest(req)

	if err == nil {
		t.Fatal("expected validation error, got nil")
	}

	if !strings.Contains(err.Error(), "service.type must be one of") {
		t.Fatalf("expected service.type validation error, got %v", err)
	}
}

func TestValidateDeployRequest_InvalidAutoscalingRange(t *testing.T) {
	req := validDeployRequest()
	req.Autoscaling.MinReplicas = 5
	req.Autoscaling.MaxReplicas = 2

	err := ValidateDeployRequest(req)

	if err == nil {
		t.Fatal("expected validation error, got nil")
	}

	if !strings.Contains(err.Error(), "autoscaling.maxReplicas") {
		t.Fatalf("expected autoscaling validation error, got %v", err)
	}
}