# Health Reporter Operator

A Kubernetes operator that monitors cluster health and generates detailed health reports using Custom Resource Definitions (CRDs).

## Features

- **Pod Health Monitoring**: Tracks pod status, restarts, and readiness
- **Node Health Monitoring**: Monitors node conditions and availability
- **Customizable Checks**: Enable/disable specific health checks
- **Configurable Thresholds**: Set custom alert thresholds
- **Namespace Filtering**: Monitor specific namespaces or all namespaces
- **Real-time Status**: Live health status via CRD status updates

## Quick Start

### 1. Deploy the Operator

```bash
# Install CRDs
make install

# Deploy the operator
make deploy IMG=health-reporter:latest
```

### 2. Create a Health Report

```bash
# Apply the sample health report
kubectl apply -f config/samples/health_v1_healthreport.yaml
```

### 3. Check Health Status

```bash
# View health reports
kubectl get healthreports

# Get detailed status
kubectl describe healthreport cluster-health-report
```

## Configuration

### HealthReport Spec

```yaml
apiVersion: health.stackdecision.io/v1
kind: HealthReport
metadata:
  name: cluster-health-report
spec:
  # Check interval in seconds (60-3600)
  checkInterval: 300
  
  # Target namespace (empty = all namespaces)
  targetNamespace: ""
  
  # Health checks to perform
  healthChecks:
    checkPods: true      # Monitor pod health
    checkNodes: true     # Monitor node health
    checkServices: false # Monitor service health
    checkPVCs: false     # Monitor PVC health
  
  # Alert thresholds
  alertThresholds:
    podRestartThreshold: 5        # Pod restart alert threshold
    nodeNotReadyThreshold: 5      # Node not ready threshold (minutes)
    resourceUsageThreshold: 80    # Resource usage alert threshold (%)
```

### Health Status

The operator provides three health levels:
- **Healthy**: No issues detected
- **Warning**: Non-critical issues present
- **Critical**: Critical issues requiring attention

## Development

### Prerequisites

- Go 1.21+
- Docker
- kubectl
- controller-gen
- kustomize

### Building

```bash
# Generate manifests
make manifests

# Build the binary
make build

# Build Docker image
make docker-build IMG=health-reporter:latest
```

### Testing

```bash
# Run tests
make test

# Run locally
make run
```

## Architecture

### Components

1. **CRD**: `HealthReport` custom resource definition
2. **Controller**: Reconciles HealthReport resources
3. **RBAC**: Proper permissions for cluster resource access
4. **Deployment**: Operator deployment manifest

### Health Checks

#### Pod Health
- Pod phase monitoring (Running, Pending, Failed, etc.)
- Container restart count tracking
- Container readiness status
- Resource usage monitoring (future)

#### Node Health
- Node condition monitoring
- Node readiness status
- Resource availability (future)

#### Service Health (Planned)
- Service endpoint availability
- Service selector validation

#### PVC Health (Planned)
- PVC binding status
- Storage capacity monitoring

## Monitoring

### Metrics

The operator exposes Prometheus metrics on port 8080:
- Health check duration
- Resource counts
- Error rates

### Logs

Structured logging with configurable levels:
```bash
kubectl logs -n health-reporter-system deployment/health-reporter-controller-manager
```

## Troubleshooting

### Common Issues

1. **RBAC Permissions**: Ensure the operator has proper cluster permissions
2. **Resource Quotas**: Check for namespace resource limits
3. **Network Policies**: Verify network connectivity for health checks

### Debug Commands

```bash
# Check operator status
kubectl get pods -n health-reporter-system

# View operator logs
kubectl logs -n health-reporter-system deployment/health-reporter-controller-manager

# Check CRD installation
kubectl get crd healthreports.health.stackdecision.io

# Verify RBAC
kubectl auth can-i get pods --as=system:serviceaccount:health-reporter-system:health-reporter-controller-manager
```

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests
5. Submit a pull request

## License

This project is licensed under the MIT License.
