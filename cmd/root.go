package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var cfgFile string

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "kclusterdiff",
	Short: "A tool to compare Kubernetes resources between two clusters",
	Long: `kclusterdiff is a CLI tool that compares Kubernetes resources (Pods, Ingresses, 
Deployments, CronJobs) between two different Kubernetes clusters.

It helps you identify differences in resource configurations, deployments, and states
across your cluster environments.`,
}

// Execute adds all child commands to the root command and sets flags appropriately.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(initConfig)

	// Global flags
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.kclusterdiff.yaml)")
	rootCmd.PersistentFlags().String("kubeconfig1", "", "path to kubeconfig for cluster 1")
	rootCmd.PersistentFlags().String("kubeconfig2", "", "path to kubeconfig for cluster 2")
	rootCmd.PersistentFlags().String("context1", "", "kubectl context for cluster 1")
	rootCmd.PersistentFlags().String("context2", "", "kubectl context for cluster 2")
	rootCmd.PersistentFlags().String("namespace", "", "namespace to compare (default: all namespaces)")
	rootCmd.PersistentFlags().String("output", "table", "output format (table, json, yaml)")

	// Bind flags to viper
	viper.BindPFlag("kubeconfig1", rootCmd.PersistentFlags().Lookup("kubeconfig1"))
	viper.BindPFlag("kubeconfig2", rootCmd.PersistentFlags().Lookup("kubeconfig2"))
	viper.BindPFlag("context1", rootCmd.PersistentFlags().Lookup("context1"))
	viper.BindPFlag("context2", rootCmd.PersistentFlags().Lookup("context2"))
	viper.BindPFlag("namespace", rootCmd.PersistentFlags().Lookup("namespace"))
	viper.BindPFlag("output", rootCmd.PersistentFlags().Lookup("output"))
}

// initConfig reads in config file and ENV variables if set.
func initConfig() {
	if cfgFile != "" {
		// Use config file from the flag.
		viper.SetConfigFile(cfgFile)
	} else {
		// Find home directory.
		home, err := os.UserHomeDir()
		cobra.CheckErr(err)

		// Search config in home directory with name ".kclusterdiff" (without extension).
		viper.AddConfigPath(home)
		viper.SetConfigType("yaml")
		viper.SetConfigName(".kclusterdiff")
	}

	viper.AutomaticEnv() // read in environment variables that match

	// If a config file is found, read it in.
	if err := viper.ReadInConfig(); err == nil {
		fmt.Fprintln(os.Stderr, "Using config file:", viper.ConfigFileUsed())
	}
}
