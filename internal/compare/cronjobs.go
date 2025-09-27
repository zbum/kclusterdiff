package compare

import (
	"context"
	"fmt"
	"sort"

	batchv1 "k8s.io/api/batch/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

// CronJobInfo represents cronjob information for comparison
type CronJobInfo struct {
	Name      string
	Namespace string
	Schedule  string
	Suspend   bool
	LastRun   string
	NextRun   string
	Age       string
	Image     string
}

// compareCronJobs compares cronjobs between two clusters
func compareCronJobs(client1, client2 *kubernetes.Clientset, config *Config) error {
	fmt.Println("Comparing CronJobs...")

	// Get cronjobs from both clusters
	cronjobs1, err := getCronJobs(client1, config.Namespace)
	if err != nil {
		return fmt.Errorf("failed to get cronjobs from cluster 1: %w", err)
	}

	cronjobs2, err := getCronJobs(client2, config.Namespace)
	if err != nil {
		return fmt.Errorf("failed to get cronjobs from cluster 2: %w", err)
	}

	// Compare and display results
	displayCronJobComparison(cronjobs1, cronjobs2)

	return nil
}

// getCronJobs retrieves cronjobs from a cluster
func getCronJobs(client *kubernetes.Clientset, namespace string) ([]CronJobInfo, error) {
	var cronjobs []CronJobInfo

	// Get cronjobs from specific namespace or all namespaces
	if namespace != "" {
		cronjobList, err := client.BatchV1().CronJobs(namespace).List(context.TODO(), metav1.ListOptions{})
		if err != nil {
			return nil, err
		}
		cronjobs = convertCronJobsToInfo(cronjobList.Items)
	} else {
		cronjobList, err := client.BatchV1().CronJobs("").List(context.TODO(), metav1.ListOptions{})
		if err != nil {
			return nil, err
		}
		cronjobs = convertCronJobsToInfo(cronjobList.Items)
	}

	// Sort cronjobs by namespace and name
	sort.Slice(cronjobs, func(i, j int) bool {
		if cronjobs[i].Namespace == cronjobs[j].Namespace {
			return cronjobs[i].Name < cronjobs[j].Name
		}
		return cronjobs[i].Namespace < cronjobs[j].Namespace
	})

	return cronjobs, nil
}

// convertCronJobsToInfo converts cronjob objects to CronJobInfo
func convertCronJobsToInfo(cronjobs []batchv1.CronJob) []CronJobInfo {
	var cronjobInfos []CronJobInfo

	for _, cronjob := range cronjobs {
		// Get primary container image
		image := ""
		if len(cronjob.Spec.JobTemplate.Spec.Template.Spec.Containers) > 0 {
			image = cronjob.Spec.JobTemplate.Spec.Template.Spec.Containers[0].Image
		}

		// Get last run time
		lastRun := ""
		if cronjob.Status.LastScheduleTime != nil {
			lastRun = getAge(cronjob.Status.LastScheduleTime.Time)
		}

		// Get next run time (simplified - would need more complex logic for accurate calculation)
		nextRun := ""
		if cronjob.Status.LastScheduleTime != nil {
			// This is a simplified calculation - in reality, you'd need to parse the cron schedule
			nextRun = "calculated"
		}

		cronjobInfo := CronJobInfo{
			Name:      cronjob.Name,
			Namespace: cronjob.Namespace,
			Schedule:  cronjob.Spec.Schedule,
			Suspend:   cronjob.Spec.Suspend != nil && *cronjob.Spec.Suspend,
			LastRun:   lastRun,
			NextRun:   nextRun,
			Age:       getAge(cronjob.CreationTimestamp.Time),
			Image:     image,
		}

		cronjobInfos = append(cronjobInfos, cronjobInfo)
	}

	return cronjobInfos
}

// displayCronJobComparison displays the comparison results for cronjobs
func displayCronJobComparison(cronjobs1, cronjobs2 []CronJobInfo) {
	fmt.Printf("\n=== CronJob Comparison Results ===\n")
	fmt.Printf("Cluster 1: %d cronjobs\n", len(cronjobs1))
	fmt.Printf("Cluster 2: %d cronjobs\n", len(cronjobs2))

	// Create maps for easier comparison
	cronjobMap1 := make(map[string]CronJobInfo)
	cronjobMap2 := make(map[string]CronJobInfo)

	for _, cronjob := range cronjobs1 {
		key := fmt.Sprintf("%s/%s", cronjob.Namespace, cronjob.Name)
		cronjobMap1[key] = cronjob
	}

	for _, cronjob := range cronjobs2 {
		key := fmt.Sprintf("%s/%s", cronjob.Namespace, cronjob.Name)
		cronjobMap2[key] = cronjob
	}

	// Find differences
	var onlyInCluster1 []CronJobInfo
	var onlyInCluster2 []CronJobInfo
	var different []struct {
		Key      string
		CronJob1 CronJobInfo
		CronJob2 CronJobInfo
	}

	// Check cronjobs only in cluster 1
	for key, cronjob1 := range cronjobMap1 {
		if cronjob2, exists := cronjobMap2[key]; !exists {
			onlyInCluster1 = append(onlyInCluster1, cronjob1)
		} else {
			// Check if cronjobs are different
			if cronjob1.Schedule != cronjob2.Schedule ||
				cronjob1.Suspend != cronjob2.Suspend ||
				cronjob1.Image != cronjob2.Image {
				different = append(different, struct {
					Key      string
					CronJob1 CronJobInfo
					CronJob2 CronJobInfo
				}{key, cronjob1, cronjob2})
			}
		}
	}

	// Check cronjobs only in cluster 2
	for key, cronjob2 := range cronjobMap2 {
		if _, exists := cronjobMap1[key]; !exists {
			onlyInCluster2 = append(onlyInCluster2, cronjob2)
		}
	}

	// Display results
	if len(onlyInCluster1) > 0 {
		fmt.Printf("\n--- CronJobs only in Cluster 1 ---\n")
		for _, cronjob := range onlyInCluster1 {
			suspendStatus := "Active"
			if cronjob.Suspend {
				suspendStatus = "Suspended"
			}
			fmt.Printf("  %s/%s (Schedule: %s, Status: %s)\n",
				cronjob.Namespace, cronjob.Name, cronjob.Schedule, suspendStatus)
		}
	}

	if len(onlyInCluster2) > 0 {
		fmt.Printf("\n--- CronJobs only in Cluster 2 ---\n")
		for _, cronjob := range onlyInCluster2 {
			suspendStatus := "Active"
			if cronjob.Suspend {
				suspendStatus = "Suspended"
			}
			fmt.Printf("  %s/%s (Schedule: %s, Status: %s)\n",
				cronjob.Namespace, cronjob.Name, cronjob.Schedule, suspendStatus)
		}
	}

	if len(different) > 0 {
		fmt.Printf("\n--- CronJobs with differences ---\n")
		for _, diff := range different {
			fmt.Printf("  %s:\n", diff.Key)
			suspend1 := "Active"
			if diff.CronJob1.Suspend {
				suspend1 = "Suspended"
			}
			suspend2 := "Active"
			if diff.CronJob2.Suspend {
				suspend2 = "Suspended"
			}
			fmt.Printf("    Cluster 1: Schedule=%s, Status=%s, Image=%s\n",
				diff.CronJob1.Schedule, suspend1, diff.CronJob1.Image)
			fmt.Printf("    Cluster 2: Schedule=%s, Status=%s, Image=%s\n",
				diff.CronJob2.Schedule, suspend2, diff.CronJob2.Image)
		}
	}

	if len(onlyInCluster1) == 0 && len(onlyInCluster2) == 0 && len(different) == 0 {
		fmt.Printf("\n✅ All cronjobs are identical between clusters\n")
	}
}
