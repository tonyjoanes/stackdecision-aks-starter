package v1

import (
	"testing"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestHealthReportSpec_Validation(t *testing.T) {
	tests := []struct {
		name    string
		spec    HealthReportSpec
		isValid bool
	}{
		{
			name: "Valid spec with all fields",
			spec: HealthReportSpec{
				CheckInterval: 300,
				HealthChecks: HealthCheckConfig{
					CheckPods:     true,
					CheckNodes:    true,
					CheckServices: true,
					CheckPVCs:     true,
				},
				AlertThresholds: AlertThresholds{
					PodRestartThreshold:    5,
					NodeNotReadyThreshold:  5,
					ResourceUsageThreshold: 80,
				},
			},
			isValid: true,
		},
		{
			name: "Valid spec with minimal fields",
			spec: HealthReportSpec{
				CheckInterval: 60,
				HealthChecks: HealthCheckConfig{
					CheckPods:  true,
					CheckNodes: true,
				},
				AlertThresholds: AlertThresholds{
					PodRestartThreshold: 5,
				},
			},
			isValid: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Basic validation - just ensure the struct can be created
			if tt.spec.CheckInterval < 0 {
				t.Errorf("CheckInterval should not be negative")
			}
		})
	}
}

func TestHealthReport_DeepCopy(t *testing.T) {
	original := &HealthReport{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "test",
			Namespace: "default",
		},
		Spec: HealthReportSpec{
			CheckInterval: 300,
			HealthChecks: HealthCheckConfig{
				CheckPods:  true,
				CheckNodes: true,
			},
			AlertThresholds: AlertThresholds{
				PodRestartThreshold: 5,
			},
		},
		Status: HealthReportStatus{
			OverallHealth: "Healthy",
			HealthSummary: HealthSummary{
				TotalPods:   10,
				HealthyPods: 10,
			},
		},
	}

	// Test DeepCopy
	copied := original.DeepCopy()
	if copied == nil {
		t.Fatal("DeepCopy returned nil")
		return // Redundant but makes staticcheck happy
	}

	if copied.Name != original.Name {
		t.Errorf("Name not copied correctly: got %s, want %s", copied.Name, original.Name)
	}

	if copied.Spec.CheckInterval != original.Spec.CheckInterval {
		t.Errorf("CheckInterval not copied correctly")
	}

	// Modify copy and ensure original is unchanged
	copied.Spec.CheckInterval = 600
	if original.Spec.CheckInterval == 600 {
		t.Error("Modifying copy affected original")
	}
}

func TestHealthReportList_DeepCopy(t *testing.T) {
	original := &HealthReportList{
		Items: []HealthReport{
			{
				ObjectMeta: metav1.ObjectMeta{
					Name: "test1",
				},
			},
			{
				ObjectMeta: metav1.ObjectMeta{
					Name: "test2",
				},
			},
		},
	}

	copied := original.DeepCopy()
	if copied == nil {
		t.Fatal("DeepCopy returned nil")
		return // Redundant but makes staticcheck happy
	}

	if len(copied.Items) != len(original.Items) {
		t.Errorf("Items length not copied correctly: got %d, want %d", len(copied.Items), len(original.Items))
	}
}

func TestHealthIssue_Fields(t *testing.T) {
	now := metav1.Now()
	issue := HealthIssue{
		Type:      "Pod",
		Name:      "test-pod",
		Namespace: "default",
		Severity:  "Critical",
		Message:   "Pod is crashing",
		FirstSeen: now,
		LastSeen:  now,
		Count:     5,
	}

	if issue.Type != "Pod" {
		t.Errorf("Type not set correctly")
	}

	if issue.Severity != "Critical" {
		t.Errorf("Severity not set correctly")
	}

	if issue.Count != 5 {
		t.Errorf("Count not set correctly")
	}
}
