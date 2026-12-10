package deployment

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	clientset "k8s.io/client-go/kubernetes"
)

type ContainerInfo struct {
	Name      string       `json:"name"`
	Image     string       `json:"image"`
	Resources ResourceInfo `json:"resources"`
}

type ResourceInfo struct {
	CPURequest    string `json:"cpuRequest,omitempty"`
	CPULimit      string `json:"cpuLimit,omitempty"`
	MemoryRequest string `json:"memoryRequest,omitempty"`
	MemoryLimit   string `json:"memoryLimit,omitempty"`
}

type DeploymentDetails struct {
	Name       string                `json:"name"`
	Namespace  string                `json:"namespace"`
	Replicas   *int32                `json:"replicas"`
	Strategy   string                `json:"strategy"`
	Selector   *metav1.LabelSelector `json:"selector"`
	Containers []ContainerInfo       `json:"containers"`
}

type DeploymentInfoTool struct {
	Client clientset.Interface
}

type DeploymentInfoInput struct {
	Namespace      string `json:"namespace"`
	DeploymentName string `json:"deploymentName"`
}

func (d DeploymentInfoTool) Name() string {
	return "get_deployment_info"
}

func (d DeploymentInfoTool) Description() string {
	return `Get configuration details of a specific Kubernetes Deployment.

Use this tool when you need to investigate a Deployment configuration,
such as its replica settings, update strategy, pod selector, or container configuration.

Required input:
{
    "namespace": "default",
    "deploymentName": "payment-service"
}

Returns:
- Deployment name and namespace
- Desired replicas
- Deployment strategy
- Pod selector
- Container names and images
- Container resource requests and limits

Use get_deployment_status when you need the actual health,
availability, rollout progress, or conditions of a Deployment.`
}

func (d DeploymentInfoTool) Call(ctx context.Context, input string) (string, error) {
	if d.Client == nil {
		return "", fmt.Errorf("kubernetes client is not initialized")
	}
	var params DeploymentInfoInput
	if err := json.Unmarshal([]byte(input), &params); err != nil {
		return "", fmt.Errorf("failed to parse input: %w", err)
	}

	if strings.TrimSpace(params.Namespace) == "" ||
		strings.TrimSpace(params.DeploymentName) == "" {
		return "", fmt.Errorf("namespace and deploymentName must be provided")
	}
	deployment, err := d.Client.AppsV1().Deployments(params.Namespace).Get(ctx, params.DeploymentName, metav1.GetOptions{})
	if err != nil {
		return "", fmt.Errorf("failed to get deployment details: %w", err)
	}
	details := DeploymentDetails{
		Name:       deployment.Name,
		Namespace:  deployment.Namespace,
		Replicas:   deployment.Spec.Replicas,
		Strategy:   string(deployment.Spec.Strategy.Type),
		Selector:   deployment.Spec.Selector,
		Containers: make([]ContainerInfo, len(deployment.Spec.Template.Spec.Containers)),
	}
	for i, container := range deployment.Spec.Template.Spec.Containers {
		resources := container.Resources
		details.Containers[i] = ContainerInfo{
			Name:  container.Name,
			Image: container.Image,
			Resources: ResourceInfo{
				CPURequest:    quantityString(resources.Requests.Cpu()),
				CPULimit:      quantityString(resources.Limits.Cpu()),
				MemoryRequest: quantityString(resources.Requests.Memory()),
				MemoryLimit:   quantityString(resources.Limits.Memory()),
			},
		}
	}
	deploymentDetails, err := json.MarshalIndent(details, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal deployment details: %w", err)
	}
	return string(deploymentDetails), nil
}

func quantityString(q *resource.Quantity) string {
	if q == nil || q.IsZero() {
		return ""
	}
	return q.String()
}
