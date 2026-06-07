# Kubernetes Manifest Deploy API

A lightweight Go API that accepts an application deployment request as JSON, generates a complete set of Kubernetes manifests, applies them to a local Kubernetes cluster, and saves the generated manifests to disk.

This project was built for the VIBSL technical assessment.

## Table of Contents

* [Overview](#overview)
* [Tech Stack](#tech-stack)
* [Prerequisites](#prerequisites)
* [Local Kubernetes Setup](#local-kubernetes-setup)
* [Running the API](#running-the-api)
* [API Usage](#api-usage)
* [Generated Manifests](#generated-manifests)
* [Verifying the Deployment](#verifying-the-deployment)
* [Running Tests](#running-tests)
* [Design Decisions](#design-decisions)
* [Assumptions](#assumptions)
* [Limitations](#limitations)
* [Future Improvements](#future-improvements)

## Overview

The API provides a simple deployment interface over Kubernetes.

A client sends a JSON request containing application details such as the application name, namespace, container image, ports, environment variables, resource requirements, ingress host, and autoscaling settings.

The API then:

1. Validates the request payload.
2. Generates Kubernetes resource objects using typed Kubernetes Go structs.
3. Applies the resources to the configured Kubernetes cluster using `client-go`.
4. Saves the generated YAML manifests to disk.
5. Returns a response containing the applied resources and generated manifest file path.

## Tech Stack

* Go
* Gin
* Kubernetes `client-go`
* Kubernetes API types
* `sigs.k8s.io/yaml`
* Minikube for local Kubernetes testing


## Prerequisites

Install the following:

* Go 1.22 or newer
* Docker
* kubectl
* minikube

The project was tested with minikube, but it should also work with any Kubernetes cluster that is reachable through a valid kubeconfig, including kind, K3s, or Docker Desktop Kubernetes.

## Local Kubernetes Setup

Start a local minikube cluster:

```bash
minikube start
```

Enable the ingress addon:

```bash
minikube addons enable ingress
```

Enable metrics-server for HPA metrics:

```bash
minikube addons enable metrics-server
```

Confirm the cluster is running:

```bash
kubectl get nodes
```

Expected output should show at least one node in `Ready` state.

## Running the API

Install dependencies:

```bash
go mod tidy
```

Start the API:

```bash
go run ./cmd/api
```

The API listens on port `8080`.

## API Usage

### Health Check

```bash
curl http://localhost:8080/health
```

Expected response:

```json
{
  "service": "k8s deployment api",
  "status": "ok"
}
```

### Create Deployment

```http
POST /deployments
```

Sample request:

```json
{
  "appName": "nginx-teaser",
  "namespace": "test-ns",
  "image": "nginx:latest",
  "replicas": 2,
  "containerPort": 80,
  "env": {
    "APP_ENV": "development"
  },
  "service": {
    "type": "ClusterIP",
    "port": 80
  },
  "ingress": {
    "host": "demo.local",
    "path": "/"
  },
  "resources": {
    "cpu": "250m",
    "memory": "256Mi"
  },
  "autoscaling": {
    "minReplicas": 1,
    "maxReplicas": 5,
    "targetCPUUtilizationPercentage": 70
  }
}
```

The same request is available at:

```text
examples/request.json
```

Run it with:

```bash
curl -X POST http://localhost:8080/deployments \
  -H "Content-Type: application/json" \
  --data @examples/request.json
```

Sample response:

```json
{
  "message": "deployment applied successfully",
  "namespace": "test-ns",
  "appName": "nginx-teaser",
  "image": "nginx:latest",
  "resources": [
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
    "RoleBinding/nginx-teaser-rolebinding"
  ],
  "manifestFile": "generated/test-ns/nginx-teaser.yaml"
}
```

## Generated Manifests

After a successful deployment, the API writes the generated manifests to:

```text
generated/<namespace>/<app-name>.yaml
```

For the sample request, the generated file is:

```text
generated/test-ns/nginx-teaser.yaml
```

A staged sample is also included at:

```text
examples/generated-manifests.yaml
```

The generated manifest file contains all Kubernetes resources in a single multi-document YAML file.

Example layout:

```yaml
apiVersion: v1
kind: Namespace
metadata:
  name: test-ns
---
apiVersion: v1
kind: ServiceAccount
metadata:
  name: nginx-teaser-sa
  namespace: test-ns
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: nginx-teaser
  namespace: test-ns
```

## Verifying the Deployment

After calling `POST /deployments`, verify the namespace:

```bash
kubectl get namespace test-ns
```

Verify the generated resources:

```bash
kubectl get serviceaccount,configmap,secret,deployment,service,ingress,hpa,pdb,networkpolicy,role,rolebinding -n test-ns
```

Check the Deployment rollout:

```bash
kubectl rollout status deployment/nginx-teaser -n test-ns
```

Check the running pods:

```bash
kubectl get pods -n test-ns -l app.kubernetes.io/name=nginx-teaser
```

Expected pod status:

```text
Running
```

### Test the Service

The sample request creates a `ClusterIP` Service, so the easiest local verification is port forwarding:

```bash
kubectl port-forward service/nginx-teaser 8081:80 -n test-ns
```

In another terminal:

```bash
curl http://localhost:8081
```

For the sample `nginx:latest` image, the response should be the Nginx welcome page.

### Test ConfigMap and Secret Injection

The Deployment loads environment variables from both the generated ConfigMap and placeholder Secret.

Check the ConfigMap value:

```bash
kubectl exec -n test-ns deployment/nginx-teaser -- printenv | grep APP_ENV
```

Expected output:

```text
APP_ENV=development
```

Check the placeholder Secret value:

```bash
kubectl exec -n test-ns deployment/nginx-teaser -- printenv | grep PLACEHOLDER_SECRET
```

Expected output:

```text
PLACEHOLDER_SECRET=replace-me
```

## Running Tests

Run all tests:

```bash
go test ./...
```

The current tests focus on deterministic behaviour:

* Request validation
* Manifest generation
* Generated resource names
* Generated YAML contents

## Design Decisions

### Typed Kubernetes objects instead of raw YAML templates

The manifests are generated using Kubernetes Go API types rather than string templates. This gives stronger type safety and makes the code easier to evolve.

### `client-go` instead of shelling out to `kubectl`

The API talks directly to the Kubernetes API server using `client-go`. This avoids depending on shell commands inside the application runtime.

### Create-or-update behaviour

The apply layer creates resources when they do not exist and updates them when they already exist. This makes repeated deployment requests safer during local testing.

### Stable selector labels

The Deployment, Service, PodDisruptionBudget, and NetworkPolicy use stable selector labels based on:

```text
app.kubernetes.io/name
```

Additional metadata labels such as `app.kubernetes.io/managed-by` are kept separate from selectors to avoid immutable selector update issues.

### Generated files are separated from examples

Runtime generated manifests are saved under:

```text
generated/
```

Examples live under:

```text
examples/
```

## Screenshots / Logs

Screenshots showing the API running, successful deployment response, created Kubernetes resources, rollout status, service verification, and generated manifest output are included in the `screenshots/` directory.

## Kubeconfig Resolution

The API loads Kubernetes configuration in this order:

1. `KUBECONFIG` environment variable
2. `~/.kube/config`
3. `/etc/rancher/k3s/k3s.yaml`
4. In-cluster ServiceAccount configuration

This allows the API to work locally with minikube, kind, K3s, Docker Desktop Kubernetes, or from inside a Kubernetes cluster.

## Assumptions

* The API is intended to run against a local Kubernetes cluster.
* The active kubeconfig context points to the target cluster.
* The sample deployment uses `nginx:latest` for easy verification.
* The generated Secret is a placeholder and should not be used for real credentials.
* Ingress requires an ingress controller to be installed.
* HPA requires metrics-server before live CPU metrics are available.
* NetworkPolicy enforcement depends on the cluster CNI.
* The API is intended as a technical assessment project, not a production deployment platform.

## Limitations

* The API does not currently implement authentication or authorization.
* Deployment history is not persisted in a database.
* There is no delete endpoint for removing generated resources.
* Secrets are placeholders only.
* The API supports a single-container Deployment.
* The API does not currently support custom health probes.
* The API does not currently support mounted volumes.
* The API does not currently support TLS configuration for Ingress.
* Apply behaviour uses explicit create/update calls rather than Kubernetes server-side apply.

## Future Improvements

* Add API authentication.
* Add a deployment status endpoint.
* Add a delete endpoint.
* Add support for readiness and liveness probes.
* Add support for custom Secret values.
* Add support for TLS-enabled Ingress.
* Add support for multiple containers.
* Add integration tests using a disposable kind or minikube cluster.
* Add fake Kubernetes client tests for create/update behaviour.
* Add deployment history persistence.
