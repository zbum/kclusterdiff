package compare

import (
	"context"
	"fmt"
	"sort"

	appsv1 "k8s.io/api/apps/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

// DeploymentInfo represents deployment information for comparison
type DeploymentInfo struct {
	Name              string
	Namespace         string
	DesiredReplicas   int32
	ReadyReplicas     int32
	AvailableReplicas int32
	Age               string
	Image             string
	Strategy          string
}

// compareDeployments compares deployments between two clusters
func compareDeployments(client1, client2 *kubernetes.Clientset, config *Config) error {
	fmt.Println("Comparing Deployments...")

	// Get deployments from both clusters
	deployments1, err := getDeployments(client1, config.Namespace)
	if err != nil {
		return fmt.Errorf("failed to get deployments from cluster 1: %w", err)
	}

	deployments2, err := getDeployments(client2, config.Namespace)
	if err != nil {
		return fmt.Errorf("failed to get deployments from cluster 2: %w", err)
	}

	// Compare and display results
	displayDeploymentComparison(deployments1, deployments2)

	return nil
}

// getDeployments retrieves deployments from a cluster
func getDeployments(client *kubernetes.Clientset, namespace string) ([]DeploymentInfo, error) {
	var deployments []DeploymentInfo

	// Get deployments from specific namespace or all namespaces
	if namespace != "" {
		deploymentList, err := client.AppsV1().Deployments(namespace).List(context.TODO(), metav1.ListOptions{})
		if err != nil {
			return nil, err
		}
		deployments = convertDeploymentsToInfo(deploymentList.Items)
	} else {
		deploymentList, err := client.AppsV1().Deployments("").List(context.TODO(), metav1.ListOptions{})
		if err != nil {
			return nil, err
		}
		deployments = convertDeploymentsToInfo(deploymentList.Items)
	}

	// Sort deployments by namespace and name
	sort.Slice(deployments, func(i, j int) bool {
		if deployments[i].Namespace == deployments[j].Namespace {
			return deployments[i].Name < deployments[j].Name
		}
		return deployments[i].Namespace < deployments[j].Namespace
	})

	return deployments, nil
}

// convertDeploymentsToInfo converts deployment objects to DeploymentInfo
func convertDeploymentsToInfo(deployments []appsv1.Deployment) []DeploymentInfo {
	var deploymentInfos []DeploymentInfo

	for _, deployment := range deployments {
		// Get primary container image
		image := ""
		if len(deployment.Spec.Template.Spec.Containers) > 0 {
			image = deployment.Spec.Template.Spec.Containers[0].Image
		}

		// Get strategy type
		strategy := "RollingUpdate"
		if deployment.Spec.Strategy.Type != "" {
			strategy = string(deployment.Spec.Strategy.Type)
		}

		deploymentInfo := DeploymentInfo{
			Name:              deployment.Name,
			Namespace:         deployment.Namespace,
			DesiredReplicas:   *deployment.Spec.Replicas,
			ReadyReplicas:     deployment.Status.ReadyReplicas,
			AvailableReplicas: deployment.Status.AvailableReplicas,
			Age:               getAge(deployment.CreationTimestamp.Time),
			Image:             image,
			Strategy:          strategy,
		}

		deploymentInfos = append(deploymentInfos, deploymentInfo)
	}

	return deploymentInfos
}

// displayDeploymentComparison displays the comparison results for deployments
func displayDeploymentComparison(deployments1, deployments2 []DeploymentInfo) {
	fmt.Printf("\n=== Deployment Comparison Results ===\n")
	fmt.Printf("Cluster 1: %d deployments\n", len(deployments1))
	fmt.Printf("Cluster 2: %d deployments\n", len(deployments2))

	// Create maps for easier comparison
	deploymentMap1 := make(map[string]DeploymentInfo)
	deploymentMap2 := make(map[string]DeploymentInfo)

	for _, deployment := range deployments1 {
		key := fmt.Sprintf("%s/%s", deployment.Namespace, deployment.Name)
		deploymentMap1[key] = deployment
	}

	for _, deployment := range deployments2 {
		key := fmt.Sprintf("%s/%s", deployment.Namespace, deployment.Name)
		deploymentMap2[key] = deployment
	}

	// Find differences
	var onlyInCluster1 []DeploymentInfo
	var onlyInCluster2 []DeploymentInfo
	var different []struct {
		Key  string
		Dep1 DeploymentInfo
		Dep2 DeploymentInfo
	}

	// Check deployments only in cluster 1
	for key, dep1 := range deploymentMap1 {
		if dep2, exists := deploymentMap2[key]; !exists {
			onlyInCluster1 = append(onlyInCluster1, dep1)
		} else {
			// Check if deployments are different
			if dep1.DesiredReplicas != dep2.DesiredReplicas ||
				dep1.ReadyReplicas != dep2.ReadyReplicas ||
				dep1.Image != dep2.Image ||
				dep1.Strategy != dep2.Strategy {
				different = append(different, struct {
					Key  string
					Dep1 DeploymentInfo
					Dep2 DeploymentInfo
				}{key, dep1, dep2})
			}
		}
	}

	// Check deployments only in cluster 2
	for key, dep2 := range deploymentMap2 {
		if _, exists := deploymentMap1[key]; !exists {
			onlyInCluster2 = append(onlyInCluster2, dep2)
		}
	}

	// Display results
	if len(onlyInCluster1) > 0 {
		fmt.Printf("\n--- Deployments only in Cluster 1 ---\n")
		for _, deployment := range onlyInCluster1 {
			fmt.Printf("  %s/%s (Replicas: %d/%d, Image: %s)\n",
				deployment.Namespace, deployment.Name,
				deployment.ReadyReplicas, deployment.DesiredReplicas,
				deployment.Image)
		}
	}

	if len(onlyInCluster2) > 0 {
		fmt.Printf("\n--- Deployments only in Cluster 2 ---\n")
		for _, deployment := range onlyInCluster2 {
			fmt.Printf("  %s/%s (Replicas: %d/%d, Image: %s)\n",
				deployment.Namespace, deployment.Name,
				deployment.ReadyReplicas, deployment.DesiredReplicas,
				deployment.Image)
		}
	}

	if len(different) > 0 {
		fmt.Printf("\n--- Deployments with differences ---\n")
		for _, diff := range different {
			fmt.Printf("  %s:\n", diff.Key)
			fmt.Printf("    Cluster 1: Replicas=%d/%d, Image=%s, Strategy=%s\n",
				diff.Dep1.ReadyReplicas, diff.Dep1.DesiredReplicas, diff.Dep1.Image, diff.Dep1.Strategy)
			fmt.Printf("    Cluster 2: Replicas=%d/%d, Image=%s, Strategy=%s\n",
				diff.Dep2.ReadyReplicas, diff.Dep2.DesiredReplicas, diff.Dep2.Image, diff.Dep2.Strategy)
		}
	}

	if len(onlyInCluster1) == 0 && len(onlyInCluster2) == 0 && len(different) == 0 {
		fmt.Printf("\n✅ All deployments are identical between clusters\n")
	}
}
