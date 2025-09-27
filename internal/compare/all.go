package compare

import (
	"fmt"
	"strings"

	"k8s.io/client-go/kubernetes"
)

// compareAll compares all supported resource types between two clusters
func compareAll(client1, client2 *kubernetes.Clientset, config *Config) error {
	fmt.Println("Comparing all resources between clusters...")

	// Compare each resource type
	resourceTypes := []string{
		string(ResourceTypePods),
		string(ResourceTypeDeployments),
		string(ResourceTypeIngresses),
		string(ResourceTypeCronJobs),
		string(ResourceTypeServices),
	}

	for _, resourceType := range resourceTypes {
		fmt.Printf("\n%s\n", strings.Repeat("=", 50))
		err := RunComparison(resourceType, config)
		if err != nil {
			fmt.Printf("Error comparing %s: %v\n", resourceType, err)
			// Continue with other resource types even if one fails
		}
	}

	fmt.Printf("\n%s\n", strings.Repeat("=", 50))
	fmt.Println("All resource comparison completed!")

	return nil
}
