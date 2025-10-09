# Snyk Security Scanning Integration

This project uses Snyk for comprehensive security scanning across code, dependencies, containers, and infrastructure.

## 🔍 What Gets Scanned

### 1. **Code Analysis** (SAST)
- Static analysis of Go code in the `/agent` directory
- Identifies security vulnerabilities and code quality issues
- Detects common security anti-patterns

### 2. **Open Source Dependencies** (SCA)
- Scans Go modules for known vulnerabilities
- Checks dependencies in `go.mod` and `go.sum`
- Provides upgrade recommendations

### 3. **Container Security**
- Scans Docker images for vulnerabilities
- Checks base images and installed packages
- Identifies outdated or vulnerable dependencies

### 4. **Infrastructure as Code** (IaC)
- Scans Bicep templates for misconfigurations
- Identifies security issues in AKS configurations
- Checks network policies and RBAC settings

## 🚀 Setup Instructions

### Prerequisites
1. A Snyk account (free tier available at [snyk.io](https://snyk.io))
2. GitHub repository with Actions enabled

### Step 1: Get Your Snyk API Token
1. Log in to [Snyk](https://app.snyk.io)
2. Navigate to **Account Settings** → **General**
3. Copy your API token (or generate a new one)

### Step 2: Add Snyk Token to GitHub Secrets
1. Go to your GitHub repository
2. Navigate to **Settings** → **Secrets and variables** → **Actions**
3. Click **New repository secret**
4. Name: `SNYK_TOKEN`
5. Value: Paste your Snyk API token
6. Click **Add secret**

### Step 3: Enable GitHub Code Scanning
1. Go to **Settings** → **Code security and analysis**
2. Enable **Code scanning**
3. Results will appear in the **Security** tab

### Step 4: Move Workflow to .github/workflows
The Snyk workflow is currently in `pipelines/github-actions/`. To activate it:

```bash
mkdir -p .github/workflows
cp pipelines/github-actions/snyk-security.yml .github/workflows/
git add .github/workflows/snyk-security.yml
git commit -m "Add Snyk security scanning"
git push
```

## 📊 Viewing Results

### GitHub Security Tab
- Navigate to the **Security** tab in your repository
- Click **Code scanning alerts** to see Snyk findings
- Each alert includes severity, description, and remediation advice

### Snyk Dashboard
- Log in to [app.snyk.io](https://app.snyk.io)
- View your project under **Projects**
- See detailed vulnerability information and fix recommendations
- Track vulnerability trends over time

## 🔧 Configuration

### Severity Thresholds
Edit `.github/workflows/snyk-security.yml` to adjust severity thresholds:
- `--severity-threshold=low` - Report all vulnerabilities
- `--severity-threshold=medium` - Report medium and above (default for IaC)
- `--severity-threshold=high` - Report only high and critical (default for code & containers)

### Excluding Files or Vulnerabilities
Edit `.snyk` file to:
- Ignore specific vulnerabilities (with expiry dates)
- Exclude directories from scanning
- Configure language-specific settings

Example:
```yaml
ignore:
  SNYK-GO-SOMEPACKAGE-12345:
    - '*':
        reason: 'False positive - not exploitable in our use case'
        expires: '2025-12-31T00:00:00.000Z'
```

## 📅 Scan Schedule

The workflow runs:
- **On every push** to `main` or `develop` branches
- **On pull requests** targeting `main` or `develop`
- **Weekly** on Mondays at 9:00 AM UTC (scheduled scan)
- **Manually** via workflow dispatch

### Monitoring Mode
On pushes to `main`, Snyk creates a project snapshot for continuous monitoring:
- Track new vulnerabilities in dependencies
- Get email alerts for newly discovered issues
- View historical vulnerability data

## 🛠️ Troubleshooting

### Workflow Fails with "Invalid Token"
- Verify `SNYK_TOKEN` secret is set correctly in GitHub
- Check token hasn't expired in Snyk account settings
- Ensure token has appropriate permissions

### "No dependencies found"
- Ensure `go.mod` and `go.sum` exist in the agent directory
- Run `go mod download` locally to verify dependencies

### Container Scan Fails
- Check Dockerfile syntax in `agent/Dockerfile`
- Verify Docker build succeeds locally
- Ensure sufficient disk space in GitHub Actions runner

### IaC Scan Finds No Files
- Verify Bicep files exist in `templates/bicep/`
- Check file permissions and `.gitignore` settings

## 🔐 Security Best Practices

1. **Never commit the Snyk token** to your repository
2. **Review all security alerts** regularly
3. **Set up Slack/email notifications** in Snyk dashboard
4. **Use branch protection rules** to require security scans before merge
5. **Keep dependencies up to date** using Snyk's automated PRs

## 📚 Additional Resources

- [Snyk Documentation](https://docs.snyk.io/)
- [Snyk GitHub Actions](https://github.com/snyk/actions)
- [Snyk Go Documentation](https://docs.snyk.io/scan-applications/snyk-open-source/snyk-open-source-supported-languages-and-package-managers/snyk-for-golang)
- [SARIF Format](https://docs.github.com/en/code-security/code-scanning/integrating-with-code-scanning/sarif-support-for-code-scanning)

## 💰 Cost Considerations

The free tier of Snyk includes:
- Unlimited tests for open source projects
- Up to 200 container tests/month
- Up to 300 IaC tests/month
- Limited to 100 open source dependency tests/month for private repos

For private repositories with heavy usage, consider upgrading to a paid plan.

## 🤝 Contributing

When adding new dependencies or infrastructure:
1. Run local Snyk scans before committing
2. Address high/critical vulnerabilities before PR
3. Document any ignored vulnerabilities in `.snyk` file
4. Update this documentation if adding new scan types

