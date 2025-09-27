package compare

import (
	"context"
	"fmt"
	"sort"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

// PodInfo represents pod information for comparison
type PodInfo struct {
	Name      string
	Namespace string
	Status    string
	Ready     string
	Age       string
	Image     string
	Node      string
}

// comparePods compares pods between two clusters
func comparePods(client1, client2 *kubernetes.Clientset, config *Config) error {
	fmt.Println("Comparing Pods...")

	// Get pods from both clusters
	pods1, err := getPods(client1, config.Namespace)
	if err != nil {
		return fmt.Errorf("failed to get pods from cluster 1: %w", err)
	}

	pods2, err := getPods(client2, config.Namespace)
	if err != nil {
		return fmt.Errorf("failed to get pods from cluster 2: %w", err)
	}

	// Compare and display results
	displayPodComparison(pods1, pods2)

	return nil
}

// getPods retrieves pods from a cluster
func getPods(client *kubernetes.Clientset, namespace string) ([]PodInfo, error) {
	var pods []PodInfo

	// Get pods from specific namespace or all namespaces
	if namespace != "" {
		podList, err := client.CoreV1().Pods(namespace).List(context.TODO(), metav1.ListOptions{})
		if err != nil {
			return nil, err
		}
		pods = convertPodsToInfo(podList.Items)
	} else {
		podList, err := client.CoreV1().Pods("").List(context.TODO(), metav1.ListOptions{})
		if err != nil {
			return nil, err
		}
		pods = convertPodsToInfo(podList.Items)
	}

	// Sort pods by namespace and name
	sort.Slice(pods, func(i, j int) bool {
		if pods[i].Namespace == pods[j].Namespace {
			return pods[i].Name < pods[j].Name
		}
		return pods[i].Namespace < pods[j].Namespace
	})

	return pods, nil
}

// convertPodsToInfo converts pod objects to PodInfo
func convertPodsToInfo(pods []corev1.Pod) []PodInfo {
	var podInfos []PodInfo

	for _, pod := range pods {
		// Calculate ready status
		readyCount := 0
		totalCount := len(pod.Spec.Containers)
		for _, condition := range pod.Status.Conditions {
			if condition.Type == corev1.PodReady && condition.Status == corev1.ConditionTrue {
				readyCount++
			}
		}
		readyStatus := fmt.Sprintf("%d/%d", readyCount, totalCount)

		// Get primary container image
		image := ""
		if len(pod.Spec.Containers) > 0 {
			image = pod.Spec.Containers[0].Image
		}

		podInfo := PodInfo{
			Name:      pod.Name,
			Namespace: pod.Namespace,
			Status:    string(pod.Status.Phase),
			Ready:     readyStatus,
			Age:       getAge(pod.CreationTimestamp.Time),
			Image:     image,
			Node:      pod.Spec.NodeName,
		}

		podInfos = append(podInfos, podInfo)
	}

	return podInfos
}

// displayPodComparison displays the comparison results for pods
func displayPodComparison(pods1, pods2 []PodInfo) {
	fmt.Printf("\n=== Pod Comparison Results ===\n")
	fmt.Printf("Cluster 1: %d pods\n", len(pods1))
	fmt.Printf("Cluster 2: %d pods\n", len(pods2))

	// Create maps for easier comparison
	podMap1 := make(map[string]PodInfo)
	podMap2 := make(map[string]PodInfo)

	for _, pod := range pods1 {
		key := fmt.Sprintf("%s/%s", pod.Namespace, pod.Name)
		podMap1[key] = pod
	}

	for _, pod := range pods2 {
		key := fmt.Sprintf("%s/%s", pod.Namespace, pod.Name)
		podMap2[key] = pod
	}

	// Find differences
	var onlyInCluster1 []PodInfo
	var onlyInCluster2 []PodInfo
	var different []struct {
		Key  string
		Pod1 PodInfo
		Pod2 PodInfo
	}

	// Check pods only in cluster 1
	for key, pod1 := range podMap1 {
		if pod2, exists := podMap2[key]; !exists {
			onlyInCluster1 = append(onlyInCluster1, pod1)
		} else {
			// Check if pods are different
			if pod1.Status != pod2.Status || pod1.Ready != pod2.Ready || pod1.Image != pod2.Image {
				different = append(different, struct {
					Key  string
					Pod1 PodInfo
					Pod2 PodInfo
				}{key, pod1, pod2})
			}
		}
	}

	// Check pods only in cluster 2
	for key, pod2 := range podMap2 {
		if _, exists := podMap1[key]; !exists {
			onlyInCluster2 = append(onlyInCluster2, pod2)
		}
	}

	// Display results
	if len(onlyInCluster1) > 0 {
		fmt.Printf("\n--- Pods only in Cluster 1 ---\n")
		for _, pod := range onlyInCluster1 {
			fmt.Printf("  %s/%s (Status: %s, Ready: %s)\n", pod.Namespace, pod.Name, pod.Status, pod.Ready)
		}
	}

	if len(onlyInCluster2) > 0 {
		fmt.Printf("\n--- Pods only in Cluster 2 ---\n")
		for _, pod := range onlyInCluster2 {
			fmt.Printf("  %s/%s (Status: %s, Ready: %s)\n", pod.Namespace, pod.Name, pod.Status, pod.Ready)
		}
	}

	if len(different) > 0 {
		fmt.Printf("\n--- Pods with differences ---\n")
		for _, diff := range different {
			fmt.Printf("  %s:\n", diff.Key)
			fmt.Printf("    Cluster 1: Status=%s, Ready=%s, Image=%s\n", diff.Pod1.Status, diff.Pod1.Ready, diff.Pod1.Image)
			fmt.Printf("    Cluster 2: Status=%s, Ready=%s, Image=%s\n", diff.Pod2.Status, diff.Pod2.Ready, diff.Pod2.Image)
		}
	}

	if len(onlyInCluster1) == 0 && len(onlyInCluster2) == 0 && len(different) == 0 {
		fmt.Printf("\n✅ All pods are identical between clusters\n")
	}
}
