package v1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// HealthReportSpec defines the desired state of HealthReport
type HealthReportSpec struct {
	// TargetNamespace specifies which namespace to monitor (empty means all namespaces)
	// +optional
	TargetNamespace string `json:"targetNamespace,omitempty"`

	// CheckInterval defines how often to perform health checks (in seconds)
	// +kubebuilder:default=300
	// +kubebuilder:validation:Minimum=60
	// +kubebuilder:validation:Maximum=3600
	CheckInterval int32 `json:"checkInterval,omitempty"`

	// HealthChecks defines what to check for
	HealthChecks HealthCheckConfig `json:"healthChecks"`

	// AlertThresholds defines when to mark resources as unhealthy
	AlertThresholds AlertThresholds `json:"alertThresholds"`
}

// HealthCheckConfig defines what health checks to perform
type HealthCheckConfig struct {
	// CheckPods enables pod health monitoring
	// +kubebuilder:default=true
	CheckPods bool `json:"checkPods,omitempty"`

	// CheckNodes enables node health monitoring
	// +kubebuilder:default=true
	CheckNodes bool `json:"checkNodes,omitempty"`

	// CheckServices enables service health monitoring
	// +kubebuilder:default=false
	CheckServices bool `json:"checkServices,omitempty"`

	// CheckPVCs enables persistent volume claim monitoring
	// +kubebuilder:default=false
	CheckPVCs bool `json:"checkPVCs,omitempty"`
}

// AlertThresholds defines thresholds for health alerts
type AlertThresholds struct {
	// PodRestartThreshold defines how many pod restarts trigger an alert
	// +kubebuilder:default=5
	PodRestartThreshold int32 `json:"podRestartThreshold,omitempty"`

	// NodeNotReadyThreshold defines how long a node can be NotReady before alerting (in minutes)
	// +kubebuilder:default=5
	NodeNotReadyThreshold int32 `json:"nodeNotReadyThreshold,omitempty"`

	// ResourceUsageThreshold defines CPU/Memory usage percentage that triggers alerts
	// +kubebuilder:default=80
	ResourceUsageThreshold int32 `json:"resourceUsageThreshold,omitempty"`
}

// HealthReportStatus defines the observed state of HealthReport
type HealthReportStatus struct {
	// LastCheckTime is the timestamp of the last health check
	// +optional
	LastCheckTime *metav1.Time `json:"lastCheckTime,omitempty"`

	// OverallHealth represents the overall cluster health status
	// +kubebuilder:validation:Enum=Healthy;Warning;Critical
	OverallHealth string `json:"overallHealth"`

	// HealthSummary provides a summary of health metrics
	HealthSummary HealthSummary `json:"healthSummary"`

	// Issues contains a list of current health issues
	// +optional
	Issues []HealthIssue `json:"issues,omitempty"`

	// ObservedGeneration tracks the generation of the spec that was last processed
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`
}

// HealthSummary provides aggregate health metrics
type HealthSummary struct {
	// TotalPods is the total number of pods being monitored
	TotalPods int32 `json:"totalPods"`

	// HealthyPods is the number of healthy pods
	HealthyPods int32 `json:"healthyPods"`

	// UnhealthyPods is the number of unhealthy pods
	UnhealthyPods int32 `json:"unhealthyPods"`

	// TotalNodes is the total number of nodes being monitored
	TotalNodes int32 `json:"totalNodes"`

	// HealthyNodes is the number of healthy nodes
	HealthyNodes int32 `json:"healthyNodes"`

	// UnhealthyNodes is the number of unhealthy nodes
	UnhealthyNodes int32 `json:"unhealthyNodes"`

	// CriticalIssues is the count of critical issues
	CriticalIssues int32 `json:"criticalIssues"`

	// WarningIssues is the count of warning issues
	WarningIssues int32 `json:"warningIssues"`
}

// HealthIssue represents a specific health issue
type HealthIssue struct {
	// Type of the issue (Pod, Node, Service, etc.)
	Type string `json:"type"`

	// Name of the resource with the issue
	Name string `json:"name"`

	// Namespace of the resource (empty for cluster-scoped resources)
	// +optional
	Namespace string `json:"namespace,omitempty"`

	// Severity of the issue
	// +kubebuilder:validation:Enum=Warning;Critical
	Severity string `json:"severity"`

	// Message describes the issue
	Message string `json:"message"`

	// FirstSeen is when this issue was first detected
	FirstSeen metav1.Time `json:"firstSeen"`

	// LastSeen is when this issue was last detected
	LastSeen metav1.Time `json:"lastSeen"`

	// Count is how many times this issue has occurred
	Count int32 `json:"count"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Cluster
// +kubebuilder:printcolumn:name="Health",type="string",JSONPath=".status.overallHealth"
// +kubebuilder:printcolumn:name="Pods",type="string",JSONPath=".status.healthSummary.healthyPods + '/' + .status.healthSummary.totalPods"
// +kubebuilder:printcolumn:name="Nodes",type="string",JSONPath=".status.healthSummary.healthyNodes + '/' + .status.healthSummary.totalNodes"
// +kubebuilder:printcolumn:name="Issues",type="integer",JSONPath=".status.healthSummary.criticalIssues + .status.healthSummary.warningIssues"
// +kubebuilder:printcolumn:name="Age",type="date",JSONPath=".metadata.creationTimestamp"

// HealthReport is the Schema for the healthreports API
type HealthReport struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   HealthReportSpec   `json:"spec,omitempty"`
	Status HealthReportStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// HealthReportList contains a list of HealthReport
type HealthReportList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []HealthReport `json:"items"`
}

func init() {
	SchemeBuilder.Register(&HealthReport{}, &HealthReportList{})
}
