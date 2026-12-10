package deployment

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	clientset "k8s.io/client-go/kubernetes"
)

type DeploymentConditionInfo struct {
	Type    string `json:"type"`
	Status  string `json:"status"`
	Reason  string `json:"reason,omitempty"`
	Message string `json:"message,omitempty"`
}

type DeploymentStatus struct {
	DeploymentName      string                    `json:"name"`
	Namespace           string                    `json:"namespace"`
	ObservedGeneration  int64                     `json:"observedGeneration"`
	Replicas            int32                     `json:"replicas"`
	UpdatedReplicas     int32                     `json:"updatedReplicas"`
	ReadyReplicas       int32                     `json:"readyReplicas"`
	AvailableReplicas   int32                     `json:"availableReplicas"`
	UnavailableReplicas int32                     `json:"unavailableReplicas"`
	Conditions          []DeploymentConditionInfo `json:"conditions"`
}

type DeploymentStatusTool struct {
	Client clientset.Interface
}

type DeploymentStatusInput struct {
	Namespace      string `json:"namespace"`
	DeploymentName string `json:"deploymentName"`
}

func (d DeploymentStatusTool) Name() string {
	return "get_deployment_status"
}

func (d DeploymentStatusTool) Description() string {
	return `Get the runtime status and health of a specific Kubernetes Deployment.

Use this tool when you need to investigate whether a Deployment
is healthy, whether its Pods are ready, or whether a rollout is progressing or failing.

Required input:
{
    "namespace": "default",
    "deploymentName": "payment-service"
}

Returns:
- Deployment name and namespace
- Observed generation
- Current replica count
- Updated replicas
- Ready replicas
- Available replicas
- Unavailable replicas
- Deployment conditions, including their status, reason, and message

Use get_deployment_info when you need the desired configuration,
such as replica settings, update strategy, selectors, container images,
or resource requests and limits.

Use get_deployment_events to investigate the underlying causes
of Deployment problems.`
}

func (d DeploymentStatusTool) Call(ctx context.Context, input string) (string, error) {
	if d.Client == nil {
		return "", fmt.Errorf("kubernetes client is not initialized")
	}
	var params DeploymentStatusInput
	if err := json.Unmarshal([]byte(input), &params); err != nil {
		return "", fmt.Errorf("failed to parse input: %w", err)
	}

	if strings.TrimSpace(params.Namespace) == "" ||
		strings.TrimSpace(params.DeploymentName) == "" {
		return "", fmt.Errorf("namespace and deploymentName must be provided")
	}
	deployment, err := d.Client.AppsV1().Deployments(params.Namespace).Get(ctx, params.DeploymentName, metav1.GetOptions{})
	if err != nil {
		return "", fmt.Errorf("failed to get deployment status: %w", err)
	}
	conditions := make([]DeploymentConditionInfo, 0, len(deployment.Status.Conditions))
	for _, condition := range deployment.Status.Conditions {
		conditions = append(conditions, DeploymentConditionInfo{
			Type:    string(condition.Type),
			Status:  string(condition.Status),
			Reason:  condition.Reason,
			Message: condition.Message,
		})
	}
	response := DeploymentStatus{
		DeploymentName:      deployment.Name,
		Namespace:           deployment.Namespace,
		ObservedGeneration:  deployment.Status.ObservedGeneration,
		Replicas:            deployment.Status.Replicas,
		UpdatedReplicas:     deployment.Status.UpdatedReplicas,
		ReadyReplicas:       deployment.Status.ReadyReplicas,
		AvailableReplicas:   deployment.Status.AvailableReplicas,
		UnavailableReplicas: deployment.Status.UnavailableReplicas,
		Conditions:          conditions,
	}
	responseJSON, err := json.MarshalIndent(response, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal deployment status: %w", err)
	}
	return string(responseJSON), nil
}
