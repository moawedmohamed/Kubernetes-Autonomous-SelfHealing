package kubernetes

import (
	"context"
	"encoding/json"
	"fmt"

	corev1 "k8s.io/api/core/v1"
	clientset "k8s.io/client-go/kubernetes"
)

type GetPodLogsInput struct {
	Namespace     string `json:"namespace"`
	PodName       string `json:"podName"`
	ContainerName string `json:"containerName"`
	Previous      bool   `json:"previous"`
	TailLines     int64  `json:"tailLines"`
}

type GetPodLogs struct {
	Client clientset.Interface
}

func (t GetPodLogs) Name() string {
	return "get_pod_logs"
}

func (t GetPodLogs) Description() string {
	return `Get logs from a specific Kubernetes pod container.
    Input JSON:
    {
      "namespace": "default",
      "podName": "payment-service",
      "containerName": "payment-api",
      "previous": false,
      "tailLines": 100
    }`
}

func (t GetPodLogs) Call(ctx context.Context, input string) (string, error) {
	if t.Client == nil {
		return "", fmt.Errorf("kubernetes client is not initialized")
	}
	var params GetPodLogsInput
	err := json.Unmarshal([]byte(input), &params)
	if err != nil {
		return "", fmt.Errorf("failed to parse input: %w", err)
	}
	if params.TailLines <= 0 {
		params.TailLines = 100
	}

	if params.TailLines > 500 {
		params.TailLines = 500
	}
	if params.Namespace == "" {
		return "", fmt.Errorf("namespace is required")
	}

	if params.PodName == "" {
		return "", fmt.Errorf("pod name is required")
	}
	if params.ContainerName == "" {
		return "", fmt.Errorf("container name is required")
	}
	tailLimit := int64(1024 * 1024) // 1MB limit for logs
	options := &corev1.PodLogOptions{
		Container:  params.ContainerName,
		Previous:   params.Previous,
		TailLines:  &tailLimit,
		Timestamps: true,
	}
	req := t.Client.CoreV1().Pods(params.Namespace).GetLogs(params.PodName, options)
	result, err := req.Do(ctx).Raw()
	if err != nil {
		return "", fmt.Errorf("failed to get pod logs: %w", err)
	}
	return string(result), nil
}
