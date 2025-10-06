package controllers

import (
	"context"
	"fmt"
	"time"

	"github.com/go-logr/logr"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/controller-runtime/pkg/predicate"

	healthv1 "github.com/stackdecision/aks-starter/agent/api/v1"
)

// HealthReportReconciler reconciles a HealthReport object
type HealthReportReconciler struct {
	client.Client
	Scheme *runtime.Scheme
	Log    logr.Logger
}

//+kubebuilder:rbac:groups=health.stackdecision.io,resources=healthreports,verbs=get;list;watch;create;update;patch;delete
//+kubebuilder:rbac:groups=health.stackdecision.io,resources=healthreports/status,verbs=get;update;patch
//+kubebuilder:rbac:groups=health.stackdecision.io,resources=healthreports/finalizers,verbs=update
//+kubebuilder:rbac:groups="",resources=pods,verbs=get;list;watch
//+kubebuilder:rbac:groups="",resources=nodes,verbs=get;list;watch
//+kubebuilder:rbac:groups="",resources=services,verbs=get;list;watch
//+kubebuilder:rbac:groups="",resources=persistentvolumeclaims,verbs=get;list;watch

// Reconcile is part of the main kubernetes reconciliation loop
func (r *HealthReportReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := r.Log.WithValues("healthreport", req.NamespacedName)

	// Fetch the HealthReport instance
	var healthReport healthv1.HealthReport
	if err := r.Get(ctx, req.NamespacedName, &healthReport); err != nil {
		if errors.IsNotFound(err) {
			log.Info("HealthReport resource not found. Ignoring since object must be deleted.")
			return ctrl.Result{}, nil
		}
		log.Error(err, "Failed to get HealthReport")
		return ctrl.Result{}, err
	}

	// Check if this is a periodic reconciliation or immediate
	shouldReconcile := r.shouldReconcileNow(&healthReport)
	if !shouldReconcile {
		// Schedule next reconciliation
		nextCheck := time.Duration(healthReport.Spec.CheckInterval) * time.Second
		return ctrl.Result{RequeueAfter: nextCheck}, nil
	}

	log.Info("Starting health check reconciliation")

	// Perform health checks
	healthSummary, issues, err := r.performHealthChecks(ctx, &healthReport)
	if err != nil {
		log.Error(err, "Failed to perform health checks")
		return ctrl.Result{}, err
	}

	// Determine overall health
	overallHealth := r.determineOverallHealth(healthSummary, issues)

	// Update status
	now := metav1.Now()
	healthReport.Status.LastCheckTime = &now
	healthReport.Status.OverallHealth = overallHealth
	healthReport.Status.HealthSummary = healthSummary
	healthReport.Status.Issues = issues
	healthReport.Status.ObservedGeneration = healthReport.Generation

	// Update the status
	if err := r.Status().Update(ctx, &healthReport); err != nil {
		log.Error(err, "Failed to update HealthReport status")
		return ctrl.Result{}, err
	}

	log.Info("Health check completed",
		"overallHealth", overallHealth,
		"totalPods", healthSummary.TotalPods,
		"healthyPods", healthSummary.HealthyPods,
		"totalNodes", healthSummary.TotalNodes,
		"healthyNodes", healthSummary.HealthyNodes,
		"criticalIssues", healthSummary.CriticalIssues,
		"warningIssues", healthSummary.WarningIssues)

	// Schedule next reconciliation
	nextCheck := time.Duration(healthReport.Spec.CheckInterval) * time.Second
	return ctrl.Result{RequeueAfter: nextCheck}, nil
}

// shouldReconcileNow determines if we should perform health checks now
func (r *HealthReportReconciler) shouldReconcileNow(healthReport *healthv1.HealthReport) bool {
	// Always reconcile if this is the first time or if enough time has passed
	if healthReport.Status.LastCheckTime == nil {
		return true
	}

	checkInterval := time.Duration(healthReport.Spec.CheckInterval) * time.Second
	timeSinceLastCheck := time.Since(healthReport.Status.LastCheckTime.Time)

	return timeSinceLastCheck >= checkInterval
}

