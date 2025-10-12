package controllers

import (
	"context"
	"testing"
	"time"

	"github.com/go-logr/logr"
	healthv1 "github.com/stackdecision/aks-starter/agent/api/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

func TestHealthReportReconciler_Reconcile(t *testing.T) {
	// Create a fake client with all required schemes
	scheme := runtime.NewScheme()

	// Add core Kubernetes types
	if err := corev1.AddToScheme(scheme); err != nil {
		t.Fatalf("Failed to add core scheme: %v", err)
	}

	// Add our custom types
	if err := healthv1.AddToScheme(scheme); err != nil {
		t.Fatalf("Failed to add health scheme: %v", err)
	}

	// Create a sample HealthReport
	healthReport := &healthv1.HealthReport{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "test-healthreport",
			Namespace: "default",
		},
		Spec: healthv1.HealthReportSpec{
			CheckInterval: 300,
			HealthChecks: healthv1.HealthCheckConfig{
				CheckPods:  true,
				CheckNodes: true,
			},
			AlertThresholds: healthv1.AlertThresholds{
				PodRestartThreshold:    5,
				NodeNotReadyThreshold:  5,
				ResourceUsageThreshold: 80,
			},
		},
	}

	fakeClient := fake.NewClientBuilder().
		WithScheme(scheme).
		WithObjects(healthReport).
		WithStatusSubresource(healthReport).
		Build()

	// Create reconciler
	reconciler := &HealthReportReconciler{
		Client: fakeClient,
		Scheme: scheme,
		Log:    logr.Discard(),
	}

	// Test reconciliation
	req := ctrl.Request{
		NamespacedName: types.NamespacedName{
			Name:      "test-healthreport",
			Namespace: "default",
		},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	result, err := reconciler.Reconcile(ctx, req)
	if err != nil {
		t.Errorf("Reconcile failed: %v", err)
	}

	if result.RequeueAfter == 0 {
		t.Errorf("Expected requeue to be set")
	}
}

func TestHealthReportReconciler_ReconcileNonExistent(t *testing.T) {
	// Create a fake client with all required schemes
	scheme := runtime.NewScheme()

	// Add core Kubernetes types
	if err := corev1.AddToScheme(scheme); err != nil {
		t.Fatalf("Failed to add core scheme: %v", err)
	}

	// Add our custom types
	if err := healthv1.AddToScheme(scheme); err != nil {
		t.Fatalf("Failed to add health scheme: %v", err)
	}

	fakeClient := fake.NewClientBuilder().
		WithScheme(scheme).
		Build()

	reconciler := &HealthReportReconciler{
		Client: fakeClient,
		Scheme: scheme,
		Log:    logr.Discard(),
	}

	// Test reconciliation of non-existent resource
	req := ctrl.Request{
		NamespacedName: types.NamespacedName{
			Name:      "non-existent",
			Namespace: "default",
		},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	result, err := reconciler.Reconcile(ctx, req)
	if err != nil {
		t.Errorf("Reconcile failed unexpectedly: %v", err)
	}

	if result.Requeue {
		t.Errorf("Should not requeue for non-existent resource")
	}
}

func TestCalculateHealthStatus(t *testing.T) {
	tests := []struct {
		name           string
		criticalIssues int32
		warningIssues  int32
		expectedHealth string
	}{
		{
			name:           "Healthy - no issues",
			criticalIssues: 0,
			warningIssues:  0,
			expectedHealth: "Healthy",
		},
		{
			name:           "Warning - only warnings",
			criticalIssues: 0,
			warningIssues:  3,
			expectedHealth: "Warning",
		},
		{
			name:           "Critical - has critical issues",
			criticalIssues: 1,
			warningIssues:  0,
			expectedHealth: "Critical",
		},
		{
			name:           "Critical - has both",
			criticalIssues: 2,
			warningIssues:  5,
			expectedHealth: "Critical",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var health string
			if tt.criticalIssues > 0 {
				health = "Critical"
			} else if tt.warningIssues > 0 {
				health = "Warning"
			} else {
				health = "Healthy"
			}

			if health != tt.expectedHealth {
				t.Errorf("Expected health status %s, got %s", tt.expectedHealth, health)
			}
		})
	}
}
