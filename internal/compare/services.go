package compare

import (
	"context"
	"fmt"
	"sort"
	"strings"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

// ServiceInfo represents service information for comparison
type ServiceInfo struct {
	Name        string
	Namespace   string
	Type        string
	ClusterIP   string
	ExternalIPs string
	Ports       string
	Age         string
	Selector    string
}

// compareServices compares services between two clusters
func compareServices(client1, client2 *kubernetes.Clientset, config *Config) error {
	fmt.Println("Comparing Services...")

	// Get services from both clusters
	services1, err := getServices(client1, config.Namespace)
	if err != nil {
		return fmt.Errorf("failed to get services from cluster 1: %w", err)
	}

	services2, err := getServices(client2, config.Namespace)
	if err != nil {
		return fmt.Errorf("failed to get services from cluster 2: %w", err)
	}

	// Compare and display results
	displayServiceComparison(services1, services2)

	return nil
}

// getServices retrieves services from a cluster
func getServices(client *kubernetes.Clientset, namespace string) ([]ServiceInfo, error) {
	var services []ServiceInfo

	// Get services from specific namespace or all namespaces
	if namespace != "" {
		serviceList, err := client.CoreV1().Services(namespace).List(context.TODO(), metav1.ListOptions{})
		if err != nil {
			return nil, err
		}
		services = convertServicesToInfo(serviceList.Items)
	} else {
		serviceList, err := client.CoreV1().Services("").List(context.TODO(), metav1.ListOptions{})
		if err != nil {
			return nil, err
		}
		services = convertServicesToInfo(serviceList.Items)
	}

	// Sort services by namespace and name
	sort.Slice(services, func(i, j int) bool {
		if services[i].Namespace == services[j].Namespace {
			return services[i].Name < services[j].Name
		}
		return services[i].Namespace < services[j].Namespace
	})

	return services, nil
}

// convertServicesToInfo converts service objects to ServiceInfo
func convertServicesToInfo(services []corev1.Service) []ServiceInfo {
	var serviceInfos []ServiceInfo

	for _, service := range services {
		// Get external IPs
		var externalIPs []string
		for _, ip := range service.Spec.ExternalIPs {
			externalIPs = append(externalIPs, ip)
		}
		externalIPsStr := strings.Join(externalIPs, ",")

		// Get ports
		var ports []string
		for _, port := range service.Spec.Ports {
			portStr := fmt.Sprintf("%d/%s", port.Port, port.Protocol)
			if port.NodePort != 0 {
				portStr = fmt.Sprintf("%d:%d/%s", port.Port, port.NodePort, port.Protocol)
			}
			ports = append(ports, portStr)
		}
		portsStr := strings.Join(ports, ",")

		// Get selector
		selectorStr := ""
		if len(service.Spec.Selector) > 0 {
			var selectorPairs []string
			for key, value := range service.Spec.Selector {
				selectorPairs = append(selectorPairs, fmt.Sprintf("%s=%s", key, value))
			}
			selectorStr = strings.Join(selectorPairs, ",")
		}

		serviceInfo := ServiceInfo{
			Name:        service.Name,
			Namespace:   service.Namespace,
			Type:        string(service.Spec.Type),
			ClusterIP:   service.Spec.ClusterIP,
			ExternalIPs: externalIPsStr,
			Ports:       portsStr,
			Age:         getAge(service.CreationTimestamp.Time),
			Selector:    selectorStr,
		}

		serviceInfos = append(serviceInfos, serviceInfo)
	}

	return serviceInfos
}

// displayServiceComparison displays the comparison results for services
func displayServiceComparison(services1, services2 []ServiceInfo) {
	fmt.Printf("\n=== Service Comparison Results ===\n")
	fmt.Printf("Cluster 1: %d services\n", len(services1))
	fmt.Printf("Cluster 2: %d services\n", len(services2))

	// Create maps for easier comparison
	serviceMap1 := make(map[string]ServiceInfo)
	serviceMap2 := make(map[string]ServiceInfo)

	for _, service := range services1 {
		key := fmt.Sprintf("%s/%s", service.Namespace, service.Name)
		serviceMap1[key] = service
	}

	for _, service := range services2 {
		key := fmt.Sprintf("%s/%s", service.Namespace, service.Name)
		serviceMap2[key] = service
	}

	// Find differences
	var onlyInCluster1 []ServiceInfo
	var onlyInCluster2 []ServiceInfo
	var different []struct {
		Key      string
		Service1 ServiceInfo
		Service2 ServiceInfo
	}

	// Check services only in cluster 1
	for key, service1 := range serviceMap1 {
		if service2, exists := serviceMap2[key]; !exists {
			onlyInCluster1 = append(onlyInCluster1, service1)
		} else {
			// Check if services are different
			if service1.Type != service2.Type ||
				service1.ClusterIP != service2.ClusterIP ||
				service1.ExternalIPs != service2.ExternalIPs ||
				service1.Ports != service2.Ports ||
				service1.Selector != service2.Selector {
				different = append(different, struct {
					Key      string
					Service1 ServiceInfo
					Service2 ServiceInfo
				}{key, service1, service2})
			}
		}
	}

	// Check services only in cluster 2
	for key, service2 := range serviceMap2 {
		if _, exists := serviceMap1[key]; !exists {
			onlyInCluster2 = append(onlyInCluster2, service2)
		}
	}

	// Display results
	if len(onlyInCluster1) > 0 {
		fmt.Printf("\n--- Services only in Cluster 1 ---\n")
		for _, service := range onlyInCluster1 {
			fmt.Printf("  %s/%s (Type: %s, ClusterIP: %s, Ports: %s)\n",
				service.Namespace, service.Name, service.Type, service.ClusterIP, service.Ports)
		}
	}

	if len(onlyInCluster2) > 0 {
		fmt.Printf("\n--- Services only in Cluster 2 ---\n")
		for _, service := range onlyInCluster2 {
			fmt.Printf("  %s/%s (Type: %s, ClusterIP: %s, Ports: %s)\n",
				service.Namespace, service.Name, service.Type, service.ClusterIP, service.Ports)
		}
	}

	if len(different) > 0 {
		fmt.Printf("\n--- Services with differences ---\n")
		for _, diff := range different {
			fmt.Printf("  %s:\n", diff.Key)
			fmt.Printf("    Cluster 1: Type=%s, ClusterIP=%s, Ports=%s, Selector=%s\n",
				diff.Service1.Type, diff.Service1.ClusterIP, diff.Service1.Ports, diff.Service1.Selector)
			fmt.Printf("    Cluster 2: Type=%s, ClusterIP=%s, Ports=%s, Selector=%s\n",
				diff.Service2.Type, diff.Service2.ClusterIP, diff.Service2.Ports, diff.Service2.Selector)
		}
	}

	if len(onlyInCluster1) == 0 && len(onlyInCluster2) == 0 && len(different) == 0 {
		fmt.Printf("\n✅ All services are identical between clusters\n")
	}
}
