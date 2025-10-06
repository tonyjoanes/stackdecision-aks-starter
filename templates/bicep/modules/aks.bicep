@description('AKS cluster name')
param clusterName string

@description('Resource location')
param location string

@description('Kubernetes version (optional, defaults to latest)')
@minLength(0)
param kubernetesVersion string = ''

@description('AKS subnet resource ID')
param subnetId string

@description('AAD tenant ID for RBAC integration')
@minLength(0)
param aadTenantId string = ''

@description('Enable Azure AD RBAC')
param enableAadRbac bool = true

@description('Node VM size for user pool')
param nodeVmSize string = 'Standard_B2s'

@description('Min node count for user pool')
param nodeCountMin int = 1

@description('Max node count for user pool')
param nodeCountMax int = 2

@description('Node VM size for system pool')
param systemNodeVmSize string = 'Standard_B2s'

@description('System node count')
param systemNodeCount int = 1

@description('Enable OIDC issuer (recommended)')
param enableOidc bool = true

@description('Enable workload identity (requires OIDC)')
param enableWorkloadIdentity bool = true

@description('Enable Azure CNI Overlay (cost-effective)')
param enableCniOverlay bool = true

@description('SKU tier')
@allowed([
  'Free'
  'Standard'
])
param skuTier string = 'Free'

resource aks 'Microsoft.ContainerService/managedClusters@2024-02-01' = {
  name: clusterName
  location: location
  sku: {
    name: 'Base'
    tier: skuTier
  }
  identity: {
    type: 'SystemAssigned'
  }
  properties: {
    kubernetesVersion: empty(kubernetesVersion) ? null : kubernetesVersion
    dnsPrefix: toLower(replace(clusterName, '_', '-'))
    networkProfile: {
      networkPlugin: 'azure'
      networkPluginMode: enableCniOverlay ? 'overlay' : null
      loadBalancerSku: 'standard'
      outboundType: 'loadBalancer'
      podCidr: enableCniOverlay ? '10.244.0.0/16' : null
      serviceCidr: '10.0.0.0/16'
      dnsServiceIP: '10.0.0.10'
    }
    apiServerAccessProfile: {
      enablePrivateCluster: false
    }
    oidcIssuerProfile: {
      enabled: enableOidc
    }
    securityProfile: {
      workloadIdentity: {
        enabled: enableWorkloadIdentity
      }
    }
    aadProfile: enableAadRbac ? {
      managed: true
      enableAzureRBAC: true
      tenantID: empty(aadTenantId) ? null : aadTenantId
    } : null
    autoUpgradeProfile: {
      upgradeChannel: 'stable'
    }
    agentPoolProfiles: [
      {
        name: 'system'
        mode: 'System'
        count: systemNodeCount
        vmSize: systemNodeVmSize
        osType: 'Linux'
        osSKU: 'Ubuntu'
        type: 'VirtualMachineScaleSets'
        vnetSubnetID: subnetId
        enableAutoScaling: false
        nodeLabels: {
          'node-type': 'system'
        }
      }
      {
        name: 'user'
        mode: 'User'
        count: nodeCountMin
        minCount: nodeCountMin
        maxCount: nodeCountMax
        enableAutoScaling: true
        vmSize: nodeVmSize
        osType: 'Linux'
        osSKU: 'Ubuntu'
        type: 'VirtualMachineScaleSets'
        vnetSubnetID: subnetId
        nodeLabels: {
          workload: 'general'
        }
      }
    ]
  }
}

@description('AKS kube API server FQDN')
output fqdn string = aks.properties.fqdn

@description('AKS resource ID')
output id string = aks.id