// performHealthChecks runs all configured health checks
func (r *HealthReportReconciler) performHealthChecks(ctx context.Context, healthReport *healthv1.HealthReport) (healthv1.HealthSummary, []healthv1.HealthIssue, error) {
	var summary healthv1.HealthSummary
	var issues []healthv1.HealthIssue

	// Check pods if enabled
	if healthReport.Spec.HealthChecks.CheckPods {
		podSummary, podIssues, err := r.checkPods(ctx, healthReport)
		if err != nil {
			return summary, issues, fmt.Errorf("failed to check pods: %w", err)
		}
		summary.TotalPods = podSummary.TotalPods
		summary.HealthyPods = podSummary.HealthyPods
		summary.UnhealthyPods = podSummary.UnhealthyPods
		issues = append(issues, podIssues...)
	}

	// Check nodes if enabled
	if healthReport.Spec.HealthChecks.CheckNodes {
		nodeSummary, nodeIssues, err := r.checkNodes(ctx, healthReport)
		if err != nil {
			return summary, issues, fmt.Errorf("failed to check nodes: %w", err)
		}
		summary.TotalNodes = nodeSummary.TotalNodes
		summary.HealthyNodes = nodeSummary.HealthyNodes
		summary.UnhealthyNodes = nodeSummary.UnhealthyNodes
		issues = append(issues, nodeIssues...)
	}

	// Check services if enabled
	if healthReport.Spec.HealthChecks.CheckServices {
		serviceIssues, err := r.checkServices(ctx, healthReport)
		if err != nil {
			return summary, issues, fmt.Errorf("failed to check services: %w", err)
		}
		issues = append(issues, serviceIssues...)
	}

	// Check PVCs if enabled
	if healthReport.Spec.HealthChecks.CheckPVCs {
		pvcIssues, err := r.checkPVCs(ctx, healthReport)
		if err != nil {
			return summary, issues, fmt.Errorf("failed to check PVCs: %w", err)
		}
		issues = append(issues, pvcIssues...)
	}

	// Count issues by severity
	for _, issue := range issues {
		if issue.Severity == "Critical" {
			summary.CriticalIssues++
		} else if issue.Severity == "Warning" {
			summary.WarningIssues++
		}
	}

	return summary, issues, nil
}

// checkPods performs health checks on pods
func (r *HealthReportReconciler) checkPods(ctx context.Context, healthReport *healthv1.HealthReport) (healthv1.HealthSummary, []healthv1.HealthIssue, error) {
	var summary healthv1.HealthSummary
	var issues []healthv1.HealthIssue

	// List pods
	podList := &corev1.PodList{}
	listOptions := &client.ListOptions{}

	// Filter by namespace if specified
	if healthReport.Spec.TargetNamespace != "" {
		listOptions.Namespace = healthReport.Spec.TargetNamespace
	}

	if err := r.List(ctx, podList, listOptions); err != nil {
		return summary, issues, err
	}

	summary.TotalPods = int32(len(podList.Items))

	for _, pod := range podList.Items {
		// Skip completed pods
		if pod.Status.Phase == corev1.PodSucceeded {
			summary.HealthyPods++
			continue
		}

		// Check pod health
		isHealthy, issue := r.assessPodHealth(&pod, healthReport)
		if isHealthy {
			summary.HealthyPods++
		} else {
			summary.UnhealthyPods++
			if issue != nil {
				issues = append(issues, *issue)
			}
		}
	}

	return summary, issues, nil
}

// assessPodHealth determines if a pod is healthy and returns any issues
func (r *HealthReportReconciler) assessPodHealth(pod *corev1.Pod, healthReport *healthv1.HealthReport) (bool, *healthv1.HealthIssue) {
	// Check if pod is running
	if pod.Status.Phase != corev1.PodRunning {
		issue := &healthv1.HealthIssue{
			Type:      "Pod",
			Name:      pod.Name,
			Namespace: pod.Namespace,
			Severity:  "Warning",
			Message:   fmt.Sprintf("Pod is in %s phase", pod.Status.Phase),
			FirstSeen: metav1.Now(),
			LastSeen:  metav1.Now(),
			Count:     1,
		}
		return false, issue
	}

	// Check container restarts
	for _, containerStatus := range pod.Status.ContainerStatuses {
		if containerStatus.RestartCount > int32(healthReport.Spec.AlertThresholds.PodRestartThreshold) {
			severity := "Warning"
			if containerStatus.RestartCount > int32(healthReport.Spec.AlertThresholds.PodRestartThreshold*2) {
				severity = "Critical"
			}

			issue := &healthv1.HealthIssue{
				Type:      "Pod",
				Name:      pod.Name,
				Namespace: pod.Namespace,
				Severity:  severity,
				Message:   fmt.Sprintf("Container %s has restarted %d times", containerStatus.Name, containerStatus.RestartCount),
				FirstSeen: metav1.Now(),
				LastSeen:  metav1.Now(),
				Count:     int32(containerStatus.RestartCount),
			}
			return false, issue
		}

		// Check if container is ready
		if !containerStatus.Ready {
			issue := &healthv1.HealthIssue{
				Type:      "Pod",
				Name:      pod.Name,
				Namespace: pod.Namespace,
				Severity:  "Warning",
				Message:   fmt.Sprintf("Container %s is not ready", containerStatus.Name),
				FirstSeen: metav1.Now(),
				LastSeen:  metav1.Now(),
				Count:     1,
			}
			return false, issue
		}
	}

	return true, nil
}

