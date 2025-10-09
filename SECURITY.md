# Security Policy

## Supported Versions

This project is currently in active development. Security updates are provided for the latest version on the `main` branch.

| Version | Supported          |
| ------- | ------------------ |
| main    | :white_check_mark: |
| < main  | :x:                |

## Security Scanning

This project uses [Snyk](https://snyk.io) for automated security scanning:

- **Code Analysis (SAST)**: Static analysis for security vulnerabilities
- **Dependency Scanning (SCA)**: Known vulnerabilities in Go modules
- **Container Scanning**: Docker image vulnerability detection
- **Infrastructure as Code**: Bicep template security checks

Scans run automatically on:
- Every push to `main` or `develop` branches
- Pull requests
- Weekly scheduled scans (Mondays at 9:00 AM UTC)

## Reporting a Vulnerability

We take security vulnerabilities seriously. If you discover a security issue, please follow these steps:

### 1. DO NOT Disclose Publicly

Please do not open a public GitHub issue for security vulnerabilities.

### 2. Report Privately

Send security reports to: **[your-security-email@example.com]**

Include:
- Description of the vulnerability
- Steps to reproduce
- Potential impact
- Suggested fix (if available)

### 3. Response Timeline

- **Initial Response**: Within 48 hours
- **Status Update**: Within 7 days
- **Fix Timeline**: Depends on severity
  - Critical: 24-48 hours
  - High: 7 days
  - Medium: 30 days
  - Low: Best effort

### 4. Disclosure Policy

We follow coordinated vulnerability disclosure:
- We'll work with you to understand and fix the issue
- We'll credit you in the security advisory (unless you prefer anonymity)
- We'll publicly disclose after the fix is released
- We'll provide advance notice before disclosure

## Security Best Practices

### For Contributors

1. **Keep Dependencies Updated**
   - Regularly update Go modules
   - Monitor Snyk alerts for dependency vulnerabilities
   - Review and test updates before merging

2. **Code Review**
   - All code changes require review
   - Security-sensitive changes require additional scrutiny
   - Check Snyk scan results before merging PRs

3. **Secrets Management**
   - Never commit secrets, tokens, or credentials
   - Use GitHub Secrets for CI/CD
   - Use Azure Key Vault for production secrets

4. **Container Security**
   - Use minimal base images
   - Scan images before deployment
   - Keep base images updated

### For Users

1. **Cluster Security**
   - Enable Azure AD integration for RBAC
   - Use workload identity for pod authentication
   - Follow principle of least privilege
   - Keep Kubernetes version updated

2. **Network Security**
   - Use network policies to restrict pod communication
   - Enable Azure Firewall for egress filtering (production)
   - Use private endpoints for Azure services

3. **Monitoring**
   - Enable Azure Monitor for AKS
   - Set up alerts for security events
   - Review Snyk dashboard regularly

## Known Security Considerations

### Development vs Production

This starter kit is optimized for **development environments**. For production:

1. **Upgrade AKS SKU**: Use Standard or Premium tier
2. **Enable Additional Features**:
   - Azure Policy for Kubernetes
   - Azure Defender for Kubernetes
   - Container Insights
   - Confidential computing (if needed)

3. **Network Security**:
   - Use private clusters
   - Enable network policies
   - Add Azure Firewall

4. **Access Control**:
   - Enforce Azure AD authentication
   - Use just-in-time access
   - Enable audit logging

### Third-Party Dependencies

We rely on several third-party components:
- Kubernetes/AKS (Microsoft)
- Controller Runtime (Kubernetes SIG)
- Various Go modules

Security of these components is managed:
- Regular dependency updates
- Automated vulnerability scanning via Snyk
- Following upstream security advisories

## Security Features

### Built-in Security

✅ **AKS Security**
- OIDC issuer enabled
- Workload identity support
- Azure AD RBAC (optional)
- Azure CNI overlay networking

✅ **Code Security**
- Snyk code scanning
- Dependency vulnerability scanning
- Container image scanning
- IaC security checks

✅ **CI/CD Security**
- GitHub Actions secrets management
- SARIF integration for security alerts
- Automated security checks on PRs

### Planned Enhancements

🔄 **Future Security Features**
- Signed container images
- SBOM (Software Bill of Materials) generation
- Runtime security monitoring
- Advanced threat detection

## Compliance

This project provides a foundation for compliance with:
- **CIS Kubernetes Benchmark**: Follow hardening guides
- **Azure Security Baseline**: Use recommended AKS configurations
- **SOC 2 / ISO 27001**: Audit trail and access controls available

**Note**: This starter kit is not certified for specific compliance standards. Users are responsible for implementing additional controls as needed.

## Security Updates

Security updates are announced via:
- GitHub Security Advisories
- Release notes
- Repository README

Subscribe to repository notifications to stay informed.

## Questions?

For security questions (non-vulnerability):
- Open a GitHub Discussion
- Tag with `security` label
- See [docs/snyk-integration.md](docs/snyk-integration.md) for scanning details

---

**Last Updated**: October 9, 2025

