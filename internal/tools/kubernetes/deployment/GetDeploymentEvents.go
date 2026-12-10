package deployment

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	clientset "k8s.io/client-go/kubernetes"
)

type DeploymentEventInfo struct {
	Type           string `json:"type"`
	Reason         string `json:"reason"`
	Message        string `json:"message"`
	Count          int32  `json:"count"`
	FirstTimestamp string `json:"firstTimestamp,omitempty"`
	LastTimestamp  string `json:"lastTimestamp,omitempty"`
}

type DeploymentEventsTool struct {
	Client clientset.Interface
}

type DeploymentEventsInput struct {
	Namespace      string `json:"namespace"`
	DeploymentName string `json:"deploymentName"`
}

func (d DeploymentEventsTool) Name() string {
	return "get_deployment_events"
}

func (d DeploymentEventsTool) Description() string {
	return `Get Kubernetes Events related to a specific Deployment.

Use this tool when you need to investigate events generated
during a Deployment rollout or when the Deployment is failing.

Required input:
{
    "namespace": "default",
    "deploymentName": "payment-service"
}

Returns:
- Event type (Normal or Warning)
- Event reason
- Event message
- Event count
- First and last observed timestamps

Use this tool to identify issues such as:
- FailedCreate
- FailedDelete
- ReplicaSet creation failures
- Deployment rollout problems

Use get_pod_events to investigate events related to individual Pods.`
}

func (d DeploymentEventsTool) Call(ctx context.Context, input string) (string, error) {
	if d.Client == nil {
		return "", fmt.Errorf("kubernetes client is not initialized")
	}
	var params DeploymentEventsInput
	if err := json.Unmarshal([]byte(input), &params); err != nil {
		return "", fmt.Errorf("failed to parse input: %w", err)
	}
	if strings.TrimSpace(params.Namespace) == "" ||
		strings.TrimSpace(params.DeploymentName) == "" {
		return "", fmt.Errorf("namespace and deploymentName must be provided")
	}

	deployment, err := d.Client.AppsV1().Deployments(params.Namespace).Get(ctx, params.DeploymentName, metav1.GetOptions{})
	if err != nil {
		return "", fmt.Errorf("failed to get deployment: %w", err)
	}

	replicaSets, err := d.Client.AppsV1().ReplicaSets(params.Namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return "", fmt.Errorf("failed to list replica sets: %w", err)
	}
	ownedReplicaSets := make(map[string]bool)
	for _, rs := range replicaSets.Items {
		for _, ref := range rs.OwnerReferences {
			if ref.UID == deployment.UID {
				ownedReplicaSets[rs.Name] = true
				break
			}
		}
	}

	events, err := d.Client.CoreV1().Events(params.Namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return "", fmt.Errorf("failed to list events: %w", err)
	}
	response := make([]DeploymentEventInfo, 0)
	for _, event := range events.Items {
		owner := event.InvolvedObject
		matchesDeployment := owner.Kind == "Deployment" && owner.Name == deployment.Name
		matchesReplicaSet := owner.Kind == "ReplicaSet" && ownedReplicaSets[owner.Name]
		if !matchesDeployment && !matchesReplicaSet {
			continue
		}
		response = append(response, DeploymentEventInfo{
			Type:           event.Type,
			Reason:         event.Reason,
			Message:        event.Message,
			Count:          event.Count,
			FirstTimestamp: event.FirstTimestamp.String(),
			LastTimestamp:  event.LastTimestamp.String(),
		})
	}

	result, err := json.MarshalIndent(response, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal events: %w", err)
	}
	return string(result), nil
}
