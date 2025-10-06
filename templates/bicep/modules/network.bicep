@description('Name of the Virtual Network')
param vnetName string

@description('Resource location')
param location string

@description('Address space for the VNet')
param addressPrefixes array = [
  '10.20.0.0/16'
]

@description('AKS subnet address prefix')
param aksSubnetPrefix string = '10.20.0.0/20'

@description('Create Network Security Group for AKS subnet')
param createNsg bool = true

resource vnet 'Microsoft.Network/virtualNetworks@2023-09-01' = {
  name: vnetName
  location: location
  properties: {
    addressSpace: {
      addressPrefixes: addressPrefixes
    }
    subnets: [
      {
        name: 'aks'
        properties: {
          addressPrefix: aksSubnetPrefix
          networkSecurityGroup: createNsg ? {
            id: nsg.id
          } : null
        }
      }
    ]
  }
}

resource nsg 'Microsoft.Network/networkSecurityGroups@2023-09-01' = if (createNsg) {
  name: '${vnetName}-aks-nsg'
  location: location
  properties: {
    securityRules: [
      // Default outbound allow; inbound is controlled by Kubernetes/NSG defaults
    ]
  }
}

@description('ID of the AKS subnet')
output aksSubnetId string = vnet.properties.subnets[0].id

@description('VNet resource ID')
output vnetId string = vnet.id


