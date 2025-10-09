# StackDecision AKS Starter Kit - Quickstart Guide

## What We've Built

This guide covers the initial Bicep infrastructure setup for a cost-effective AKS development environment.

## Architecture Overview

### Infrastructure Components
- **Resource Group**: `sd-aks-dev-rg` (East US)
- **Virtual Network**: `sd-aks-dev-vnet` (10.20.0.0/16)
- **AKS Subnet**: `aks` (10.20.0.0/20)
- **AKS Cluster**: `sd-aks-dev-cluster` (Free tier)

### AKS Configuration
- **Node Pools**:
  - System pool: 1x `Standard_B2s` (2 vCPUs, 4GB RAM)
  - User pool: 1-2x `Standard_B2s` (auto-scaling)
- **Networking**: Azure CNI with overlay mode
- **Security**: OIDC issuer, workload identity enabled
- **RBAC**: Azure AD integration (optional)

## Cost Estimate
- **System pool**: ~$0.04/hour
- **User pool**: ~$0.04-0.08/hour (1-2 nodes)
- **Total**: ~$0.08-0.12/hour = **$2-3/day**

## File Structure
```
templates/bicep/
├── deploy.ps1                           # One-command deployment script
├── modules/
│   ├── network.bicep                    # VNet and subnet creation
│   └── aks.bicep                        # AKS cluster configuration
└── environments/
    └── dev/
        ├── main.bicep                   # Environment orchestration
        └── parameters.dev.json          # Dev-specific parameters
```

## Deployment Commands

### Initial Deployment
```powershell
cd templates/bicep
.\deploy.ps1 -Environment dev -ResourceGroupName sd-aks-dev-rg -Location eastus
```

### Cleanup (when done testing)
```powershell
az group delete --name sd-aks-dev-rg --yes --no-wait
```

## Testing Your Cluster

### 1. Get Cluster Credentials
```bash
az aks get-credentials --resource-group sd-aks-dev-rg --name sd-aks-dev-cluster
```

### 2. Verify Cluster Health
```bash
# Check nodes
kubectl get nodes

# Check system pods
kubectl get pods --all-namespaces

# Check cluster info
kubectl cluster-info
```

### 3. Deploy Test Application
```bash
# Deploy nginx test pod
kubectl run nginx-test --image=nginx --port=80

# Check pod status
kubectl get pods

# Test port forwarding
kubectl port-forward pod/nginx-test 8080:80
# Open http://localhost:8080 in browser
```

## Key Features Implemented

### Cost Optimization
- **Small VMs**: `Standard_B2s` instead of larger instances
- **Auto-scaling**: User pool scales 1-2 nodes based on demand
- **Free tier**: AKS control plane at no cost

### Security
- **OIDC issuer**: For workload identity and external integrations
- **Workload identity**: Secure pod-to-Azure service authentication
- **Azure AD RBAC**: Optional integration for user management

### Networking
- **Azure CNI Overlay**: Cost-effective networking with pod-level IPs
- **Standard load balancer**: For external access
- **Custom VNet**: Isolated network environment

## Troubleshooting

### Common Issues
1. **vCPU Quota**: If you hit quota limits, the VMs are already set to the smallest size
2. **Subnet Delegation**: Removed to avoid conflicts with AKS deployment
3. **Node Labels**: Using custom labels instead of reserved `kubernetes.azure.com` prefix

### Verification Steps
1. Check Azure Portal → Kubernetes services → `sd-aks-dev-cluster`
2. Verify both node pools are running
3. Test `kubectl get nodes` returns 2 nodes
4. Deploy a test pod to verify functionality

## Security Scanning with Snyk

### Setting Up Snyk
1. **Create Snyk Account**: Sign up at [snyk.io](https://snyk.io) (free tier available)
2. **Get API Token**: Navigate to Account Settings → General → API Token
3. **Add to GitHub Secrets**: 
   - Go to your repository Settings → Secrets and variables → Actions
   - Create new secret named `SNYK_TOKEN` with your API token
4. **Activate Workflow**:
   ```bash
   mkdir -p .github/workflows
   cp pipelines/github-actions/snyk-security.yml .github/workflows/
   git add .github/workflows/snyk-security.yml
   git commit -m "Add Snyk security scanning"
   git push
   ```

### Local Scanning
Run security scans before committing:
```bash
# Linux/Mac
chmod +x scripts/snyk-local-scan.sh
./scripts/snyk-local-scan.sh

# Windows
.\scripts\snyk-local-scan.ps1
```

For detailed setup instructions, see [docs/snyk-integration.md](snyk-integration.md).

## Next Steps

This foundation enables:
- **Health Reporter Operator**: Deploy the custom operator for cluster monitoring
- **CI/CD Pipelines**: Set up GitHub Actions for application deployment
- **Sample Applications**: Deploy demo apps to validate the setup
- **Production Environment**: Scale up with larger VMs and additional features
- **Security Monitoring**: Continuous vulnerability scanning with Snyk

## Configuration Files

### Network Module (`modules/network.bicep`)
- Creates VNet with AKS subnet
- Optional NSG creation
- Outputs subnet ID for AKS consumption

### AKS Module (`modules/aks.bicep`)
- Configures cluster with system and user node pools
- Enables modern features (OIDC, workload identity)
- Cost-optimized VM sizes and scaling

### Environment Template (`environments/dev/main.bicep`)
- Orchestrates network and AKS modules
- Provides environment-specific configuration
- Outputs cluster details for reference

---

**Ready to deploy?** Run the deployment command and start testing your AKS cluster!
