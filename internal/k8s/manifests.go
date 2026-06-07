package k8s

import (
	"fmt"

	"deployment-api/internal/deploy"

	appsv1 "k8s.io/api/apps/v1"
	autoscalingv2 "k8s.io/api/autoscaling/v2"
	corev1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"
	policyv1 "k8s.io/api/policy/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
)

type ManifestSet struct {
	Namespace        *corev1.Namespace
	ServiceAccount   *corev1.ServiceAccount
	ConfigMap        *corev1.ConfigMap
	Secret           *corev1.Secret
	Deployment       *appsv1.Deployment
	Service          *corev1.Service
	Ingress          *networkingv1.Ingress
	HPA              *autoscalingv2.HorizontalPodAutoscaler
	PDB              *policyv1.PodDisruptionBudget
	NetworkPolicy    *networkingv1.NetworkPolicy
	Role             *rbacv1.Role
	RoleBinding      *rbacv1.RoleBinding
	GeneratedResource []string
}

func GenerateManifests(req deploy.DeployRequest) (*ManifestSet, error) {
	labels := appLabels(req.AppName)

	cpuQuantity, err := resource.ParseQuantity(req.Resources.CPU)
	if err != nil {
		return nil, fmt.Errorf("invalid resources.cpu value: %w", err)
	}

	memoryQuantity, err := resource.ParseQuantity(req.Resources.Memory)
	if err != nil {
		return nil, fmt.Errorf("invalid resources.memory value: %w", err)
	}

	serviceAccountName := fmt.Sprintf("%s-sa", req.AppName)
	configMapName := fmt.Sprintf("%s-config", req.AppName)
	secretName := fmt.Sprintf("%s-secret", req.AppName)
	roleName := fmt.Sprintf("%s-role", req.AppName)
	roleBindingName := fmt.Sprintf("%s-rolebinding", req.AppName)

	namespace := buildNamespace(req, labels)

	serviceAccount := buildServiceAccount(req, labels, serviceAccountName)

	configMap := buildConfigMap(req, labels, configMapName)

	secret := buildSecret(req, labels, secretName)

	deployment := buildDeployment(
		req,
		labels,
		serviceAccountName,
		configMapName,
		secretName,
		cpuQuantity,
		memoryQuantity,
	)

	service := buildService(req, labels)

	ingress := buildIngress(req, labels)

	hpa := buildHPA(req, labels)

	pdb := buildPDB(req, labels)

	networkPolicy := buildNetworkPolicy(req, labels)

	role := buildRole(req, labels, roleName)

	roleBinding := buildRoleBinding(req, labels, roleName, roleBindingName, serviceAccountName)

	return &ManifestSet{
		Namespace:      namespace,
		ServiceAccount: serviceAccount,
		ConfigMap:      configMap,
		Secret:         secret,
		Deployment:     deployment,
		Service:        service,
		Ingress:        ingress,
		HPA:            hpa,
		PDB:            pdb,
		NetworkPolicy:  networkPolicy,
		Role:           role,
		RoleBinding:    roleBinding,
		GeneratedResource: []string{
			"Namespace/" + req.Namespace,
			"ServiceAccount/" + serviceAccountName,
			"ConfigMap/" + configMapName,
			"Secret/" + secretName,
			"Deployment/" + req.AppName,
			"Service/" + req.AppName,
			"Ingress/" + req.AppName,
			"HorizontalPodAutoscaler/" + req.AppName,
			"PodDisruptionBudget/" + req.AppName,
			"NetworkPolicy/" + req.AppName,
			"Role/" + roleName,
			"RoleBinding/" + roleBindingName,
		},
	}, nil
}

func appLabels(appName string) map[string]string {
	return map[string]string{
		"app.kubernetes.io/name":       appName,
		"app.kubernetes.io/managed-by": "vibsl-deploy-api",
	}
}

func buildNamespace(req deploy.DeployRequest, labels map[string]string) *corev1.Namespace {
	return &corev1.Namespace{
		ObjectMeta: metav1.ObjectMeta{
			Name:   req.Namespace,
			Labels: labels,
		},
	}
}

func buildServiceAccount(req deploy.DeployRequest, labels map[string]string, name string) *corev1.ServiceAccount {
	return &corev1.ServiceAccount{
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: req.Namespace,
			Labels:    labels,
		},
	}
}

