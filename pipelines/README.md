# CI/CD Pipelines

This directory contains GitHub Actions workflows and pipeline templates for the StackDecision AKS Starter Kit.

## 📁 Structure

```
pipelines/
└── github-actions/
    ├── snyk-security.yml      # Snyk security scanning workflow
    └── README.md              # This file
```

## 🔐 Security Scanning

### Snyk Security Workflow

**File**: `github-actions/snyk-security.yml`

Comprehensive security scanning using Snyk, covering:

- **Code Analysis (SAST)**: Static security analysis of Go code
- **Dependency Scanning (SCA)**: Vulnerability detection in Go modules
- **Container Security**: Docker image vulnerability scanning
- **Infrastructure as Code**: Bicep template security checks
- **Continuous Monitoring**: Snapshot tracking on main branch

#### Setup Instructions

1. **Prerequisites**
   - Snyk account (free tier available at [snyk.io](https://snyk.io))
   - GitHub repository with Actions enabled

2. **Add Snyk Token**
   ```
   GitHub Repo → Settings → Secrets and variables → Actions
   Add secret: SNYK_TOKEN = <your-snyk-api-token>
   ```

3. **Activate Workflow**
   ```bash
   mkdir -p .github/workflows
   cp pipelines/github-actions/snyk-security.yml .github/workflows/
   git add .github/workflows/snyk-security.yml
   git commit -m "Add Snyk security scanning"
   git push
   ```

4. **Verify**
   - Go to Actions tab → See "Snyk Security Scan" workflow
   - Go to Security tab → See "Code scanning alerts"

#### Trigger Conditions

The workflow runs on:
- **Push** to `main` or `develop` branches
- **Pull requests** targeting `main` or `develop`
- **Schedule**: Weekly on Mondays at 9:00 AM UTC
- **Manual**: Via workflow dispatch

#### Viewing Results

**GitHub:**
- **Actions Tab**: Workflow execution logs
- **Security Tab**: Code scanning alerts with remediation advice

**Snyk Dashboard:**
- Login to [app.snyk.io](https://app.snyk.io)
- View project snapshots, trends, and detailed vulnerability info

## 🚀 Future Pipelines

Additional workflows planned:

### Application Deployment
- **app-deploy.yml**: Deploy applications to AKS
- **helm-deploy.yml**: Helm chart deployment
- **kustomize-deploy.yml**: Kustomize-based deployment

### Infrastructure
- **bicep-validate.yml**: Bicep template validation
- **terraform-plan.yml**: Terraform planning (if migrated)

### Testing
- **integration-tests.yml**: End-to-end testing on AKS
- **performance-tests.yml**: Load and performance testing

### Quality
- **code-quality.yml**: SonarQube or similar analysis
- **license-check.yml**: Dependency license validation

## 📋 Workflow Template Structure

Standard workflow structure for this project:

```yaml
name: Workflow Name

on:
  push:
    branches: [ main, develop ]
  pull_request:
    branches: [ main, develop ]
  workflow_dispatch:

permissions:
  contents: read
  # Additional permissions as needed

jobs:
  job-name:
    name: Job Display Name
    runs-on: ubuntu-latest
    steps:
      - name: Checkout code
        uses: actions/checkout@v4
      
      # Additional steps
```

## 🔧 Configuration

### Secrets Required

| Secret | Description | Used By |
|--------|-------------|---------|
| `SNYK_TOKEN` | Snyk API token | snyk-security.yml |
| `AZURE_CREDENTIALS` | Azure service principal | Future deployment workflows |
| `ACR_USERNAME` | Azure Container Registry username | Future container workflows |
| `ACR_PASSWORD` | Azure Container Registry password | Future container workflows |

### Variables

Consider adding these as repository variables:
- `AKS_CLUSTER_NAME`: Name of your AKS cluster
- `AKS_RESOURCE_GROUP`: Resource group name
- `ACR_NAME`: Azure Container Registry name
- `ENVIRONMENT`: Deployment environment (dev, staging, prod)

## 📚 Documentation

Detailed documentation:
- **Snyk Integration**: [docs/snyk-integration.md](../docs/snyk-integration.md)
- **Quick Reference**: [docs/snyk-quick-reference.md](../docs/snyk-quick-reference.md)
- **Setup Checklist**: [docs/snyk-setup-checklist.md](../docs/snyk-setup-checklist.md)
- **Security Policy**: [SECURITY.md](../SECURITY.md)

## 🤝 Contributing

When adding new workflows:

1. **Follow naming convention**: `<purpose>-<action>.yml`
   - Examples: `app-deploy.yml`, `test-integration.yml`

2. **Include documentation**:
   - Add description in workflow file
   - Update this README
   - Document required secrets/variables

3. **Test thoroughly**:
   - Test on feature branch first
   - Use `workflow_dispatch` for manual testing
   - Verify on pull request before merging

4. **Security considerations**:
   - Use GitHub Secrets for sensitive data
   - Set minimal permissions
   - Pin action versions (use tags, not `@main`)
   - Enable Dependabot for Actions updates

## 🔍 Debugging Workflows

### Enable Debug Logging

Add repository secrets:
- `ACTIONS_RUNNER_DEBUG` = `true`
- `ACTIONS_STEP_DEBUG` = `true`

### Common Issues

**Workflow not triggering:**
- Check workflow is in `.github/workflows/` directory
- Verify YAML syntax: Use [YAML validator](https://www.yamllint.com/)
- Check branch protection rules

**Permission denied:**
- Review workflow `permissions` section
- Check repository settings → Actions → General → Workflow permissions

**Secrets not found:**
- Verify secret name matches exactly (case-sensitive)
- Check secret is added at repository level (not environment)
- Ensure secret is not expired

## 📊 Monitoring

### Workflow Status Badges

Add to README:
```markdown
[![Snyk Security](https://github.com/YOUR-ORG/YOUR-REPO/actions/workflows/snyk-security.yml/badge.svg)](https://github.com/YOUR-ORG/YOUR-REPO/actions/workflows/snyk-security.yml)
```

### Notifications

Configure in GitHub:
- Repository → Settings → Notifications
- Personal → Settings → Notifications → Actions

### Metrics

Track in GitHub Insights:
- Actions usage minutes
- Workflow success/failure rates
- Average execution time

## 🛠️ Best Practices

1. **Use action versions**: Pin to specific versions for stability
2. **Cache dependencies**: Speed up builds with caching
3. **Fail fast**: Set up early validation steps
4. **Parallel jobs**: Run independent tasks concurrently
5. **Conditional execution**: Use `if` conditions to skip unnecessary steps
6. **Reusable workflows**: Create composite actions for common tasks
7. **Security scanning**: Always include security checks in CI/CD

## 📞 Support

For issues with workflows:
- Check [GitHub Actions documentation](https://docs.github.com/en/actions)
- Review [workflow syntax reference](https://docs.github.com/en/actions/reference/workflow-syntax-for-github-actions)
- Open discussion in repository
- Check action marketplace for updated versions

---

**Last Updated**: October 9, 2025

