# Local Snyk security scanning script for Windows
# Prerequisites: Install Snyk CLI (https://docs.snyk.io/snyk-cli/install-the-snyk-cli)

$ErrorActionPreference = "Continue"

Write-Host "🔍 Snyk Local Security Scan" -ForegroundColor Cyan
Write-Host "============================" -ForegroundColor Cyan

# Check if Snyk is installed
try {
    $null = Get-Command snyk -ErrorAction Stop
} catch {
    Write-Host "Error: Snyk CLI is not installed" -ForegroundColor Red
    Write-Host "Install it with: npm install -g snyk"
    Write-Host "Or visit: https://docs.snyk.io/snyk-cli/install-the-snyk-cli"
    exit 1
}

# Check if authenticated
try {
    snyk auth 2>&1 | Out-Null
    if ($LASTEXITCODE -ne 0) {
        throw "Not authenticated"
    }
} catch {
    Write-Host "Warning: Not authenticated with Snyk" -ForegroundColor Yellow
    Write-Host "Run: snyk auth"
    exit 1
}

Write-Host ""
Write-Host "✓ Snyk CLI found and authenticated" -ForegroundColor Green
Write-Host ""

# Function to run scan with error handling
function Invoke-SnykScan {
    param(
        [string]$ScanType,
        [string]$Command
    )
    
    Write-Host "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
    Write-Host "Running $ScanType scan..." -ForegroundColor Yellow
    Write-Host "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
    
    Invoke-Expression $Command
    
    if ($LASTEXITCODE -eq 0) {
        Write-Host "✓ $ScanType scan completed successfully" -ForegroundColor Green
    } else {
        Write-Host "✗ $ScanType scan found vulnerabilities" -ForegroundColor Red
    }
    Write-Host ""
}

# 1. Code Analysis (SAST)
Invoke-SnykScan -ScanType "Code" -Command "snyk code test --severity-threshold=high"

# 2. Open Source Dependencies (Go modules)
if (Test-Path "agent") {
    Push-Location agent
    Invoke-SnykScan -ScanType "Open Source Dependencies" -Command "snyk test --severity-threshold=medium"
    Pop-Location
} else {
    Write-Host "Skipping Go dependencies scan - agent directory not found" -ForegroundColor Yellow
}

# 3. Infrastructure as Code (Bicep)
if (Test-Path "templates/bicep") {
    Invoke-SnykScan -ScanType "Infrastructure as Code" -Command "snyk iac test templates/bicep/ --severity-threshold=medium"
} else {
    Write-Host "Skipping IaC scan - bicep templates not found" -ForegroundColor Yellow
}

# 4. Container scanning (if Docker is available and image built)
$dockerAvailable = $null -ne (Get-Command docker -ErrorAction SilentlyContinue)
if ($dockerAvailable -and (Test-Path "agent/Dockerfile")) {
    Write-Host "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
    Write-Host "Building Docker image for container scan..." -ForegroundColor Yellow
    Write-Host "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
    
    Push-Location agent
    docker build -t health-reporter-agent:local-scan .
    
    if ($LASTEXITCODE -eq 0) {
        Pop-Location
        Invoke-SnykScan -ScanType "Container" -Command "snyk container test health-reporter-agent:local-scan --severity-threshold=high"
        
        # Clean up the test image
        docker rmi health-reporter-agent:local-scan 2>&1 | Out-Null
    } else {
        Write-Host "✗ Docker build failed" -ForegroundColor Red
        Pop-Location
    }
} else {
    Write-Host "Skipping container scan - Docker not available or Dockerfile not found" -ForegroundColor Yellow
}

Write-Host ""
Write-Host "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
Write-Host "Scan Complete!" -ForegroundColor Green
Write-Host "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
Write-Host ""
Write-Host "💡 Tips:" -ForegroundColor Cyan
Write-Host "  • View detailed results at https://app.snyk.io"
Write-Host "  • Run 'snyk monitor' to track this project in Snyk"
Write-Host "  • Use --json flag for machine-readable output"
Write-Host "  • Use --all-projects to scan all Go modules"
Write-Host ""

