package main

import (
	"testing"

	healthv1 "github.com/stackdecision/aks-starter/agent/api/v1"
	"k8s.io/apimachinery/pkg/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
)

func TestSchemeSetup(t *testing.T) {
	testScheme := runtime.NewScheme()

	// Test adding client-go scheme
	if err := clientgoscheme.AddToScheme(testScheme); err != nil {
		t.Fatalf("Failed to add client-go scheme: %v", err)
	}

	// Test adding health v1 scheme
	if err := healthv1.AddToScheme(testScheme); err != nil {
		t.Fatalf("Failed to add health v1 scheme: %v", err)
	}

	// Verify the scheme has our CRD registered
	gvk := healthv1.GroupVersion.WithKind("HealthReport")
	types := testScheme.KnownTypes(healthv1.GroupVersion)

	if _, ok := types["HealthReport"]; !ok {
		t.Error("HealthReport not registered in scheme")
	}

	if _, ok := types["HealthReportList"]; !ok {
		t.Error("HealthReportList not registered in scheme")
	}

	t.Logf("Registered types: %v", types)
	t.Logf("GroupVersionKind: %v", gvk)
}

func TestMainPackageImports(t *testing.T) {
	// This test ensures all required packages are importable
	// If this compiles, imports are correct
	t.Log("All imports successful")
}
