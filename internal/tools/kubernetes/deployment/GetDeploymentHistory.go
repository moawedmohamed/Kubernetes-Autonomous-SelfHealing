package deployment

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	clientset "k8s.io/client-go/kubernetes"
)

type ContainerImages struct {
	Name  string `json:"name"`
	Image string `json:"image"`
}
type DeploymentRevision struct {
	Revision   int64             `json:"revision"`
	ReplicaSet string            `json:"replicaSet"`
	Images     []ContainerImages `json:"images"`
	Replicas   int32             `json:"replicas"`

	DesiredReplicas int32  `json:"desiredReplicas"`
	ActualReplicas  int32  `json:"actualReplicas"`
	ReadyReplicas   int32  `json:"readyReplicas"`
	ChangeCause     string `json:"changeCause,omitempty"`
}
type DeploymentHistoryData struct {
	DeploymentName  string               `json:"deploymentName"`
	Namespace       string               `json:"namespace"`
	CurrentRevision int64                `json:"currentRevision"`
	Revisions       []DeploymentRevision `json:"revisions"`
}
type DeploymentHistory struct {
	Client clientset.Interface
}
type DeploymentHistoryInput struct {
	Namespace      string `json:"namespace"`
	DeploymentName string `json:"deploymentName"`
}

func (d *DeploymentHistory) Name() string {
	return "get_deployment_history"
}

func (d *DeploymentHistory) Description() string {
	return `Retrieves the rollout history of a Kubernetes Deployment.

			Use this tool when the user asks about previous deployments, rollout
			revisions, deployment versions, or wants to investigate changes made
			to a Deployment over time.

			It provides information about available revisions, including their
			revision numbers, container images, and change causes when available.

			Use this tool to understand the Deployment's previous states and
			identify which version was deployed in a specific revision.

			This is a read-only operation. It does not modify or roll back the Deployment.`
}

func (d *DeploymentHistory) Call(ctx context.Context, input string) (string, error) {
	if d.Client == nil {
		return "", fmt.Errorf("kubernetes client is not initialized")
	}
	var params DeploymentHistoryInput
	if err := json.Unmarshal([]byte(input), &params); err != nil {
		return "", fmt.Errorf("failed to parse input: %w", err)
	}
	if params.Namespace == "" || params.DeploymentName == "" {
		return "", fmt.Errorf("namespace and deploymentName are required")
	}
	deployment, err := d.Client.AppsV1().Deployments(params.Namespace).Get(ctx, params.DeploymentName, metav1.GetOptions{})
	if err != nil {
		return "", fmt.Errorf("failed to get deployment details: %w", err)
	}
	replicaset, err := d.Client.AppsV1().ReplicaSets(params.Namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return "", fmt.Errorf("failed to list replica sets: %w", err)
	}
	revisionStr, exists := deployment.Annotations["deployment.kubernetes.io/revision"]
	if !exists {
		return "", fmt.Errorf("deployment revision annotation not found")
	}

	currentRevision, err := strconv.ParseInt(revisionStr, 10, 64)
	if err != nil {
		return "", fmt.Errorf("failed to parse current revision: %w", err)
	}
	historyData := DeploymentHistoryData{
		DeploymentName:  deployment.Name,
		Namespace:       deployment.Namespace,
		CurrentRevision: currentRevision,
		Revisions:       []DeploymentRevision{},
	}

	for _, rs := range replicaset.Items {
		if !metav1.IsControlledBy(&rs, deployment) {
			continue
		}
		revisionStr, exists := rs.Annotations["deployment.kubernetes.io/revision"]
		if !exists {
			continue
		}

		revision, err := strconv.ParseInt(revisionStr, 10, 64)
		if err != nil {
			continue
		}
		var desiredReplicas int32

		if rs.Spec.Replicas != nil {
			desiredReplicas = *rs.Spec.Replicas
		}
		item := DeploymentRevision{
			Revision:      revision,
			ReplicaSet:    rs.Name,
			Images:        []ContainerImages{},
			Replicas:      desiredReplicas,
			ReadyReplicas: rs.Status.ReadyReplicas,
			ChangeCause:   rs.Annotations["kubernetes.io/change-cause"],
		}
		for _, container := range rs.Spec.Template.Spec.Containers {
			item.Images = append(item.Images, ContainerImages{
				Name:  container.Name,
				Image: container.Image,
			})
		}
		historyData.Revisions = append(historyData.Revisions, item)

	}
	sort.Slice(historyData.Revisions, func(i, j int) bool {
		return historyData.Revisions[i].Revision <
			historyData.Revisions[j].Revision
	})
	data, err := json.Marshal(historyData)
	if err != nil {
		return "", fmt.Errorf("failed to marshal deployment history data: %w", err)
	}
	return string(data), nil
}
