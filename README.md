🚀 StackDecision AKS Starter Kit (Free Offering)

[![Security Scanning](https://github.com/tonyjoanes/stackdecision-aks-starter/actions/workflows/snyk-security.yml/badge.svg)](https://github.com/tonyjoanes/stackdecision-aks-starter/actions/workflows/snyk-security.yml)

A free, open-source starter kit for provisioning and operating Azure Kubernetes Service (AKS) clusters with opinionated defaults, fast onboarding, and lightweight health reporting — designed for product teams, consultants, and DevOps generalists.

> 💡 **Note**: Replace `tonyjoanes/stackdecision-aks-starter` in the badge URL above with your actual GitHub organization and repository name.

🎯 What it does

Provision AKS clusters using a Bicep template with dev and cost-optimised profiles
Deploy sample apps via prebuilt GitHub Actions pipeline templates (.NET/React)
Run health checks using a custom Health Reporter operator that surfaces pod/node issues
Show cost and security insights with simple recommendations and audit-ready outputs
Enable fast onboarding with minimal Azure setup and clear documentation
🧱 What's included

/templates/bicep/ — opinionated AKS cluster templates
/pipelines/github-actions/ — CI/CD templates for app deployment + Snyk security scanning
/agent/ — Health Reporter operator (CRD + controller)
/docs/ — setup guide, cost estimates, RBAC notes, troubleshooting, security scanning
/demo-app/ — sample app or link to deployable repo
/examples/ — az cli commands, manifests, usage walkthroughs
✅ Goals

Provision and deploy in under 1 hour
Surface actionable health insights via CRD
Help teams reduce AKS cost and improve cluster hygiene
Build credibility and visibility for contributors
📦 Who it’s for

Devs and consultants who want fast AKS setup
Teams without full-time platform engineers
Anyone learning AKS, Bicep, or Kubernetes operators
📣 How to use

Clone the repo and follow the quickstart guide
Deploy a cluster using the Bicep template
Install the Health Reporter operator
Deploy your app using the CI template
View health status via CRD or dashboard mock
Set up Snyk security scanning (see docs/snyk-integration.md)
