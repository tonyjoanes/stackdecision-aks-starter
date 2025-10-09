# Snyk Integration Summary

## What Was Added

This document summarizes the Snyk security scanning integration added to the StackDecision AKS Starter Kit.

## 📦 Files Created

### Workflows
- **`pipelines/github-actions/snyk-security.yml`**
  - Comprehensive GitHub Actions workflow
  - 5 jobs: Code, Dependencies, Container, IaC, Monitor
  - Runs on push, PR, schedule, and manual trigger
  - Uploads results to GitHub Security tab via SARIF

### Configuration
- **`.snyk`**
  - Snyk policy file for project-specific settings
  - Vulnerability ignore rules with expiry dates
  - Exclude patterns for test files
  - Language-specific configuration

- **`.gitignore`**
  - Ignores Snyk cache and temporary files
  - Standard ignore patterns for Go, Docker, IDE files

- **`.github/dependabot.yml`**
  - Automated dependency update configuration
  - Weekly updates for Go modules
  - Monthly updates for GitHub Actions
  - Docker base image updates

### Documentation
- **`docs/snyk-integration.md`** (Main Guide)
  - Comprehensive setup instructions
  - Configuration options
  - Troubleshooting guide
  - Best practices

- **`docs/snyk-quick-reference.md`**
  - CLI command reference
  - Common use cases
  - Tips and tricks

- **`docs/snyk-setup-checklist.md`**
  - Step-by-step setup validation
  - Team onboarding checklist
  - Maintenance schedule

- **`SECURITY.md`**
  - Security policy for the project
  - Vulnerability reporting process
  - Security best practices
  - Compliance information

### Scripts
- **`scripts/snyk-local-scan.sh`** (Linux/Mac)
  - Automated local security scanning
  - Runs all scan types: Code, Dependencies, Container, IaC
  - Colored output and progress indicators

- **`scripts/snyk-local-scan.ps1`** (Windows)
  - Windows PowerShell version of local scan script
  - Same functionality as bash version

## 🔍 Scan Coverage

### 1. **Code Analysis (SAST)**
- **What**: Static code analysis for security vulnerabilities
- **Target**: All source code (Go, Bicep, etc.)
- **Severity**: High and Critical only
- **Output**: SARIF to GitHub Code Scanning

### 2. **Open Source Dependencies (SCA)**
- **What**: Known vulnerabilities in Go modules
- **Target**: `agent/go.mod` and dependencies
- **Severity**: Medium and above
- **Output**: SARIF to GitHub Code Scanning

### 3. **Container Security**
- **What**: Vulnerabilities in Docker images
- **Target**: `agent/Dockerfile` and resulting image
- **Severity**: High and Critical only
- **Output**: SARIF to GitHub Code Scanning

### 4. **Infrastructure as Code (IaC)**
- **What**: Misconfigurations in Bicep templates
- **Target**: `templates/bicep/` directory
- **Severity**: Medium and above
- **Output**: SARIF to GitHub Code Scanning

### 5. **Monitoring**
- **What**: Continuous tracking of main branch
- **Target**: Go modules in `agent/`
- **Frequency**: On every push to main
- **Output**: Snyk dashboard snapshot

## ⚡ Trigger Conditions

The workflow runs on:

1. **Push to main or develop** → Full scan + monitoring
2. **Pull request** → Full scan (no monitoring)
3. **Weekly schedule** → Monday 9:00 AM UTC
4. **Manual dispatch** → On-demand via GitHub Actions UI

## 🎯 Quick Start

### For GitHub Users

1. **Get Snyk Account**
   ```
   Sign up at https://snyk.io (free tier available)
   ```

2. **Add Token to GitHub**
   ```
   Settings → Secrets → Actions → New secret
   Name: SNYK_TOKEN
   Value: <your-snyk-api-token>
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
   - Check Actions tab for workflow run
   - Check Security tab for scan results

### For Local Development

1. **Install Snyk CLI**
   ```bash
   npm install -g snyk
   ```

2. **Authenticate**
   ```bash
   snyk auth
   ```

3. **Run Scan**
   ```bash
   # Linux/Mac
   ./scripts/snyk-local-scan.sh
   
   # Windows
   .\scripts\snyk-local-scan.ps1
   ```

## 📊 Viewing Results

### GitHub Security Tab
1. Navigate to repository → Security → Code scanning alerts
2. Filter by tool: "Snyk"
3. Review alerts with severity, description, remediation

### Snyk Dashboard
1. Login to [app.snyk.io](https://app.snyk.io)
2. Find project under "Projects"
3. View detailed vulnerability info
4. Track trends over time

## 🛠️ Customization

### Adjust Severity Thresholds

Edit `pipelines/github-actions/snyk-security.yml`:

```yaml
# More strict (only critical)
args: --severity-threshold=critical

# Less strict (all issues)
args: --severity-threshold=low
```

### Ignore Specific Vulnerabilities

Edit `.snyk`:

```yaml
ignore:
  SNYK-GO-PACKAGE-123456:
    - '*':
        reason: 'Not exploitable in our context'
        expires: '2025-12-31T00:00:00.000Z'
```

### Exclude Directories

Edit `.snyk`:

```yaml
exclude:
  global:
    - vendor/
    - '**/testdata/**'
```

## 💰 Cost Considerations

**Free Tier Includes:**
- Unlimited tests for public repositories
- 200 container tests/month
- 300 IaC tests/month
- 100 dependency tests/month (private repos)

**This Project's Usage (Estimated):**
- ~4 scans per week (push + PR + scheduled) = 16/month
- Each scan = 4 jobs (Code, Deps, Container, IaC)
- Total: ~64 scans/month (well within free tier for public repos)

## 🔒 Security Best Practices

✅ **DO:**
- Store `SNYK_TOKEN` in GitHub Secrets only
- Review security alerts regularly
- Fix high/critical issues promptly
- Update dependencies weekly
- Run local scans before committing

❌ **DON'T:**
- Commit tokens to repository
- Ignore all vulnerabilities without review
- Disable security checks to merge faster
- Skip dependency updates
- Share API tokens

## 📚 Documentation Links

- **Main Guide**: [docs/snyk-integration.md](snyk-integration.md)
- **Quick Reference**: [docs/snyk-quick-reference.md](snyk-quick-reference.md)
- **Setup Checklist**: [docs/snyk-setup-checklist.md](snyk-setup-checklist.md)
- **Security Policy**: [SECURITY.md](../SECURITY.md)

## 🤝 Contributing

When contributing to this project:

1. Run local Snyk scans before committing
2. Address high/critical vulnerabilities in PR
3. Document any ignored vulnerabilities
4. Update security docs if adding scan types

## 📞 Support

- **Issues**: GitHub Issues
- **Discussions**: GitHub Discussions  
- **Snyk Support**: [support.snyk.io](https://support.snyk.io)
- **Documentation**: [docs.snyk.io](https://docs.snyk.io)

## 🎉 What's Next?

After setup is complete:

- [ ] Enable required status checks for PRs
- [ ] Configure automated fix PRs from Snyk
- [ ] Set up Slack/email notifications
- [ ] Add Snyk badge to README
- [ ] Train team on security practices
- [ ] Schedule monthly security reviews

---

**Last Updated**: October 9, 2025  
**Version**: 1.0  
**Maintained By**: StackDecision Team

