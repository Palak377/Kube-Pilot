package kubernetes

import (
	"fmt"
	"os"

	k8s "k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

// NewClient supports both in-cluster Kubernetes and local development.
func NewClient() (*k8s.Clientset, error) {
	var config *rest.Config
	var err error

	// First try in-cluster credentials.
	config, err = rest.InClusterConfig()

	// Fall back to kubeconfig for local development.
	if err != nil {
		kubeconfig := os.Getenv("KUBECONFIG")
		if kubeconfig == "" {
			config, err = clientcmd.BuildConfigFromFlags(
				"",
				clientcmd.RecommendedHomeFile,
			)
		} else {
			config, err = clientcmd.BuildConfigFromFlags("", kubeconfig)
		}
	}

	if err != nil {
		return nil, fmt.Errorf("failed to load Kubernetes configuration: %w", err)
	}

	clientset, err := k8s.NewForConfig(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create Kubernetes client: %w", err)
	}

	return clientset, nil
}