func buildConfigMap(req deploy.DeployRequest, labels map[string]string, name string) *corev1.ConfigMap {
	data := map[string]string{}

	for key, value := range req.Env {
		data[key] = value
	}

	return &corev1.ConfigMap{
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: req.Namespace,
			Labels:    labels,
		},
		Data: data,
	}
}

func buildSecret(req deploy.DeployRequest, labels map[string]string, name string) *corev1.Secret {
	return &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: req.Namespace,
			Labels:    labels,
		},
		Type: corev1.SecretTypeOpaque,
		StringData: map[string]string{
			"PLACEHOLDER_SECRET": "replace-me",
		},
	}
}

func buildDeployment(
	req deploy.DeployRequest,
	labels map[string]string,
	serviceAccountName string,
	configMapName string,
	secretName string,
	cpuQuantity resource.Quantity,
	memoryQuantity resource.Quantity,
) *appsv1.Deployment {
	return &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name:      req.AppName,
			Namespace: req.Namespace,
			Labels:    labels,
		},
		Spec: appsv1.DeploymentSpec{
			Replicas: int32Ptr(req.Replicas),
			Selector: &metav1.LabelSelector{
				MatchLabels: labels,
			},
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{
					Labels: labels,
				},
				Spec: corev1.PodSpec{
					ServiceAccountName: serviceAccountName,
					Containers: []corev1.Container{
						{
							Name:  req.AppName,
							Image: req.Image,
							Ports: []corev1.ContainerPort{
								{
									ContainerPort: req.ContainerPort,
								},
							},
							EnvFrom: []corev1.EnvFromSource{
								{
									ConfigMapRef: &corev1.ConfigMapEnvSource{
										LocalObjectReference: corev1.LocalObjectReference{
											Name: configMapName,
										},
									},
								},
								{
									SecretRef: &corev1.SecretEnvSource{
										LocalObjectReference: corev1.LocalObjectReference{
											Name: secretName,
										},
									},
								},
							},
							Resources: corev1.ResourceRequirements{
								Requests: corev1.ResourceList{
									corev1.ResourceCPU:    cpuQuantity,
									corev1.ResourceMemory: memoryQuantity,
								},
								Limits: corev1.ResourceList{
									corev1.ResourceCPU:    cpuQuantity,
									corev1.ResourceMemory: memoryQuantity,
								},
							},
						},
					},
				},
			},
		},
	}
}

func buildService(req deploy.DeployRequest, labels map[string]string) *corev1.Service {
	return &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name:      req.AppName,
			Namespace: req.Namespace,
			Labels:    labels,
		},
		Spec: corev1.ServiceSpec{
			Type: corev1.ServiceType(req.Service.Type),
			Selector: labels,
			Ports: []corev1.ServicePort{
				{
					Name:       "http",
					Port:       req.Service.Port,
					TargetPort: intstr.FromInt32(req.ContainerPort),
					Protocol:   corev1.ProtocolTCP,
				},
			},
		},
	}
}

func buildIngress(req deploy.DeployRequest, labels map[string]string) *networkingv1.Ingress {
	pathType := networkingv1.PathTypePrefix

	return &networkingv1.Ingress{
		ObjectMeta: metav1.ObjectMeta{
			Name:      req.AppName,
			Namespace: req.Namespace,
			Labels:    labels,
			Annotations: map[string]string{
				"nginx.ingress.kubernetes.io/rewrite-target": "/",
			},
		},
		Spec: networkingv1.IngressSpec{
			Rules: []networkingv1.IngressRule{
				{
					Host: req.Ingress.Host,
					IngressRuleValue: networkingv1.IngressRuleValue{
						HTTP: &networkingv1.HTTPIngressRuleValue{
							Paths: []networkingv1.HTTPIngressPath{
								{
									Path:     req.Ingress.Path,
									PathType: &pathType,
									Backend: networkingv1.IngressBackend{
										Service: &networkingv1.IngressServiceBackend{
											Name: req.AppName,
											Port: networkingv1.ServiceBackendPort{
												Number: req.Service.Port,
											},
										},
									},
								},
							},
						},
					},
				},
			},
		},
	}
}

