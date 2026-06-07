package k8s

import (
	"fmt"
	"os"
	"path/filepath"

	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

func NewClientSet() (*kubernetes.Clientset, error) {
	config, err := loadKubeConfig()
	if err != nil {
		return nil, err
	}

	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create kubernetes clientset: %w", err)
	}

	return clientset, nil
}

func loadKubeConfig() (*rest.Config, error) {
	kubeconfigPaths := []string{}

	if envPath := os.Getenv("KUBECONFIG"); envPath != "" {
		kubeconfigPaths = append(kubeconfigPaths, envPath)
	}

	if homeDir, err := os.UserHomeDir(); err == nil {
		kubeconfigPaths = append(kubeconfigPaths, filepath.Join(homeDir, ".kube", "config"))
	}

	kubeconfigPaths = append(kubeconfigPaths, "/etc/rancher/k3s/k3s.yaml")

	for _, path := range kubeconfigPaths {
		if fileExists(path) {
			config, err := clientcmd.BuildConfigFromFlags("", path)
			if err != nil {
				return nil, fmt.Errorf("failed to load kubeconfig from %s: %w", path, err)
			}

			return config, nil
		}
	}

	config, err := rest.InClusterConfig()
	if err != nil {
		return nil, fmt.Errorf("failed to load kubeconfig or in-cluster config: %w", err)
	}

	return config, nil
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}

	return !info.IsDir()
}
