Param(
  [Parameter(Mandatory = $false)]
  [string]$Environment = 'dev',

  [Parameter(Mandatory = $false)]
  [string]$ResourceGroupName = 'sd-aks-dev-rg',

  [Parameter(Mandatory = $false)]
  [string]$Location = 'eastus'
)

$ErrorActionPreference = 'Stop'

Write-Host "[i] Ensuring resource group '$ResourceGroupName' in $Location" -ForegroundColor Cyan
az group create --name $ResourceGroupName --location $Location --only-show-errors | Out-Null

$templateFile = Join-Path $PSScriptRoot "environments/$Environment/main.bicep"
$parametersFile = Join-Path $PSScriptRoot "environments/$Environment/parameters.$Environment.json"

if (!(Test-Path $templateFile)) { throw "Template not found: $templateFile" }
if (!(Test-Path $parametersFile)) { throw "Parameters not found: $parametersFile" }

Write-Host "[i] Deploying $Environment using $templateFile" -ForegroundColor Cyan
az deployment group create `
  --name "sd-aks-$Environment-$(Get-Date -Format yyyyMMddHHmmss)" `
  --resource-group $ResourceGroupName `
  --template-file $templateFile `
  --parameters @$parametersFile `
  --only-show-errors

Write-Host "[OK] Deployment complete" -ForegroundColor Green


