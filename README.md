# 🚀 StackDecision AKS Starter Kit

[![Build and Test](https://github.com/tonyjoanes/stackdecision-aks-starter/actions/workflows/build-and-test.yml/badge.svg)](https://github.com/tonyjoanes/stackdecision-aks-starter/actions/workflows/build-and-test.yml)
[![Security Scanning](https://github.com/tonyjoanes/stackdecision-aks-starter/actions/workflows/snyk-security.yml/badge.svg)](https://github.com/tonyjoanes/stackdecision-aks-starter/actions/workflows/snyk-security.yml)
[![Known Vulnerabilities](https://snyk.io/test/github/tonyjoanes/stackdecision-aks-starter/badge.svg)](https://snyk.io/test/github/tonyjoanes/stackdecision-aks-starter)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Azure](https://img.shields.io/badge/Azure-AKS-0078D4?logo=microsoft-azure)](https://azure.microsoft.com/en-us/services/kubernetes-service/)
[![Kubernetes](https://img.shields.io/badge/Kubernetes-Operator-326CE5?logo=kubernetes)](https://kubernetes.io/)

A free, open-source starter kit for provisioning and operating Azure Kubernetes Service (AKS) clusters with opinionated defaults, fast onboarding, and lightweight health reporting — designed for product teams, consultants, and DevOps generalists.

> 💡 **Note**: Replace `tonyjoanes/stackdecision-aks-starter` in the badge URL above with your actual GitHub organization and repository name.

---

## 🎯 What It Does

This starter kit helps you quickly set up production-ready AKS clusters with built-in best practices:

- ✅ **Provision AKS clusters** using Bicep templates with dev and cost-optimized profiles
- ✅ **Deploy sample apps** via prebuilt GitHub Actions pipeline templates (.NET/React)
- ✅ **Run health checks** using a custom Health Reporter operator that surfaces pod/node issues
- ✅ **Show cost and security insights** with simple recommendations and audit-ready outputs
- ✅ **Enable fast onboarding** with minimal Azure setup and clear documentation

---

## 🧱 What's Included

```
stackdecision-aks-starter/
├── templates/
│   └── bicep/              # Opinionated AKS cluster templates
│       ├── modules/        # Reusable Bicep modules (AKS, Network)
│       └── environments/   # Environment-specific configurations
├── pipelines/
│   └── github-actions/     # CI/CD templates for deployment + Snyk security
├── agent/                  # Health Reporter Kubernetes operator
│   ├── api/               # Custom Resource Definitions (CRDs)
│   ├── controllers/       # Reconciliation logic
│   └── config/            # RBAC and deployment configs
├── docs/                   # Complete documentation
│   ├── quickstart-guide.md
│   ├── snyk-integration.md
│   └── health-reporter-agent.md
├── demo-app/              # Sample application for testing
└── examples/              # Azure CLI commands and usage examples
```

---

## 🚀 Quick Start

> 💡 **Local Development**: You can also run the Health Reporter Operator on local Kubernetes clusters (Minikube, Kind, Docker Desktop, k3d). See [Local Kubernetes Setup Guide](docs/local-kubernetes-setup.md).

### Prerequisites

#### For Azure AKS (Production)
- **Azure Subscription** with contributor access
- **Azure CLI** installed and configured (`az login`)
- **kubectl** for Kubernetes management
- **GitHub Account** (for CI/CD pipelines)
- **Snyk Account** (optional, for security scanning)

#### For Local Development
- **Local Kubernetes** (Docker Desktop, Minikube, Kind, or k3d)
- **kubectl** for Kubernetes management
- **Docker** for building images

### 1. Clone the Repository

```bash
git clone https://github.com/tonyjoanes/stackdecision-aks-starter.git
cd stackdecision-aks-starter
```

### 2. Deploy AKS Cluster

```bash
cd templates/bicep
./deploy.ps1 -Environment dev
```

Or using Azure CLI directly:

```bash
az deployment group create \
  --resource-group rg-aks-dev \
  --template-file environments/dev/main.bicep \
  --parameters @environments/dev/parameters.dev.json
```

### 3. Install Health Reporter Operator

```bash
cd agent
kubectl apply -f config/crd/bases/health.stackdecision.io_healthreports.yaml
kubectl apply -f config/rbac/
kubectl apply -f config/manager/manager.yaml
```

### 4. Create a Health Report

```bash
kubectl apply -f config/samples/health_v1_healthreport.yaml
```

### 5. View Health Status

```bash
kubectl get healthreports
kubectl describe healthreport healthreport-sample
```

---

## 📚 Documentation

| Document | Description |
|----------|-------------|
| [📖 Quickstart Guide](docs/quickstart-guide.md) | Step-by-step setup instructions |
| [💻 Local Kubernetes Setup](docs/local-kubernetes-setup.md) | Run on Minikube, Kind, or Docker Desktop |
| [🏥 Health Reporter Agent](docs/health-reporter-agent.md) | Operator architecture and usage |
| [🔒 Snyk Integration](docs/snyk-integration.md) | Security scanning setup |
| [📋 Snyk Quick Reference](docs/snyk-quick-reference.md) | Common Snyk commands and workflows |
| [✅ Snyk Setup Checklist](docs/snyk-setup-checklist.md) | Complete setup validation |

---

## 🔐 Security Scanning

This project includes automated security scanning using **Snyk** to identify vulnerabilities in:

- 📝 **Code** - Static code analysis
- 📦 **Dependencies** - Open source vulnerabilities
- 🐳 **Containers** - Docker image scanning
- 🏗️ **Infrastructure** - Bicep/ARM template analysis

### Setup Snyk Scanning

1. Create a [Snyk account](https://snyk.io/)
2. Get your API token from [Account Settings](https://app.snyk.io/account)
3. Add the token as a GitHub secret named `SNYK_TOKEN`
4. The workflow will run automatically on push and pull requests

See [docs/snyk-integration.md](docs/snyk-integration.md) for detailed setup instructions.

---

## 🎯 Use Cases

### For Development Teams
- **Fast AKS provisioning** with sensible defaults
- **Health monitoring** without complex observability stacks
- **Cost optimization** with built-in recommendations

### For Consultants
- **Rapid client onboarding** with proven templates
- **Demonstrable expertise** in AKS and Kubernetes operators
- **Audit-ready documentation** and security scanning

### For Learning
- **Kubernetes operators** - Learn CRD development with Go (works on local K8s!)
- **Azure Bicep** - Infrastructure as Code best practices
- **CI/CD pipelines** - GitHub Actions workflow examples
- **Local development** - Test on Minikube, Kind, or Docker Desktop

---

## 📦 Key Components

### 1. Bicep Templates
Opinionated infrastructure templates for Azure resources:
- **Virtual Network** with multiple subnets
- **AKS Cluster** with system and user node pools
- **Azure Container Registry** for private images
- **Managed Identity** for secure access

### 2. Health Reporter Operator
A Kubernetes operator that monitors cluster health:
- Custom Resource Definition (CRD) for health reports
- Automated pod and node health checks
- Configurable alert thresholds
- Status reporting through Kubernetes API

### 3. CI/CD Pipelines
GitHub Actions workflows for:
- Application deployment
- Docker image building
- Security scanning with Snyk
- Infrastructure validation

---

## ✅ Goals

- ⏱️ **Provision and deploy in under 1 hour**
- 🔍 **Surface actionable health insights** via CRD
- 💰 **Help teams reduce AKS cost** and improve cluster hygiene
- 🌟 **Build credibility and visibility** for contributors

---

## 📦 Who It's For

- 👨‍💻 **Developers and consultants** who want fast AKS setup
- 👥 **Teams without full-time platform engineers**
- 📚 **Anyone learning AKS, Bicep, or Kubernetes operators**
- 🚀 **Startups and small teams** needing production-ready infrastructure

---

## 🛠️ Technology Stack

- **Infrastructure**: Azure Bicep, Azure CLI
- **Container Orchestration**: Azure Kubernetes Service (AKS)
- **Operator Framework**: Kubebuilder, controller-runtime
- **Programming**: Go 1.21+
- **CI/CD**: GitHub Actions
- **Security**: Snyk, Azure Security Center
- **Monitoring**: Custom Health Reporter CRD

---

## 🤝 Contributing

Contributions are welcome! Here's how you can help:

1. 🍴 Fork the repository
2. 🔧 Create a feature branch (`git checkout -b feature/amazing-feature`)
3. 💾 Commit your changes (`git commit -m 'Add amazing feature'`)
4. 📤 Push to the branch (`git push origin feature/amazing-feature`)
5. 🎉 Open a Pull Request

Please read our [Contributing Guidelines](CONTRIBUTING.md) for more details.

---

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

---

## 🙋 Support

- 📖 **Documentation**: Check the [docs/](docs/) folder
- 🐛 **Issues**: Report bugs via [GitHub Issues](https://github.com/tonyjoanes/stackdecision-aks-starter/issues)
- 💬 **Discussions**: Join the conversation in [GitHub Discussions](https://github.com/tonyjoanes/stackdecision-aks-starter/discussions)

---

## 🌟 Acknowledgments

- Built with [Kubebuilder](https://kubebuilder.io/)
- Inspired by best practices from the Kubernetes and Azure communities
- Security scanning powered by [Snyk](https://snyk.io/)

---

## 📊 Project Status

This project is actively maintained. Check the [changelog](CHANGELOG.md) for recent updates and the [roadmap](ROADMAP.md) for planned features.

---

**Made with ❤️ for the Azure and Kubernetes community**
