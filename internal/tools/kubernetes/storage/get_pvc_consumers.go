package storage

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	clientset "k8s.io/client-go/kubernetes"
)

type GetPVCConsumersClient struct {
	Client clientset.Interface
}
type GetPVCConsumersInput struct {
	Namespace string `json:"namespace"`
	PVCName   string `json:"pvcName"`
}
type ContainerDetails struct {
	Name  string   `json:"name"`
	Image string   `json:"image"`
	Ports []string `json:"ports"`
}
type PVCConsumer struct {
	PodName     string             `json:"podName"`
	Namespace   string             `json:"namespace"`
	Status      string             `json:"status"`
	NodeName    string             `json:"nodeName"`
	Phase       string             `json:"phase"`
	VolumeNames []string           `json:"volumeNames"`
	Containers  []ContainerDetails `json:"containers"`
	CreatedAt   string             `json:"createdAt"`
}

type GetPVCConsumersResponse struct {
	PVCName   string        `json:"pvcName"`
	Namespace string        `json:"namespace"`
	Consumers []PVCConsumer `json:"consumers"`
	Total     int           `json:"total"`
}

func (c GetPVCConsumersClient) Name() string {
	return "get_pvc_consumers"
}

func (c GetPVCConsumersClient) Description() string {
	return "Find all Kubernetes Pods that reference and use a specific PersistentVolumeClaim (PVC). " +
		"Use this tool when investigating storage-related issues, " +
		"identifying which workloads depend on a PVC, " +
		"checking whether a PVC is currently referenced by Pods, " +
		"or investigating volume mounting and attachment problems. " +
		"Returns the names, namespaces, statuses, node assignments, " +
		"and volume mount information of Pods referencing the specified PVC. " +
		"Requires namespace and pvcName. " +
		"This tool is read-only."
}

func (c GetPVCConsumersClient) Call(ctx context.Context, input string) (string, error) {
	if c.Client == nil {
		return "", fmt.Errorf("kubernetes client is not initialized")
	}
	var params GetPVCConsumersInput
	if err := json.Unmarshal([]byte(input), &params); err != nil {
		return "", fmt.Errorf("failed to parse input: %w", err)
	}
	params.Namespace = strings.TrimSpace(params.Namespace)
	params.PVCName = strings.TrimSpace(params.PVCName)
	if params.Namespace == "" || params.PVCName == "" {
		return "", fmt.Errorf("namespace and pvcName are required parameters")
	}
	pods, err := c.Client.CoreV1().Pods(params.Namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return "", fmt.Errorf("failed to list pods in namespace %s: %w", params.Namespace, err)
	}
	response := GetPVCConsumersResponse{
		Consumers: []PVCConsumer{},
	}
	for _, pod := range pods.Items {
		volumeNames := make(map[string]bool)
		matchedVolumes := make([]string, 0)
		for _, volume := range pod.Spec.Volumes {
			if volume.PersistentVolumeClaim != nil && volume.PersistentVolumeClaim.ClaimName == params.PVCName {
				volumeNames[volume.Name] = true
				matchedVolumes = append(matchedVolumes, volume.Name)

			}
		}
		if len(matchedVolumes) == 0 {
			continue
		}

		consumer := PVCConsumer{
			PodName:     pod.Name,
			Namespace:   pod.Namespace,
			NodeName:    pod.Spec.NodeName,
			Phase:       string(pod.Status.Phase),
			VolumeNames: matchedVolumes,
			Containers:  getContainerDetails(pod.Spec.Containers, volumeNames),
			CreatedAt:   pod.CreationTimestamp.Format(time.RFC3339),
		}
		response.Consumers = append(response.Consumers, consumer)

	}
	response.PVCName = params.PVCName
	response.Namespace = params.Namespace
	response.Total = len(response.Consumers)
	responseJSON, err := json.Marshal(response)
	if err != nil {
		return "", fmt.Errorf("failed to marshal response to JSON: %w", err)
	}
	return string(responseJSON), nil
}

func getContainerDetails(containers []corev1.Container, volumeNames map[string]bool) []ContainerDetails {
	details := make([]ContainerDetails, 0, len(containers))

	for _, container := range containers {
		usePvc := false
		for _, volumeMount := range container.VolumeMounts {
			if volumeNames[volumeMount.Name] {
				usePvc = true
				break
			}
		}
		if !usePvc {
			continue
		}

		ports := make([]string, 0, len(container.Ports))

		for _, port := range container.Ports {
			ports = append(ports, fmt.Sprintf(
				"%s:%d/%s",
				port.Name,
				port.ContainerPort,
				port.Protocol,
			))
		}

		details = append(details, ContainerDetails{
			Name:  container.Name,
			Image: container.Image,
			Ports: ports,
		})
	}
	return details
}