// checkNodes performs health checks on nodes
func (r *HealthReportReconciler) checkNodes(ctx context.Context, healthReport *healthv1.HealthReport) (healthv1.HealthSummary, []healthv1.HealthIssue, error) {
	var summary healthv1.HealthSummary
	var issues []healthv1.HealthIssue

	// List nodes
	nodeList := &corev1.NodeList{}
	if err := r.List(ctx, nodeList); err != nil {
		return summary, issues, err
	}

	summary.TotalNodes = int32(len(nodeList.Items))

	for _, node := range nodeList.Items {
		// Check node health
		isHealthy, issue := r.assessNodeHealth(&node, healthReport)
		if isHealthy {
			summary.HealthyNodes++
		} else {
			summary.UnhealthyNodes++
			if issue != nil {
				issues = append(issues, *issue)
			}
		}
	}

	return summary, issues, nil
}

// assessNodeHealth determines if a node is healthy and returns any issues
func (r *HealthReportReconciler) assessNodeHealth(node *corev1.Node, healthReport *healthv1.HealthReport) (bool, *healthv1.HealthIssue) {
	// Check node conditions
	for _, condition := range node.Status.Conditions {
		if condition.Type == corev1.NodeReady {
			if condition.Status != corev1.ConditionTrue {
				severity := "Warning"
				if condition.Reason == "KubeletNotReady" {
					severity = "Critical"
				}

				issue := &healthv1.HealthIssue{
					Type:      "Node",
					Name:      node.Name,
					Namespace: "",
					Severity:  severity,
					Message:   fmt.Sprintf("Node is not ready: %s", condition.Message),
					FirstSeen: metav1.Now(),
					LastSeen:  metav1.Now(),
					Count:     1,
				}
				return false, issue
			}
		}
	}

	return true, nil
}

// checkServices performs health checks on services (placeholder)
func (r *HealthReportReconciler) checkServices(ctx context.Context, healthReport *healthv1.HealthReport) ([]healthv1.HealthIssue, error) {
	// TODO: Implement service health checks
	return []healthv1.HealthIssue{}, nil
}

// checkPVCs performs health checks on persistent volume claims (placeholder)
func (r *HealthReportReconciler) checkPVCs(ctx context.Context, healthReport *healthv1.HealthReport) ([]healthv1.HealthIssue, error) {
	// TODO: Implement PVC health checks
	return []healthv1.HealthIssue{}, nil
}

// determineOverallHealth determines the overall health status
func (r *HealthReportReconciler) determineOverallHealth(summary healthv1.HealthSummary, issues []healthv1.HealthIssue) string {
	// If there are critical issues, cluster is critical
	if summary.CriticalIssues > 0 {
		return "Critical"
	}

	// If there are warning issues, cluster has warnings
	if summary.WarningIssues > 0 {
		return "Warning"
	}

	// If we have unhealthy resources, cluster has warnings
	if summary.UnhealthyPods > 0 || summary.UnhealthyNodes > 0 {
		return "Warning"
	}

	return "Healthy"
}

// SetupWithManager sets up the controller with the Manager.
func (r *HealthReportReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&healthv1.HealthReport{}).
		WithEventFilter(predicate.Funcs{
			CreateFunc: func(e event.CreateEvent) bool {
				return true
			},
			UpdateFunc: func(e event.UpdateEvent) bool {
				// Only reconcile if spec changed
				oldObj := e.ObjectOld.(*healthv1.HealthReport)
				newObj := e.ObjectNew.(*healthv1.HealthReport)
				return oldObj.Spec != newObj.Spec
			},
			DeleteFunc: func(e event.DeleteEvent) bool {
				return false
			},
			GenericFunc: func(e event.GenericEvent) bool {
				return false
			},
		}).
		Complete(r)
}
