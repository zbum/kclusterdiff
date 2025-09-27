package compare

// Config holds the configuration for cluster comparison
type Config struct {
	Kubeconfig1 string
	Kubeconfig2 string
	Context1    string
	Context2    string
	Namespace   string
	Output      string
}

// ResourceType represents the type of Kubernetes resource
type ResourceType string

const (
	ResourceTypePods        ResourceType = "pods"
	ResourceTypeIngresses   ResourceType = "ingresses"
	ResourceTypeDeployments ResourceType = "deployments"
	ResourceTypeCronJobs    ResourceType = "cronjobs"
	ResourceTypeServices    ResourceType = "services"
	ResourceTypeAll         ResourceType = "all"
)
