package services

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	clientset "k8s.io/client-go/kubernetes"
)

type GetService struct {
	Client clientset.Interface
}

type GetServiceInput struct {
	Namespace   string `json:"namespace"`
	ServiceName string `json:"serviceName"`
}

func (t GetService) Name() string {
	return "get_service"
}

func (t GetService) Description() string {
	return `Get a Kubernetes Service by name.

Use this tool when you need to inspect a Service's type, cluster IP,
external endpoints, ports, or selector.

Required input:
{
    "namespace": "default",
    "serviceName": "payment-service"
}

Returns:
- Service name and namespace
- Service type (ClusterIP, NodePort, LoadBalancer)
- Cluster IP and external IPs
- Ports
- Pod selector`
}

func (t GetService) Call(ctx context.Context, input string) (string, error) {
	if t.Client == nil {
		return "", fmt.Errorf("kubernetes client is not initialized")
	}
	var params GetServiceInput
	if err := json.Unmarshal([]byte(input), &params); err != nil {
		return "", fmt.Errorf("failed to parse input: %w", err)
	}
	if strings.TrimSpace(params.Namespace) == "" ||
		strings.TrimSpace(params.ServiceName) == "" {
		return "", fmt.Errorf("namespace and serviceName must be provided")
	}
	service, err := t.Client.CoreV1().Services(params.Namespace).Get(ctx, params.ServiceName, metav1.GetOptions{})
	if err != nil {
		return "", fmt.Errorf("failed to get service: %w", err)
	}
	serviceJSON, err := json.MarshalIndent(service, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal service: %w", err)
	}
	return string(serviceJSON), nil
}
