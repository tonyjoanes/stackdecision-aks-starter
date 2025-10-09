# Snyk Setup Checklist

Use this checklist to ensure your Snyk security scanning is properly configured.

## 🎯 Initial Setup

### 1. Snyk Account
- [ ] Created Snyk account at [snyk.io](https://snyk.io)
- [ ] Verified email address
- [ ] Logged in to [app.snyk.io](https://app.snyk.io)

### 2. API Token
- [ ] Navigated to Account Settings → General
- [ ] Copied or generated new API token
- [ ] Stored token securely (password manager)

### 3. GitHub Integration
- [ ] Added `SNYK_TOKEN` to GitHub repository secrets
- [ ] Verified secret is accessible in Actions settings
- [ ] Enabled GitHub Advanced Security (if private repo)

## 📋 Workflow Configuration

### 4. GitHub Actions Setup
- [ ] Created `.github/workflows/` directory
- [ ] Copied `snyk-security.yml` from `pipelines/github-actions/`
- [ ] Committed and pushed workflow file
- [ ] Verified workflow appears in Actions tab

### 5. Workflow Validation
- [ ] Triggered manual workflow run (Actions → Snyk Security Scan → Run workflow)
- [ ] Checked all jobs completed successfully:
  - [ ] Snyk Code Analysis
  - [ ] Snyk Open Source Dependencies
  - [ ] Snyk Container Scan
  - [ ] Snyk Infrastructure as Code
  - [ ] Snyk Monitor (on main branch only)
- [ ] Reviewed SARIF upload to Code Scanning

### 6. Code Scanning Setup
- [ ] Enabled Code scanning in repository settings
- [ ] Verified alerts appear in Security tab
- [ ] Configured notification preferences

## 🔧 Local Development

### 7. Install Snyk CLI
- [ ] Installed Snyk CLI (`npm install -g snyk`)
- [ ] Verified installation (`snyk --version`)
- [ ] Authenticated CLI (`snyk auth`)

### 8. Local Scanning Scripts
- [ ] Made scripts executable (Linux/Mac: `chmod +x scripts/snyk-local-scan.sh`)
- [ ] Ran local scan successfully
- [ ] Reviewed scan results
- [ ] Fixed or ignored found vulnerabilities

### 9. Pre-commit Integration (Optional)
- [ ] Installed pre-commit hooks framework
- [ ] Configured Snyk in `.pre-commit-config.yaml`
- [ ] Tested pre-commit hook

## 📊 Configuration Files

### 10. Policy Configuration
- [ ] Reviewed `.snyk` policy file
- [ ] Customized exclude patterns if needed
- [ ] Added project-specific ignore rules
- [ ] Set expiry dates for ignored vulnerabilities

### 11. Git Configuration
- [ ] Verified `.gitignore` includes Snyk cache files
- [ ] Ensured no Snyk tokens in repository
- [ ] Committed `.snyk` policy file

## 🔄 Continuous Monitoring

### 12. Snyk Dashboard
- [ ] Found project in Snyk dashboard
- [ ] Configured email notifications
- [ ] Set up Slack integration (optional)
- [ ] Reviewed project settings

### 13. Scheduled Scans
- [ ] Verified weekly scan schedule (Mondays 9 AM UTC)
- [ ] Enabled monitoring on main branch
- [ ] Configured scan frequency if needed

### 14. PR Checks
- [ ] Enabled required status checks for Snyk
- [ ] Configured branch protection rules
- [ ] Tested Snyk scan on sample PR
- [ ] Verified PR blocking on high severity issues

## 🛡️ Security Practices

### 15. Team Training
- [ ] Shared Snyk documentation with team
- [ ] Reviewed quick reference guide
- [ ] Explained severity thresholds
- [ ] Demonstrated how to fix vulnerabilities

### 16. Response Process
- [ ] Defined SLAs for vulnerability fixes
  - [ ] Critical: 24-48 hours
  - [ ] High: 7 days
  - [ ] Medium: 30 days
  - [ ] Low: Best effort
- [ ] Assigned security champion
- [ ] Created escalation process

### 17. Documentation
- [ ] Updated README with Snyk badge
- [ ] Documented ignore policy
- [ ] Created runbook for common issues
- [ ] Added security contact information

## 📈 Optimization

### 18. Fine-tuning
- [ ] Adjusted severity thresholds based on needs
- [ ] Configured custom policies
- [ ] Excluded false positives
- [ ] Optimized scan frequency

### 19. Advanced Features
- [ ] Enabled Snyk PR automation
- [ ] Configured automated fix PRs
- [ ] Set up Snyk Container Monitor
- [ ] Integrated with issue tracker

### 20. Reporting
- [ ] Configured weekly security reports
- [ ] Set up dashboard for stakeholders
- [ ] Established metrics tracking
- [ ] Scheduled monthly reviews

## ✅ Final Validation

### Complete System Check
- [ ] Push to main triggers all scans
- [ ] PR creation triggers security checks
- [ ] Weekly scans run on schedule
- [ ] Alerts appear in GitHub Security tab
- [ ] Snyk dashboard shows project status
- [ ] Team receives notifications
- [ ] Local scans work for developers
- [ ] Documentation is up to date

## 📝 Notes

**Date Completed**: _______________

**Completed By**: _______________

**Issues Encountered**: 
- 
- 
- 

**Custom Configuration**: 
- 
- 
- 

## 🆘 Troubleshooting

If any item fails, refer to:
- [Snyk Integration Guide](snyk-integration.md)
- [Snyk Quick Reference](snyk-quick-reference.md)
- [GitHub Discussions](https://github.com/stackdecision/aks-starter/discussions)
- [Snyk Support](https://support.snyk.io)

## 📅 Maintenance Schedule

- **Weekly**: Review new vulnerabilities
- **Monthly**: Update dependency policies
- **Quarterly**: Review ignored vulnerabilities
- **Annually**: Rotate Snyk API tokens

---

**Next Review Date**: _______________

