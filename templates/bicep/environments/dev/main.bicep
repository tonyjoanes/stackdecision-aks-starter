@description('Deployment location')
param location string = resourceGroup().location

@description('Base name/prefix for resources')
param namePrefix string = 'sd-aks-dev'

@description('Azure AD tenant ID (optional, for Azure RBAC)')
@minLength(0)
param aadTenantId string = ''

var vnetName = '${namePrefix}-vnet'
var clusterName = '${namePrefix}-cluster'

module network '../../modules/network.bicep' = {
  name: '${namePrefix}-network'
  params: {
    vnetName: vnetName
    location: location
  }
}

module aks '../../modules/aks.bicep' = {
  name: '${namePrefix}-aks'
  params: {
    clusterName: clusterName
    location: location
    subnetId: network.outputs.aksSubnetId
    aadTenantId: aadTenantId
  }
}

output clusterId string = aks.outputs.id
output clusterFqdn string = aks.outputs.fqdn


