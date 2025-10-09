# Health Reporter Agent - Simple Guide

## What is the Health Reporter Agent?

The Health Reporter Agent is like a **health monitor for your Kubernetes cluster**. Think of it as a doctor that continuously checks your cluster's vital signs and tells you if anything is wrong.

## Why Do You Need It?

- **Early Warning System**: Catches problems before they become major issues
- **Automated Monitoring**: No need to manually check hundreds of pods and nodes
- **Clear Health Status**: Get a simple "Healthy", "Warning", or "Critical" status
- **Detailed Reports**: See exactly what's wrong and where

## How Does It Work?

### 1. **Watches Everything**
The agent continuously monitors:
- **Pods**: Are your applications running properly?
- **Nodes**: Are your servers healthy?
- **Services**: Are your network connections working?
- **Storage**: Are your persistent volumes okay?

### 2. **Checks for Problems**
It looks for common issues like:
- Pods that keep restarting
- Containers that aren't ready
- Nodes that are offline
- Resources running out of space

### 3. **Reports Health Status**
Gives you three simple status levels:
- 🟢 **Healthy**: Everything is working fine
- 🟡 **Warning**: Some issues detected, but not critical
- 🔴 **Critical**: Serious problems that need immediate attention

## What You Get

### Real-Time Health Dashboard
```bash
kubectl get healthreports
```
Shows you:
- Overall cluster health
- Number of healthy vs unhealthy pods/nodes
- Count of issues by severity

### Detailed Problem Reports
```bash
kubectl describe healthreport cluster-health-report
```
Tells you:
- Exactly which pods/nodes have problems
- What the specific issue is
- How long the problem has been happening
- How many times it occurred

## Example Health Report

```yaml
Status:
  Overall Health: Warning
  Health Summary:
    Total Pods: 15
    Healthy Pods: 13
    Unhealthy Pods: 2
    Total Nodes: 3
    Healthy Nodes: 3
    Critical Issues: 0
    Warning Issues: 2
  
  Issues:
  - Type: Pod
    Name: my-app-7d8f9
    Severity: Warning
    Message: Container web-server has restarted 6 times
    Count: 6
```

## Configuration Made Simple

### Basic Setup
```yaml
apiVersion: health.stackdecision.io/v1
kind: HealthReport
metadata:
  name: cluster-health-report
spec:
  # Check every 5 minutes
  checkInterval: 300
  
  # Monitor everything
  targetNamespace: ""
  
  # What to check
  healthChecks:
    checkPods: true      # Monitor applications
    checkNodes: true     # Monitor servers
    checkServices: false # Monitor network (optional)
    checkPVCs: false     # Monitor storage (optional)
  
  # When to alert
  alertThresholds:
    podRestartThreshold: 5        # Alert after 5 pod restarts
    nodeNotReadyThreshold: 5      # Alert after 5 minutes of node issues
    resourceUsageThreshold: 80    # Alert at 80% resource usage
```

### What Each Setting Does

| Setting | What It Does | Example |
|---------|--------------|---------|
| `checkInterval` | How often to check (seconds) | 300 = every 5 minutes |
| `targetNamespace` | Which namespace to monitor | Empty = all namespaces |
| `checkPods` | Monitor application health | true/false |
| `checkNodes` | Monitor server health | true/false |
| `podRestartThreshold` | Alert after X restarts | 5 = alert after 5 restarts |

## Common Use Cases

### 1. **Development Teams**
- Get notified when your app pods keep crashing
- Monitor resource usage before hitting limits
- Track deployment health

### 2. **DevOps Teams**
- Monitor cluster-wide health
- Get early warnings of infrastructure issues
- Track node health and capacity

### 3. **Support Teams**
- Quickly identify what's broken
- Get specific error messages
- Track issue duration and frequency

## Benefits

### ✅ **Proactive Monitoring**
- Catch issues before users notice
- Prevent cascading failures
- Reduce downtime

### ✅ **Clear Communication**
- Simple health status everyone understands
- Specific problem descriptions
- Actionable information

### ✅ **Cost Effective**
- Runs as a small pod in your cluster
- Minimal resource usage
- No external monitoring costs

### ✅ **Easy to Use**
- Works with standard kubectl commands
- Integrates with existing workflows
- No complex setup required

## Quick Start

1. **Deploy the Agent**:
   ```bash
   make install
   make deploy
   ```

2. **Create a Health Report**:
   ```bash
   kubectl apply -f config/samples/health_v1_healthreport.yaml
   ```

3. **Check Health**:
   ```bash
   kubectl get healthreports
   kubectl describe healthreport cluster-health-report
   ```

## What Makes It Special?

- **Kubernetes Native**: Built specifically for Kubernetes
- **Lightweight**: Minimal resource usage
- **Configurable**: Customize what to monitor and when to alert
- **Reliable**: Runs inside your cluster, no external dependencies
- **Open Source**: Free to use and modify

## Think of It As...

- **A Security Guard**: Watches your cluster 24/7
- **A Health Inspector**: Checks everything regularly
- **A Reporter**: Tells you what's happening
- **An Early Warning System**: Alerts you to problems

The Health Reporter Agent gives you peace of mind by continuously watching your cluster and keeping you informed about its health status in simple, actionable terms.
