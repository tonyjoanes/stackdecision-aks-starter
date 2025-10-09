# Install Snyk pre-commit hook for local development
# This will run Snyk scans before allowing commits

$ErrorActionPreference = "Stop"

$HookDir = ".git\hooks"
$HookFile = "$HookDir\pre-commit"

Write-Host "🔧 Installing Snyk pre-commit hook..." -ForegroundColor Cyan

# Check if git directory exists
if (-not (Test-Path ".git")) {
    Write-Host "❌ Error: Not in a git repository root" -ForegroundColor Red
    exit 1
}

# Check if Snyk is installed
try {
    $null = Get-Command snyk -ErrorAction Stop
} catch {
    Write-Host "❌ Error: Snyk CLI is not installed" -ForegroundColor Red
    Write-Host "Install it with: npm install -g snyk"
    exit 1
}

# Create hooks directory if it doesn't exist
if (-not (Test-Path $HookDir)) {
    New-Item -ItemType Directory -Path $HookDir | Out-Null
}

# Backup existing hook if it exists
if (Test-Path $HookFile) {
    Write-Host "⚠️  Existing pre-commit hook found. Creating backup..." -ForegroundColor Yellow
    $BackupFile = "$HookFile.backup.$(Get-Date -Format 'yyyyMMdd_HHmmss')"
    Copy-Item $HookFile $BackupFile
}

# Create the pre-commit hook (bash script for Git Bash on Windows)
$HookContent = @'
#!/bin/bash
# Snyk pre-commit hook
# Runs Snyk security scans before allowing commits

echo "🔍 Running Snyk security checks..."

# Flag to track if any scan fails
FAILED=0

# Function to run scan and track failures
run_scan() {
    local scan_name=$1
    local scan_command=$2
    
    echo "→ Running $scan_name..."
    if ! eval "$scan_command" > /dev/null 2>&1; then
        echo "  ✗ $scan_name found issues"
        FAILED=1
    else
        echo "  ✓ $scan_name passed"
    fi
}

# Run code scan (only on staged files)
run_scan "Code scan" "snyk code test --severity-threshold=high"

# Run dependency scan if in agent directory or go.mod changed
if git diff --cached --name-only | grep -q "agent/go.mod\|agent/go.sum"; then
    cd agent 2>/dev/null && run_scan "Dependency scan" "snyk test --severity-threshold=high" && cd .. || true
fi

# Run IaC scan if bicep files changed
if git diff --cached --name-only | grep -q "\.bicep$"; then
    run_scan "IaC scan" "snyk iac test templates/bicep/ --severity-threshold=high"
fi

# Check if any scan failed
if [ $FAILED -eq 1 ]; then
    echo ""
    echo "❌ Snyk scans found security issues!"
    echo "   Please fix the issues or use 'git commit --no-verify' to skip checks."
    echo "   Run '.\scripts\snyk-local-scan.ps1' for detailed results."
    exit 1
fi

echo "✅ All Snyk security checks passed!"
exit 0
'@

# Write the hook file
Set-Content -Path $HookFile -Value $HookContent -Encoding UTF8 -NoNewline

Write-Host "✅ Pre-commit hook installed successfully!" -ForegroundColor Green
Write-Host ""
Write-Host "The hook will run Snyk scans on:" -ForegroundColor Cyan
Write-Host "  • All code (SAST)"
Write-Host "  • Go dependencies (if go.mod/go.sum changed)"
Write-Host "  • Bicep files (if .bicep files changed)"
Write-Host ""
Write-Host "To skip the hook temporarily: git commit --no-verify"
Write-Host "To uninstall: Remove-Item .git\hooks\pre-commit"

# Show backup info if exists
$Backups = Get-ChildItem -Path "$HookFile.backup.*" -ErrorAction SilentlyContinue
if ($Backups) {
    Write-Host ""
    Write-Host "Previous hook backed up to: $($Backups[0].Name)" -ForegroundColor Yellow
}

