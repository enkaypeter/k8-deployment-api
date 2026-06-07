package k8s

import (
	"context"
	"fmt"

	appsv1 "k8s.io/api/apps/v1"
	autoscalingv2 "k8s.io/api/autoscaling/v2"
	corev1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"
	policyv1 "k8s.io/api/policy/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

func ApplyManifests(ctx context.Context, clientset *kubernetes.Clientset, manifests *ManifestSet) error {
	if err := applyNamespace(ctx, clientset, manifests.Namespace); err != nil {
		return err
	}

	if err := applyServiceAccount(ctx, clientset, manifests.ServiceAccount); err != nil {
		return err
	}

	if err := applyConfigMap(ctx, clientset, manifests.ConfigMap); err != nil {
		return err
	}

	if err := applySecret(ctx, clientset, manifests.Secret); err != nil {
		return err
	}

	if err := applyRole(ctx, clientset, manifests.Role); err != nil {
		return err
	}

	if err := applyRoleBinding(ctx, clientset, manifests.RoleBinding); err != nil {
		return err
	}

	if err := applyDeployment(ctx, clientset, manifests.Deployment); err != nil {
		return err
	}

	if err := applyService(ctx, clientset, manifests.Service); err != nil {
		return err
	}

	if err := applyIngress(ctx, clientset, manifests.Ingress); err != nil {
		return err
	}

	if err := applyHPA(ctx, clientset, manifests.HPA); err != nil {
		return err
	}

	if err := applyPDB(ctx, clientset, manifests.PDB); err != nil {
		return err
	}

	if err := applyNetworkPolicy(ctx, clientset, manifests.NetworkPolicy); err != nil {
		return err
	}

	return nil
}

func applyNamespace(ctx context.Context, clientset *kubernetes.Clientset, namespace *corev1.Namespace) error {
	existing, err := clientset.CoreV1().Namespaces().Get(ctx, namespace.Name, metav1.GetOptions{})
	if apierrors.IsNotFound(err) {
		_, createErr := clientset.CoreV1().Namespaces().Create(ctx, namespace, metav1.CreateOptions{})
		if createErr != nil {
			return fmt.Errorf("failed to create namespace %s: %w", namespace.Name, createErr)
		}

		return nil
	}

	if err != nil {
		return fmt.Errorf("failed to get namespace %s: %w", namespace.Name, err)
	}

	namespace.ResourceVersion = existing.ResourceVersion

	_, err = clientset.CoreV1().Namespaces().Update(ctx, namespace, metav1.UpdateOptions{})
	if err != nil {
		return fmt.Errorf("failed to update namespace %s: %w", namespace.Name, err)
	}

	return nil
}

func applyServiceAccount(ctx context.Context, clientset *kubernetes.Clientset, serviceAccount *corev1.ServiceAccount) error {
	existing, err := clientset.CoreV1().ServiceAccounts(serviceAccount.Namespace).Get(ctx, serviceAccount.Name, metav1.GetOptions{})
	if apierrors.IsNotFound(err) {
		_, createErr := clientset.CoreV1().ServiceAccounts(serviceAccount.Namespace).Create(ctx, serviceAccount, metav1.CreateOptions{})
		if createErr != nil {
			return fmt.Errorf("failed to create serviceaccount %s/%s: %w", serviceAccount.Namespace, serviceAccount.Name, createErr)
		}

		return nil
	}

	if err != nil {
		return fmt.Errorf("failed to get serviceaccount %s/%s: %w", serviceAccount.Namespace, serviceAccount.Name, err)
	}

	serviceAccount.ResourceVersion = existing.ResourceVersion

	_, err = clientset.CoreV1().ServiceAccounts(serviceAccount.Namespace).Update(ctx, serviceAccount, metav1.UpdateOptions{})
	if err != nil {
		return fmt.Errorf("failed to update serviceaccount %s/%s: %w", serviceAccount.Namespace, serviceAccount.Name, err)
	}

	return nil
}

func applyConfigMap(ctx context.Context, clientset *kubernetes.Clientset, configMap *corev1.ConfigMap) error {
	existing, err := clientset.CoreV1().ConfigMaps(configMap.Namespace).Get(ctx, configMap.Name, metav1.GetOptions{})
	if apierrors.IsNotFound(err) {
		_, createErr := clientset.CoreV1().ConfigMaps(configMap.Namespace).Create(ctx, configMap, metav1.CreateOptions{})
		if createErr != nil {
			return fmt.Errorf("failed to create configmap %s/%s: %w", configMap.Namespace, configMap.Name, createErr)
		}

		return nil
	}

	if err != nil {
		return fmt.Errorf("failed to get configmap %s/%s: %w", configMap.Namespace, configMap.Name, err)
	}

	configMap.ResourceVersion = existing.ResourceVersion

	_, err = clientset.CoreV1().ConfigMaps(configMap.Namespace).Update(ctx, configMap, metav1.UpdateOptions{})
	if err != nil {
		return fmt.Errorf("failed to update configmap %s/%s: %w", configMap.Namespace, configMap.Name, err)
	}

	return nil
}

func applySecret(ctx context.Context, clientset *kubernetes.Clientset, secret *corev1.Secret) error {
	existing, err := clientset.CoreV1().Secrets(secret.Namespace).Get(ctx, secret.Name, metav1.GetOptions{})
	if apierrors.IsNotFound(err) {
		_, createErr := clientset.CoreV1().Secrets(secret.Namespace).Create(ctx, secret, metav1.CreateOptions{})
		if createErr != nil {
			return fmt.Errorf("failed to create secret %s/%s: %w", secret.Namespace, secret.Name, createErr)
		}

		return nil
	}

	if err != nil {
		return fmt.Errorf("failed to get secret %s/%s: %w", secret.Namespace, secret.Name, err)
	}

	secret.ResourceVersion = existing.ResourceVersion

	_, err = clientset.CoreV1().Secrets(secret.Namespace).Update(ctx, secret, metav1.UpdateOptions{})
	if err != nil {
		return fmt.Errorf("failed to update secret %s/%s: %w", secret.Namespace, secret.Name, err)
	}

	return nil
}

func applyDeployment(ctx context.Context, clientset *kubernetes.Clientset, deployment *appsv1.Deployment) error {
	existing, err := clientset.AppsV1().Deployments(deployment.Namespace).Get(ctx, deployment.Name, metav1.GetOptions{})
	if apierrors.IsNotFound(err) {
		_, createErr := clientset.AppsV1().Deployments(deployment.Namespace).Create(ctx, deployment, metav1.CreateOptions{})
		if createErr != nil {
			return fmt.Errorf("failed to create deployment %s/%s: %w", deployment.Namespace, deployment.Name, createErr)
		}

		return nil
	}

	if err != nil {
		return fmt.Errorf("failed to get deployment %s/%s: %w", deployment.Namespace, deployment.Name, err)
	}

	deployment.ResourceVersion = existing.ResourceVersion

	_, err = clientset.AppsV1().Deployments(deployment.Namespace).Update(ctx, deployment, metav1.UpdateOptions{})
	if err != nil {
		return fmt.Errorf("failed to update deployment %s/%s: %w", deployment.Namespace, deployment.Name, err)
	}

	return nil
}

func applyService(ctx context.Context, clientset *kubernetes.Clientset, service *corev1.Service) error {
	existing, err := clientset.CoreV1().Services(service.Namespace).Get(ctx, service.Name, metav1.GetOptions{})
	if apierrors.IsNotFound(err) {
		_, createErr := clientset.CoreV1().Services(service.Namespace).Create(ctx, service, metav1.CreateOptions{})
		if createErr != nil {
			return fmt.Errorf("failed to create service %s/%s: %w", service.Namespace, service.Name, createErr)
		}

		return nil
	}

	if err != nil {
		return fmt.Errorf("failed to get service %s/%s: %w", service.Namespace, service.Name, err)
	}

	service.ResourceVersion = existing.ResourceVersion
	service.Spec.ClusterIP = existing.Spec.ClusterIP
	service.Spec.ClusterIPs = existing.Spec.ClusterIPs
	service.Spec.IPFamilies = existing.Spec.IPFamilies
	service.Spec.IPFamilyPolicy = existing.Spec.IPFamilyPolicy

	_, err = clientset.CoreV1().Services(service.Namespace).Update(ctx, service, metav1.UpdateOptions{})
	if err != nil {
		return fmt.Errorf("failed to update service %s/%s: %w", service.Namespace, service.Name, err)
	}

	return nil
}

func applyIngress(ctx context.Context, clientset *kubernetes.Clientset, ingress *networkingv1.Ingress) error {
	existing, err := clientset.NetworkingV1().Ingresses(ingress.Namespace).Get(ctx, ingress.Name, metav1.GetOptions{})
	if apierrors.IsNotFound(err) {
		_, createErr := clientset.NetworkingV1().Ingresses(ingress.Namespace).Create(ctx, ingress, metav1.CreateOptions{})
		if createErr != nil {
			return fmt.Errorf("failed to create ingress %s/%s: %w", ingress.Namespace, ingress.Name, createErr)
		}

		return nil
	}

	if err != nil {
		return fmt.Errorf("failed to get ingress %s/%s: %w", ingress.Namespace, ingress.Name, err)
	}

	ingress.ResourceVersion = existing.ResourceVersion

	_, err = clientset.NetworkingV1().Ingresses(ingress.Namespace).Update(ctx, ingress, metav1.UpdateOptions{})
	if err != nil {
		return fmt.Errorf("failed to update ingress %s/%s: %w", ingress.Namespace, ingress.Name, err)
	}

	return nil
}

func applyHPA(ctx context.Context, clientset *kubernetes.Clientset, hpa *autoscalingv2.HorizontalPodAutoscaler) error {
	existing, err := clientset.AutoscalingV2().HorizontalPodAutoscalers(hpa.Namespace).Get(ctx, hpa.Name, metav1.GetOptions{})
	if apierrors.IsNotFound(err) {
		_, createErr := clientset.AutoscalingV2().HorizontalPodAutoscalers(hpa.Namespace).Create(ctx, hpa, metav1.CreateOptions{})
		if createErr != nil {
			return fmt.Errorf("failed to create hpa %s/%s: %w", hpa.Namespace, hpa.Name, createErr)
		}

		return nil
	}

	if err != nil {
		return fmt.Errorf("failed to get hpa %s/%s: %w", hpa.Namespace, hpa.Name, err)
	}

	hpa.ResourceVersion = existing.ResourceVersion

	_, err = clientset.AutoscalingV2().HorizontalPodAutoscalers(hpa.Namespace).Update(ctx, hpa, metav1.UpdateOptions{})
	if err != nil {
		return fmt.Errorf("failed to update hpa %s/%s: %w", hpa.Namespace, hpa.Name, err)
	}

	return nil
}

func applyPDB(ctx context.Context, clientset *kubernetes.Clientset, pdb *policyv1.PodDisruptionBudget) error {
	existing, err := clientset.PolicyV1().PodDisruptionBudgets(pdb.Namespace).Get(ctx, pdb.Name, metav1.GetOptions{})
	if apierrors.IsNotFound(err) {
		_, createErr := clientset.PolicyV1().PodDisruptionBudgets(pdb.Namespace).Create(ctx, pdb, metav1.CreateOptions{})
		if createErr != nil {
			return fmt.Errorf("failed to create pdb %s/%s: %w", pdb.Namespace, pdb.Name, createErr)
		}

		return nil
	}

	if err != nil {
		return fmt.Errorf("failed to get pdb %s/%s: %w", pdb.Namespace, pdb.Name, err)
	}

	pdb.ResourceVersion = existing.ResourceVersion

	_, err = clientset.PolicyV1().PodDisruptionBudgets(pdb.Namespace).Update(ctx, pdb, metav1.UpdateOptions{})
	if err != nil {
		return fmt.Errorf("failed to update pdb %s/%s: %w", pdb.Namespace, pdb.Name, err)
	}

	return nil
}

func applyNetworkPolicy(ctx context.Context, clientset *kubernetes.Clientset, networkPolicy *networkingv1.NetworkPolicy) error {
	existing, err := clientset.NetworkingV1().NetworkPolicies(networkPolicy.Namespace).Get(ctx, networkPolicy.Name, metav1.GetOptions{})
	if apierrors.IsNotFound(err) {
		_, createErr := clientset.NetworkingV1().NetworkPolicies(networkPolicy.Namespace).Create(ctx, networkPolicy, metav1.CreateOptions{})
		if createErr != nil {
			return fmt.Errorf("failed to create networkpolicy %s/%s: %w", networkPolicy.Namespace, networkPolicy.Name, createErr)
		}

		return nil
	}

	if err != nil {
		return fmt.Errorf("failed to get networkpolicy %s/%s: %w", networkPolicy.Namespace, networkPolicy.Name, err)
	}

	networkPolicy.ResourceVersion = existing.ResourceVersion

	_, err = clientset.NetworkingV1().NetworkPolicies(networkPolicy.Namespace).Update(ctx, networkPolicy, metav1.UpdateOptions{})
	if err != nil {
		return fmt.Errorf("failed to update networkpolicy %s/%s: %w", networkPolicy.Namespace, networkPolicy.Name, err)
	}

	return nil
}

func applyRole(ctx context.Context, clientset *kubernetes.Clientset, role *rbacv1.Role) error {
	existing, err := clientset.RbacV1().Roles(role.Namespace).Get(ctx, role.Name, metav1.GetOptions{})
	if apierrors.IsNotFound(err) {
		_, createErr := clientset.RbacV1().Roles(role.Namespace).Create(ctx, role, metav1.CreateOptions{})
		if createErr != nil {
			return fmt.Errorf("failed to create role %s/%s: %w", role.Namespace, role.Name, createErr)
		}

		return nil
	}

	if err != nil {
		return fmt.Errorf("failed to get role %s/%s: %w", role.Namespace, role.Name, err)
	}

	role.ResourceVersion = existing.ResourceVersion

	_, err = clientset.RbacV1().Roles(role.Namespace).Update(ctx, role, metav1.UpdateOptions{})
	if err != nil {
		return fmt.Errorf("failed to update role %s/%s: %w", role.Namespace, role.Name, err)
	}

	return nil
}

func applyRoleBinding(ctx context.Context, clientset *kubernetes.Clientset, roleBinding *rbacv1.RoleBinding) error {
	existing, err := clientset.RbacV1().RoleBindings(roleBinding.Namespace).Get(ctx, roleBinding.Name, metav1.GetOptions{})
	if apierrors.IsNotFound(err) {
		_, createErr := clientset.RbacV1().RoleBindings(roleBinding.Namespace).Create(ctx, roleBinding, metav1.CreateOptions{})
		if createErr != nil {
			return fmt.Errorf("failed to create rolebinding %s/%s: %w", roleBinding.Namespace, roleBinding.Name, createErr)
		}

		return nil
	}

	if err != nil {
		return fmt.Errorf("failed to get rolebinding %s/%s: %w", roleBinding.Namespace, roleBinding.Name, err)
	}

	roleBinding.ResourceVersion = existing.ResourceVersion

	_, err = clientset.RbacV1().RoleBindings(roleBinding.Namespace).Update(ctx, roleBinding, metav1.UpdateOptions{})
	if err != nil {
		return fmt.Errorf("failed to update rolebinding %s/%s: %w", roleBinding.Namespace, roleBinding.Name, err)
	}

	return nil
}
