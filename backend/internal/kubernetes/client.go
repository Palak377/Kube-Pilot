
package kubernetes

import (
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
)

// NewClient creates a connection to the Kubernetes cluster.
func NewClient() (*kubernetes.Clientset, error) {

	// Load the Kubernetes configuration from the default kubeconfig.
	config, err := clientcmd.BuildConfigFromFlags("", "")
	if err != nil {
		return nil, err
	}

	// Create a Kubernetes client using that configuration.
	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		return nil, err
	}

	return clientset, nil
}
