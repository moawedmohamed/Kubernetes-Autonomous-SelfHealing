package cluster

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"k8s.io/client-go/rest"
)

var testKubeconfig = strings.Join([]string{
	"apiVersion: v1",
	"kind: Config",
	"clusters:",
	"- name: test",
	"  cluster:",
	"    server: https://127.0.0.1:6443",
	"contexts:",
	"- name: test",
	"  context:",
	"    cluster: test",
	"    user: test",
	"current-context: test",
	"users:",
	"- name: test",
	"  user: {}",
	"",
}, "\n")

func TestNewClientsFromConfigCreatesKubernetesAndMetricsClients(t *testing.T) {
	config := &rest.Config{Host: "https://127.0.0.1:6443"}

	clients, err := NewClientsFromConfig(config)
	if err != nil {
		t.Fatalf("NewClientsFromConfig() error = %v", err)
	}
	if clients == nil {
		t.Fatal("NewClientsFromConfig() returned nil clients")
	}
	if clients.Kubernetes == nil {
		t.Error("Kubernetes client is nil")
	}
	if clients.Metrics == nil {
		t.Error("Metrics client is nil")
	}
}

func TestNewClientsFromConfigNilConfig(t *testing.T) {
	clients, err := NewClientsFromConfig(nil)
	if err == nil {
		t.Fatal("NewClientsFromConfig(nil) error = nil, want error")
	}
	if clients != nil {
		t.Errorf("NewClientsFromConfig(nil) = %v, want nil", clients)
	}
}

func TestNewClientsFromConfigInvalidHost(t *testing.T) {
	config := &rest.Config{Host: "://invalid"}

	if _, err := NewClientsFromConfig(config); err == nil {
		t.Fatal("NewClientsFromConfig(invalid host) error = nil, want error")
	}
}

func TestNewClientsUsesKubeconfigFallback(t *testing.T) {
	t.Setenv("KUBERNETES_SERVICE_HOST", "")
	t.Setenv("KUBERNETES_SERVICE_PORT", "")
	t.Setenv("KUBECONFIG", writeTestKubeconfig(t))

	clients, err := NewClients()
	if err != nil {
		t.Fatalf("NewClients() error = %v", err)
	}
	if clients.Kubernetes == nil {
		t.Error("Kubernetes client is nil")
	}
	if clients.Metrics == nil {
		t.Error("Metrics client is nil")
	}
}

func TestNewClientReturnsKubernetesClient(t *testing.T) {
	t.Setenv("KUBERNETES_SERVICE_HOST", "")
	t.Setenv("KUBERNETES_SERVICE_PORT", "")
	t.Setenv("KUBECONFIG", writeTestKubeconfig(t))

	client, err := NewClient()
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	if client == nil {
		t.Fatal("NewClient() returned nil client")
	}
}

func writeTestKubeconfig(t *testing.T) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "config")
	if err := os.WriteFile(path, []byte(testKubeconfig), 0o600); err != nil {
		t.Fatalf("write kubeconfig: %v", err)
	}
	return path
}
