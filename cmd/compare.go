package cmd

import (
	"fmt"
	"os"

	"kclusterdiff/internal/compare"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// compareCmd represents the compare command
var compareCmd = &cobra.Command{
	Use:   "compare [resource-type]",
	Short: "Compare resources between two clusters",
	Long: `Compare specific resource types between two Kubernetes clusters.

Supported resource types:
- pods
- ingresses
- deployments
- cronjobs
- services
- all (compare all supported resources)

Examples:
  kclusterdiff compare pods
  kclusterdiff compare deployments --namespace default
  kclusterdiff compare services --context1 dev --context2 prod
  kclusterdiff compare all --output json
  kclusterdiff compare ingresses --context1 dev --context2 prod`,
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		resourceType := args[0]

		// Validate resource type
		validTypes := []string{"pods", "ingresses", "deployments", "cronjobs", "services", "all"}
		if !contains(validTypes, resourceType) {
			fmt.Printf("Error: Invalid resource type '%s'. Valid types: %v\n", resourceType, validTypes)
			os.Exit(1)
		}

		// Get configuration
		config := &compare.Config{
			Kubeconfig1: viper.GetString("kubeconfig1"),
			Kubeconfig2: viper.GetString("kubeconfig2"),
			Context1:    viper.GetString("context1"),
			Context2:    viper.GetString("context2"),
			Namespace:   viper.GetString("namespace"),
			Output:      viper.GetString("output"),
		}

		// Run comparison
		err := compare.RunComparison(resourceType, config)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			os.Exit(1)
		}
	},
}

func init() {
	rootCmd.AddCommand(compareCmd)
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
