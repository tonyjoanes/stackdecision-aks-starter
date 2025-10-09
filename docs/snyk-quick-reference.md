# Snyk Quick Reference Guide

## Installation

### Install Snyk CLI
```bash
# Using npm
npm install -g snyk

# Using Homebrew (macOS)
brew tap snyk/tap
brew install snyk

# Using Scoop (Windows)
scoop bucket add snyk https://github.com/snyk/scoop-snyk
scoop install snyk

# Manual download
# Visit: https://github.com/snyk/cli/releases
```

### Authenticate
```bash
snyk auth
```

## Common Commands

### Code Scanning (SAST)
```bash
# Scan for security issues in code
snyk code test

# Scan with specific severity threshold
snyk code test --severity-threshold=high

# Output results as JSON
snyk code test --json

# Output results as SARIF (for GitHub)
snyk code test --sarif
```

### Dependency Scanning
```bash
# Test Go modules for vulnerabilities
snyk test

# Test from specific directory
snyk test ./agent

# Show only high severity issues
snyk test --severity-threshold=high

# Show remediation advice
snyk test --show-vulnerable-paths=all

# Test all Go modules in workspace
snyk test --all-projects
```

### Container Scanning
```bash
# Build and scan Docker image
docker build -t myapp:latest .
snyk container test myapp:latest

# Scan with high severity threshold
snyk container test myapp:latest --severity-threshold=high

# Show Dockerfile recommendations
snyk container test myapp:latest --file=Dockerfile

# Test from Docker registry
snyk container test docker.io/library/nginx:latest
```

### Infrastructure as Code (IaC)
```bash
# Scan Bicep templates
snyk iac test templates/bicep/

# Scan specific file
snyk iac test templates/bicep/modules/aks.bicep

# Show only high severity issues
snyk iac test templates/bicep/ --severity-threshold=high

# Output as JSON
snyk iac test templates/bicep/ --json
```

### Monitoring
```bash
# Create snapshot for continuous monitoring
snyk monitor

# Monitor from specific directory
snyk monitor ./agent

# Monitor with custom project name
snyk monitor --project-name=aks-starter-agent
```

## Output Formats

### Human-readable (default)
```bash
snyk test
```

### JSON
```bash
snyk test --json > results.json
```

### SARIF (GitHub Code Scanning)
```bash
snyk code test --sarif-file-output=snyk.sarif
```

### HTML Report
```bash
snyk test --json | snyk-to-html -o results.html
# Requires: npm install -g snyk-to-html
```

## Filtering Results

### By Severity
```bash
# Only critical and high
snyk test --severity-threshold=high

# Only medium and above
snyk test --severity-threshold=medium

# All vulnerabilities
snyk test --severity-threshold=low
```

### By Package
```bash
# Show issues from specific package
snyk test --package=github.com/pkg/errors
```

### By CVE
```bash
# Search for specific CVE
snyk test | grep CVE-2023-1234
```

## Ignoring Vulnerabilities

### Using CLI
```bash
# Ignore specific vulnerability
snyk ignore --id=SNYK-GO-SOMEPACKAGE-12345 \
  --reason="Not exploitable in our context" \
  --expiry="2025-12-31"
```

### Using .snyk File
```yaml
# .snyk file
ignore:
  SNYK-GO-SOMEPACKAGE-12345:
    - '*':
        reason: 'False positive - not exploitable in our use case'
        expires: '2025-12-31T00:00:00.000Z'
```

## CI/CD Integration

### Environment Variables
```bash
# Set Snyk token
export SNYK_TOKEN=your-token-here

# Set organization
export SNYK_ORG=my-org

# Fail on high severity issues
export SNYK_SEVERITY_THRESHOLD=high
```

### Exit Codes
- `0` - No vulnerabilities found
- `1` - Vulnerabilities found (above threshold)
- `2` - Error occurred

### Fail Build on Issues
```bash
# Fail if any high/critical vulnerabilities
snyk test --severity-threshold=high || exit 1
```

## Project-Specific Commands

### Scan Go Agent
```bash
cd agent
snyk test
```

### Scan Bicep Templates
```bash
snyk iac test templates/bicep/
```

### Scan Docker Image
```bash
cd agent
docker build -t health-reporter-agent:dev .
snyk container test health-reporter-agent:dev
```

### Full Project Scan
```bash
# Use the provided scripts
./scripts/snyk-local-scan.sh       # Linux/Mac
.\scripts\snyk-local-scan.ps1      # Windows
```

## Troubleshooting

### "Not authenticated"
```bash
snyk auth
```

### "No dependencies found"
```bash
# Ensure go.mod exists
cd agent
go mod download
snyk test
```

### "Rate limit exceeded"
```bash
# Wait a few minutes or upgrade Snyk plan
# Free tier limits: 100 tests/month for private repos
```

### "Failed to parse manifest"
```bash
# Ensure go.sum is up to date
go mod tidy
snyk test
```

## Advanced Features

### Fix Vulnerabilities
```bash
# Upgrade vulnerable dependencies (if available)
snyk fix
```

### Test Pull Request
```bash
# Test changes in PR
snyk test --target-reference=main
```

### Generate SBOM
```bash
# Generate Software Bill of Materials
snyk sbom --format=cyclonedx1.4+json > sbom.json
```

### Policy Configuration
```bash
# Use custom policy
snyk test --policy-path=.snyk

# Create policy file
snyk policy
```

## Useful Links

- **Snyk Dashboard**: https://app.snyk.io
- **Snyk Documentation**: https://docs.snyk.io
- **CLI Reference**: https://docs.snyk.io/snyk-cli/cli-reference
- **Go Documentation**: https://docs.snyk.io/scan-applications/snyk-open-source/snyk-open-source-supported-languages-and-package-managers/snyk-for-golang
- **Container Scanning**: https://docs.snyk.io/scan-containers
- **IaC Scanning**: https://docs.snyk.io/scan-cloud-configurations/snyk-infrastructure-as-code

## Quick Tips

💡 **Best Practices**
- Run `snyk test` before committing
- Monitor projects with `snyk monitor` on main branch
- Set up pre-commit hooks for automatic scanning
- Review and update `.snyk` policy file regularly
- Use severity thresholds to reduce noise
- Enable Snyk PR checks in GitHub settings

⚡ **Performance Tips**
- Use `--all-projects` to scan monorepos efficiently
- Cache test results in CI/CD
- Run container scans on final images only
- Use `.snykignore` to exclude test files

🔒 **Security Tips**
- Never commit `SNYK_TOKEN` to repository
- Use separate tokens for CI/CD vs local development
- Rotate tokens regularly
- Use organization-level policies for consistency

