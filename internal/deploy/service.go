package deploy

import (
	"context"
	"fmt"

	"deployment-api/internal/dto"
	"deployment-api/internal/k8s"
	"deployment-api/internal/validation"
)

func CreateDeployment(ctx context.Context, req dto.DeployRequest) (*dto.DeployResponse, error) {
	if err := validation.ValidateDeployRequest(req); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	manifests, err := k8s.GenerateManifests(req)
	if err != nil {
		return nil, fmt.Errorf("failed to generate manifests: %w", err)
	}

	generatedManifestYAML, err := k8s.GenerateManifestYAML(manifests)
	if err != nil {
		return nil, fmt.Errorf("failed to generate manifest yaml: %w", err)
	}

	clientset, err := k8s.NewClientSet()
	if err != nil {
		return nil, fmt.Errorf("failed to create kubernetes client: %w", err)
	}

	if err := k8s.ApplyManifests(ctx, clientset, manifests); err != nil {
		return nil, fmt.Errorf("failed to apply manifests: %w", err)
	}

	manifestFile, err := k8s.SaveManifestYAML("generated", req.Namespace, req.AppName, generatedManifestYAML)
	if err != nil {
		return nil, fmt.Errorf("failed to save generated manifest yaml: %w", err)
	}

	return &dto.DeployResponse{
		Message:            "deployment applied successfully",
		Data: dto.DeploymentObject{
			Namespace:          req.Namespace,
			AppName:            req.AppName,
			Image:              req.Image,
			Resources:          manifests.GeneratedResource,
			ManifestFile:       manifestFile,
		},
	}, nil
}
