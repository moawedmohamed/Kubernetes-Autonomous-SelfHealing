package deployment

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"

	appsv1 "k8s.io/api/apps/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	clientset "k8s.io/client-go/kubernetes"
)

type ReplicaSetInfo struct {
	Name              string            `json:"name"`
	Namespace         string            `json:"namespace"`
	Revision          int64             `json:"revision"`
	DesiredReplicas   int32             `json:"desiredReplicas"`
	CurrentReplicas   int32             `json:"currentReplicas"`
	ReadyReplicas     int32             `json:"readyReplicas"`
	AvailableReplicas int32             `json:"availableReplicas"`
	Images            []ContainerImages `json:"images"`
	ChangeCause       string            `json:"changeCause,omitempty"`
	CreatedAt         string            `json:"createdAt,omitempty"`
}

type GetReplicaSets struct {
	Client clientset.Interface
}

type GetReplicaSetsInput struct {
	Namespace      string `json:"namespace"`
	DeploymentName string `json:"deploymentName"`
	ReplicaSetName string `json:"replicaSetName,omitempty"`
}

func (d GetReplicaSets) Name() string {
	return "get_replicasets"
}

func (d GetReplicaSets) Description() string {
	return `Get the ReplicaSets that belong to a Kubernetes Deployment.

Use this tool when you need to inspect a Deployment's ReplicaSets, for example
to identify the current vs. old ReplicaSet, compare replica counts, or see which
container images each revision is running.

Required input:
{
    "namespace": "default",
    "deploymentName": "payment-service"
}

Optional input:
- "replicaSetName": return only that ReplicaSet (must be owned by the Deployment).

Returns for each ReplicaSet:
- Name and namespace
- Deployment revision (from the deployment.kubernetes.io/revision annotation)
- Desired, current, ready, and available replicas
- Container names and images
- Change cause (kubernetes.io/change-cause annotation)
- Creation timestamp

Use get_deployment_history for a revision-ordered rollout history.`
}

func (d GetReplicaSets) Call(ctx context.Context, input string) (string, error) {
	if d.Client == nil {
		return "", fmt.Errorf("kubernetes client is not initialized")
	}
	var params GetReplicaSetsInput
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

	infos := make([]ReplicaSetInfo, 0)
	if params.ReplicaSetName != "" {
		rs, err := d.Client.AppsV1().ReplicaSets(params.Namespace).Get(ctx, params.ReplicaSetName, metav1.GetOptions{})
		if err != nil {
			return "", fmt.Errorf("failed to get replica set: %w", err)
		}
		if !metav1.IsControlledBy(rs, deployment) {
			return "", fmt.Errorf("replica set %q is not owned by deployment %q", rs.Name, deployment.Name)
		}
		infos = append(infos, replicaSetInfo(rs))
	} else {
		list, err := d.Client.AppsV1().ReplicaSets(params.Namespace).List(ctx, metav1.ListOptions{})
		if err != nil {
			return "", fmt.Errorf("failed to list replica sets: %w", err)
		}
		for i := range list.Items {
			rs := &list.Items[i]
			if !metav1.IsControlledBy(rs, deployment) {
				continue
			}
			infos = append(infos, replicaSetInfo(rs))
		}
	}

	sort.Slice(infos, func(i, j int) bool {
		return infos[i].Revision < infos[j].Revision
	})

	result, err := json.MarshalIndent(infos, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal replica sets: %w", err)
	}
	return string(result), nil
}

func replicaSetInfo(rs *appsv1.ReplicaSet) ReplicaSetInfo {
	info := ReplicaSetInfo{
		Name:              rs.Name,
		Namespace:         rs.Namespace,
		Revision:          parseRevision(rs.Annotations),
		CurrentReplicas:   rs.Status.Replicas,
		ReadyReplicas:     rs.Status.ReadyReplicas,
		AvailableReplicas: rs.Status.AvailableReplicas,
		Images:            make([]ContainerImages, 0, len(rs.Spec.Template.Spec.Containers)),
		ChangeCause:       rs.Annotations["kubernetes.io/change-cause"],
		CreatedAt:         rs.CreationTimestamp.String(),
	}
	if rs.Spec.Replicas != nil {
		info.DesiredReplicas = *rs.Spec.Replicas
	}
	for _, container := range rs.Spec.Template.Spec.Containers {
		info.Images = append(info.Images, ContainerImages{
			Name:  container.Name,
			Image: container.Image,
		})
	}
	return info
}

func parseRevision(annotations map[string]string) int64 {
	value, ok := annotations["deployment.kubernetes.io/revision"]
	if !ok {
		return 0
	}
	revision, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return 0
	}
	return revision
}
