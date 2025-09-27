package compare

import (
	"fmt"
	"os"
	"path/filepath"

	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
)

// RunComparison executes the comparison based on resource type and config
func RunComparison(resourceType string, config *Config) error {
	// Create clients for both clusters
	client1, err := createKubernetesClient(config.Kubeconfig1, config.Context1)
	if err != nil {
		return fmt.Errorf("failed to create client for cluster 1: %w", err)
	}

	client2, err := createKubernetesClient(config.Kubeconfig2, config.Context2)
	if err != nil {
		return fmt.Errorf("failed to create client for cluster 2: %w", err)
	}

	// Execute comparison based on resource type
	switch resourceType {
	case string(ResourceTypePods):
		return comparePods(client1, client2, config)
	case string(ResourceTypeIngresses):
		return compareIngresses(client1, client2, config)
	case string(ResourceTypeDeployments):
		return compareDeployments(client1, client2, config)
	case string(ResourceTypeCronJobs):
		return compareCronJobs(client1, client2, config)
	case string(ResourceTypeServices):
		return compareServices(client1, client2, config)
	case string(ResourceTypeAll):
		return compareAll(client1, client2, config)
	default:
		return fmt.Errorf("unsupported resource type: %s", resourceType)
	}
}

// createKubernetesClient creates a Kubernetes client from kubeconfig
func createKubernetesClient(kubeconfigPath, context string) (*kubernetes.Clientset, error) {
	// If kubeconfig path is not provided, use default location
	if kubeconfigPath == "" {
		kubeconfigPath = filepath.Join(os.Getenv("HOME"), ".kube", "config")
	}

	// Build config from kubeconfig file
	config, err := clientcmd.BuildConfigFromFlags("", kubeconfigPath)
	if err != nil {
		return nil, err
	}

	// Override context if specified
	if context != "" {
		config, err = clientcmd.NewNonInteractiveDeferredLoadingClientConfig(
			&clientcmd.ClientConfigLoadingRules{ExplicitPath: kubeconfigPath},
			&clientcmd.ConfigOverrides{CurrentContext: context},
		).ClientConfig()
		if err != nil {
			return nil, err
		}
	}

	// Create the clientset
	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		return nil, err
	}

	return clientset, nil
}
