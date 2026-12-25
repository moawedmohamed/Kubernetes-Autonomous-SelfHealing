package pods

import (
	"context"
	"encoding/json"
	"fmt"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	clientset "k8s.io/client-go/kubernetes"
)

type GetPodDetails struct {
	Client clientset.Interface
}

func (t GetPodDetails) Name() string {
	return "get_pod_details"
}

func (t GetPodDetails) Description() string {
	return `Get details of a specific pod in the Kubernetes cluster. Input JSON: {"namespace":"default","podName":"demo-nginx"}`
}

type GetPodDetailsInput struct {
	Namespace string `json:"namespace"`
	PodName   string `json:"podName"`
}

func (t GetPodDetails) Call(ctx context.Context, input string) (string, error) {
	if t.Client == nil {
		return "", fmt.Errorf("kubernetes client is not initialized")
	}
	var podInput GetPodDetailsInput
	err := json.Unmarshal([]byte(input), &podInput)
	if err != nil {
		return "", fmt.Errorf("failed to parse input: %v", err)
	}
	if podInput.Namespace == "" || podInput.PodName == "" {
		return "", fmt.Errorf("namespace and podName must be provided")
	}

	pod, err := t.Client.CoreV1().Pods(podInput.Namespace).Get(ctx, podInput.PodName, metav1.GetOptions{})
	if err != nil {
		return "", fmt.Errorf("failed to get pod details: %v", err)
	}
	podDetails, err := json.MarshalIndent(pod, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal pod details: %v", err)
	}
	return string(podDetails), nil
}
