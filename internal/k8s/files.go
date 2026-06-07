package k8s

import (
	"fmt"
	"os"
	"path/filepath"
)

func SaveManifestYAML(baseDir string, namespace string, appName string, content string) (string, error) {
	if baseDir == "" {
		baseDir = "generated"
	}

	dir := filepath.Join(baseDir, namespace)

	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", fmt.Errorf("failed to create manifest output directory: %w", err)
	}

	filePath := filepath.Join(dir, appName+".yaml")

	if err := os.WriteFile(filePath, []byte(content), 0644); err != nil {
		return "", fmt.Errorf("failed to write generated manifest file: %w", err)
	}

	return filePath, nil
}