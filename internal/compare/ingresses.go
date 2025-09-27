package compare

import (
	"context"
	"fmt"
	"sort"
	"strings"

	networkingv1 "k8s.io/api/networking/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

// IngressInfo represents ingress information for comparison
type IngressInfo struct {
	Name        string
	Namespace   string
	Class       string
	Hosts       string
	Addresses   string
	Age         string
	Annotations map[string]string
}

// compareIngresses compares ingresses between two clusters
func compareIngresses(client1, client2 *kubernetes.Clientset, config *Config) error {
	fmt.Println("Comparing Ingresses...")

	// Get ingresses from both clusters
	ingresses1, err := getIngresses(client1, config.Namespace)
	if err != nil {
		return fmt.Errorf("failed to get ingresses from cluster 1: %w", err)
	}

	ingresses2, err := getIngresses(client2, config.Namespace)
	if err != nil {
		return fmt.Errorf("failed to get ingresses from cluster 2: %w", err)
	}

	// Compare and display results
	displayIngressComparison(ingresses1, ingresses2)

	return nil
}

// getIngresses retrieves ingresses from a cluster
func getIngresses(client *kubernetes.Clientset, namespace string) ([]IngressInfo, error) {
	var ingresses []IngressInfo

	// Get ingresses from specific namespace or all namespaces
	if namespace != "" {
		ingressList, err := client.NetworkingV1().Ingresses(namespace).List(context.TODO(), metav1.ListOptions{})
		if err != nil {
			return nil, err
		}
		ingresses = convertIngressesToInfo(ingressList.Items)
	} else {
		ingressList, err := client.NetworkingV1().Ingresses("").List(context.TODO(), metav1.ListOptions{})
		if err != nil {
			return nil, err
		}
		ingresses = convertIngressesToInfo(ingressList.Items)
	}

	// Sort ingresses by namespace and name
	sort.Slice(ingresses, func(i, j int) bool {
		if ingresses[i].Namespace == ingresses[j].Namespace {
			return ingresses[i].Name < ingresses[j].Name
		}
		return ingresses[i].Namespace < ingresses[j].Namespace
	})

	return ingresses, nil
}

// convertIngressesToInfo converts ingress objects to IngressInfo
func convertIngressesToInfo(ingresses []networkingv1.Ingress) []IngressInfo {
	var ingressInfos []IngressInfo

	for _, ingress := range ingresses {
		// Get ingress class
		class := ""
		if ingress.Spec.IngressClassName != nil {
			class = *ingress.Spec.IngressClassName
		}

		// Get hosts
		var hosts []string
		for _, rule := range ingress.Spec.Rules {
			if rule.Host != "" {
				hosts = append(hosts, rule.Host)
			}
		}
		hostsStr := strings.Join(hosts, ",")

		// Get addresses
		var addresses []string
		for _, addr := range ingress.Status.LoadBalancer.Ingress {
			if addr.IP != "" {
				addresses = append(addresses, addr.IP)
			} else if addr.Hostname != "" {
				addresses = append(addresses, addr.Hostname)
			}
		}
		addressesStr := strings.Join(addresses, ",")

		ingressInfo := IngressInfo{
			Name:        ingress.Name,
			Namespace:   ingress.Namespace,
			Class:       class,
			Hosts:       hostsStr,
			Addresses:   addressesStr,
			Age:         getAge(ingress.CreationTimestamp.Time),
			Annotations: ingress.Annotations,
		}

		ingressInfos = append(ingressInfos, ingressInfo)
	}

	return ingressInfos
}

// displayIngressComparison displays the comparison results for ingresses
func displayIngressComparison(ingresses1, ingresses2 []IngressInfo) {
	fmt.Printf("\n=== Ingress Comparison Results ===\n")
	fmt.Printf("Cluster 1: %d ingresses\n", len(ingresses1))
	fmt.Printf("Cluster 2: %d ingresses\n", len(ingresses2))

	// Create maps for easier comparison
	ingressMap1 := make(map[string]IngressInfo)
	ingressMap2 := make(map[string]IngressInfo)

	for _, ingress := range ingresses1 {
		key := fmt.Sprintf("%s/%s", ingress.Namespace, ingress.Name)
		ingressMap1[key] = ingress
	}

	for _, ingress := range ingresses2 {
		key := fmt.Sprintf("%s/%s", ingress.Namespace, ingress.Name)
		ingressMap2[key] = ingress
	}

	// Find differences
	var onlyInCluster1 []IngressInfo
	var onlyInCluster2 []IngressInfo
	var different []struct {
		Key      string
		Ingress1 IngressInfo
		Ingress2 IngressInfo
	}

	// Check ingresses only in cluster 1
	for key, ingress1 := range ingressMap1 {
		if ingress2, exists := ingressMap2[key]; !exists {
			onlyInCluster1 = append(onlyInCluster1, ingress1)
		} else {
			// Check if ingresses are different
			if ingress1.Class != ingress2.Class ||
				ingress1.Hosts != ingress2.Hosts ||
				ingress1.Addresses != ingress2.Addresses {
				different = append(different, struct {
					Key      string
					Ingress1 IngressInfo
					Ingress2 IngressInfo
				}{key, ingress1, ingress2})
			}
		}
	}

	// Check ingresses only in cluster 2
	for key, ingress2 := range ingressMap2 {
		if _, exists := ingressMap1[key]; !exists {
			onlyInCluster2 = append(onlyInCluster2, ingress2)
		}
	}

	// Display results
	if len(onlyInCluster1) > 0 {
		fmt.Printf("\n--- Ingresses only in Cluster 1 ---\n")
		for _, ingress := range onlyInCluster1 {
			fmt.Printf("  %s/%s (Class: %s, Hosts: %s)\n",
				ingress.Namespace, ingress.Name, ingress.Class, ingress.Hosts)
		}
	}

	if len(onlyInCluster2) > 0 {
		fmt.Printf("\n--- Ingresses only in Cluster 2 ---\n")
		for _, ingress := range onlyInCluster2 {
			fmt.Printf("  %s/%s (Class: %s, Hosts: %s)\n",
				ingress.Namespace, ingress.Name, ingress.Class, ingress.Hosts)
		}
	}

	if len(different) > 0 {
		fmt.Printf("\n--- Ingresses with differences ---\n")
		for _, diff := range different {
			fmt.Printf("  %s:\n", diff.Key)
			fmt.Printf("    Cluster 1: Class=%s, Hosts=%s, Addresses=%s\n",
				diff.Ingress1.Class, diff.Ingress1.Hosts, diff.Ingress1.Addresses)
			fmt.Printf("    Cluster 2: Class=%s, Hosts=%s, Addresses=%s\n",
				diff.Ingress2.Class, diff.Ingress2.Hosts, diff.Ingress2.Addresses)
		}
	}

	if len(onlyInCluster1) == 0 && len(onlyInCluster2) == 0 && len(different) == 0 {
		fmt.Printf("\n✅ All ingresses are identical between clusters\n")
	}
}
