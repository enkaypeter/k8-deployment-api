package k8s

import (
	"strings"
	"testing"

	"deployment-api/internal/dto"

	corev1 "k8s.io/api/core/v1"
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

func TestGenerateManifests_GeneratesExpectedResourceNames(t *testing.T) {
	req := validDeployRequest()

	manifests, err := GenerateManifests(req)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	expectedResources := []string{
		"Namespace/test-ns",
		"ServiceAccount/nginx-teaser-sa",
		"ConfigMap/nginx-teaser-config",
		"Secret/nginx-teaser-secret",
		"Deployment/nginx-teaser",
		"Service/nginx-teaser",
		"Ingress/nginx-teaser",
		"HorizontalPodAutoscaler/nginx-teaser",
		"PodDisruptionBudget/nginx-teaser",
		"NetworkPolicy/nginx-teaser",
		"Role/nginx-teaser-role",
		"RoleBinding/nginx-teaser-rolebinding",
	}

	if len(manifests.GeneratedResource) != len(expectedResources) {
		t.Fatalf("expected %d generated resources, got %d", len(expectedResources), len(manifests.GeneratedResource))
	}

	for index, expected := range expectedResources {
		if manifests.GeneratedResource[index] != expected {
			t.Fatalf("expected resource %q at index %d, got %q", expected, index, manifests.GeneratedResource[index])
		}
	}
}

func TestGenerateManifests_GeneratesDeploymentCorrectly(t *testing.T) {
	req := validDeployRequest()

	manifests, err := GenerateManifests(req)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	deployment := manifests.Deployment

	if deployment.Name != "nginx-teaser" {
		t.Fatalf("expected deployment name nginx-teaser, got %s", deployment.Name)
	}

	if deployment.Namespace != "test-ns" {
		t.Fatalf("expected namespace test-ns, got %s", deployment.Namespace)
	}

	if deployment.Spec.Replicas == nil {
		t.Fatal("expected deployment replicas to be set")
	}

	if *deployment.Spec.Replicas != 2 {
		t.Fatalf("expected 2 replicas, got %d", *deployment.Spec.Replicas)
	}

	if deployment.Spec.Template.Spec.ServiceAccountName != "nginx-teaser-sa" {
		t.Fatalf("expected service account nginx-teaser-sa, got %s", deployment.Spec.Template.Spec.ServiceAccountName)
	}

	if len(deployment.Spec.Template.Spec.Containers) != 1 {
		t.Fatalf("expected 1 container, got %d", len(deployment.Spec.Template.Spec.Containers))
	}

	container := deployment.Spec.Template.Spec.Containers[0]

	if container.Name != "nginx-teaser" {
		t.Fatalf("expected container name nginx-teaser, got %s", container.Name)
	}

	if container.Image != "nginx:latest" {
		t.Fatalf("expected image nginx:latest, got %s", container.Image)
	}

	if len(container.Ports) != 1 {
		t.Fatalf("expected 1 container port, got %d", len(container.Ports))
	}

	if container.Ports[0].ContainerPort != 80 {
		t.Fatalf("expected container port 80, got %d", container.Ports[0].ContainerPort)
	}
}

func TestGenerateManifests_GeneratesServiceCorrectly(t *testing.T) {
	req := validDeployRequest()

	manifests, err := GenerateManifests(req)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	service := manifests.Service

	if service.Name != "nginx-teaser" {
		t.Fatalf("expected service name nginx-teaser, got %s", service.Name)
	}

	if service.Namespace != "test-ns" {
		t.Fatalf("expected namespace test-ns, got %s", service.Namespace)
	}

	if service.Spec.Type != corev1.ServiceTypeClusterIP {
		t.Fatalf("expected service type ClusterIP, got %s", service.Spec.Type)
	}

	if len(service.Spec.Ports) != 1 {
		t.Fatalf("expected 1 service port, got %d", len(service.Spec.Ports))
	}

	if service.Spec.Ports[0].Port != 80 {
		t.Fatalf("expected service port 80, got %d", service.Spec.Ports[0].Port)
	}
}

func TestGenerateManifests_InvalidCPUQuantity(t *testing.T) {
	req := validDeployRequest()
	req.Resources.CPU = "not-a-cpu-value"

	_, err := GenerateManifests(req)

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if !strings.Contains(err.Error(), "invalid resources.cpu value") {
		t.Fatalf("expected cpu quantity error, got %v", err)
	}
}

func TestGenerateManifestYAML_IncludesExpectedKinds(t *testing.T) {
	req := validDeployRequest()

	manifests, err := GenerateManifests(req)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	yamlOutput, err := GenerateManifestYAML(manifests)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	expectedParts := []string{
		"kind: Namespace",
		"kind: ServiceAccount",
		"kind: ConfigMap",
		"kind: Secret",
		"kind: Deployment",
		"kind: Service",
		"kind: Ingress",
		"kind: HorizontalPodAutoscaler",
		"kind: PodDisruptionBudget",
		"kind: NetworkPolicy",
		"kind: Role",
		"kind: RoleBinding",
	}

	for _, expected := range expectedParts {
		if !strings.Contains(yamlOutput, expected) {
			t.Fatalf("expected generated yaml to contain %q", expected)
		}
	}
}