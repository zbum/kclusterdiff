# kclusterdiff

A Kubernetes cluster comparison tool that helps you identify differences in resources between two Kubernetes clusters.

## Features

- Compare Pods, Deployments, Ingresses, CronJobs, and Services between two clusters
- Support for specific namespaces or all namespaces
- Multiple output formats (table, JSON, YAML)
- Easy-to-use CLI interface
- Detailed comparison reports

## Installation

### Prerequisites

- Go 1.21 or later
- Make (for building multiple platforms)
- Access to two Kubernetes clusters
- Valid kubeconfig files for both clusters

### Build from source

#### Quick build (current platform only)
```bash
git clone <repository-url>
cd kclusterdiff
go mod tidy
go build -o kclusterdiff
```

#### Build for all platforms using Makefile
```bash
git clone <repository-url>
cd kclusterdiff

# Build for all supported platforms (Linux, macOS, Windows - AMD64, ARM64)
make build-all

# Or build specific platform
make build-linux-amd64
make build-darwin-arm64
make build-windows-amd64

# Create release archives with checksums
make release
```

#### Available build targets
- `make build-all` - Build for all platforms
- `make build-linux-amd64` - Build for Linux AMD64
- `make build-linux-arm64` - Build for Linux ARM64
- `make build-darwin-amd64` - Build for macOS AMD64
- `make build-darwin-arm64` - Build for macOS ARM64 (Apple Silicon)
- `make build-windows-amd64` - Build for Windows AMD64
- `make build-windows-arm64` - Build for Windows ARM64
- `make release` - Build all platforms and create release archives
- `make checksums` - Create SHA256 checksums for all binaries
- `make help` - Show all available targets

## Usage

### Basic Usage

```bash
# Compare all resources between two clusters
./kclusterdiff compare all

# Compare specific resource types
./kclusterdiff compare pods
./kclusterdiff compare deployments
./kclusterdiff compare ingresses
./kclusterdiff compare cronjobs
./kclusterdiff compare services
```

### Advanced Usage

```bash
# Specify kubeconfig files for each cluster
./kclusterdiff compare pods --kubeconfig1 /path/to/cluster1-config --kubeconfig2 /path/to/cluster2-config

# Use specific kubectl contexts
./kclusterdiff compare deployments --context1 dev --context2 prod

# Compare resources in a specific namespace
./kclusterdiff compare pods --namespace default

# Output in different formats
./kclusterdiff compare all --output json
./kclusterdiff compare all --output yaml
```

### Command Line Options

- `--kubeconfig1`: Path to kubeconfig file for cluster 1
- `--kubeconfig2`: Path to kubeconfig file for cluster 2
- `--context1`: kubectl context name for cluster 1
- `--context2`: kubectl context name for cluster 2
- `--namespace`: Specific namespace to compare (default: all namespaces)
- `--output`: Output format - table, json, yaml (default: table)
- `--config`: Path to configuration file

## Configuration

You can create a configuration file at `~/.kclusterdiff.yaml` to set default values:

```yaml
kubeconfig1: /path/to/cluster1-config
kubeconfig2: /path/to/cluster2-config
context1: dev
context2: prod
namespace: ""
output: table
```

## Examples

### Compare Pods in Default Namespace

```bash
./kclusterdiff compare pods --namespace default --context1 dev --context2 prod
```

### Compare All Resources with JSON Output

```bash
./kclusterdiff compare all --output json --kubeconfig1 ~/.kube/config-cluster1 --kubeconfig2 ~/.kube/config-cluster2
```

### Compare Deployments Across All Namespaces

```bash
./kclusterdiff compare deployments --context1 staging --context2 production
```

## Output

The tool provides detailed comparison results showing:

- Resources that exist only in cluster 1
- Resources that exist only in cluster 2
- Resources that exist in both clusters but have differences
- Detailed information about each resource (status, replicas, images, etc.)

## Supported Resource Types

- **Pods**: Status, readiness, age, container images, node assignment
- **Deployments**: Replica counts, status, images, update strategy
- **Ingresses**: Class, hosts, addresses, annotations
- **CronJobs**: Schedule, suspend status, last run, container images
- **Services**: Type, cluster IP, external IPs, ports, selectors

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests if applicable
5. Submit a pull request

## License

This project is licensed under the MIT License.