func buildHPA(req deploy.DeployRequest, labels map[string]string) *autoscalingv2.HorizontalPodAutoscaler {
	return &autoscalingv2.HorizontalPodAutoscaler{
		ObjectMeta: metav1.ObjectMeta{
			Name:      req.AppName,
			Namespace: req.Namespace,
			Labels:    labels,
		},
		Spec: autoscalingv2.HorizontalPodAutoscalerSpec{
			ScaleTargetRef: autoscalingv2.CrossVersionObjectReference{
				APIVersion: "apps/v1",
				Kind:       "Deployment",
				Name:       req.AppName,
			},
			MinReplicas: int32Ptr(req.Autoscaling.MinReplicas),
			MaxReplicas: req.Autoscaling.MaxReplicas,
			Metrics: []autoscalingv2.MetricSpec{
				{
					Type: autoscalingv2.ResourceMetricSourceType,
					Resource: &autoscalingv2.ResourceMetricSource{
						Name: corev1.ResourceCPU,
						Target: autoscalingv2.MetricTarget{
							Type:               autoscalingv2.UtilizationMetricType,
							AverageUtilization: int32Ptr(req.Autoscaling.TargetCPUUtilizationPercentage),
						},
					},
				},
			},
		},
	}
}

func buildPDB(req deploy.DeployRequest, labels map[string]string) *policyv1.PodDisruptionBudget {
	return &policyv1.PodDisruptionBudget{
		ObjectMeta: metav1.ObjectMeta{
			Name:      req.AppName,
			Namespace: req.Namespace,
			Labels:    labels,
		},
		Spec: policyv1.PodDisruptionBudgetSpec{
			MinAvailable: intstrPtr(intstr.FromInt(1)),
			Selector: &metav1.LabelSelector{
				MatchLabels: labels,
			},
		},
	}
}

func buildNetworkPolicy(req deploy.DeployRequest, labels map[string]string) *networkingv1.NetworkPolicy {
	return &networkingv1.NetworkPolicy{
		ObjectMeta: metav1.ObjectMeta{
			Name:      req.AppName,
			Namespace: req.Namespace,
			Labels:    labels,
		},
		Spec: networkingv1.NetworkPolicySpec{
			PodSelector: metav1.LabelSelector{
				MatchLabels: labels,
			},
			PolicyTypes: []networkingv1.PolicyType{
				networkingv1.PolicyTypeIngress,
				networkingv1.PolicyTypeEgress,
			},
			Ingress: []networkingv1.NetworkPolicyIngressRule{
				{
					Ports: []networkingv1.NetworkPolicyPort{
						{
							Protocol: protocolPtr(corev1.ProtocolTCP),
							Port:     intstrPtr(intstr.FromInt32(req.ContainerPort)),
						},
					},
				},
			},
			Egress: []networkingv1.NetworkPolicyEgressRule{
				{},
			},
		},
	}
}

func buildRole(req deploy.DeployRequest, labels map[string]string, name string) *rbacv1.Role {
	return &rbacv1.Role{
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: req.Namespace,
			Labels:    labels,
		},
		Rules: []rbacv1.PolicyRule{
			{
				APIGroups: []string{""},
				Resources: []string{
					"configmaps",
					"secrets",
					"services",
					"pods",
				},
				Verbs: []string{
					"get",
					"list",
					"watch",
				},
			},
		},
	}
}

func buildRoleBinding(
	req deploy.DeployRequest,
	labels map[string]string,
	roleName string,
	roleBindingName string,
	serviceAccountName string,
) *rbacv1.RoleBinding {
	return &rbacv1.RoleBinding{
		ObjectMeta: metav1.ObjectMeta{
			Name:      roleBindingName,
			Namespace: req.Namespace,
			Labels:    labels,
		},
		Subjects: []rbacv1.Subject{
			{
				Kind:      "ServiceAccount",
				Name:      serviceAccountName,
				Namespace: req.Namespace,
			},
		},
		RoleRef: rbacv1.RoleRef{
			APIGroup: rbacv1.GroupName,
			Kind:     "Role",
			Name:     roleName,
		},
	}
}

func int32Ptr(value int32) *int32 {
	return &value
}

func intstrPtr(value intstr.IntOrString) *intstr.IntOrString {
	return &value
}

func protocolPtr(value corev1.Protocol) *corev1.Protocol {
	return &value
}