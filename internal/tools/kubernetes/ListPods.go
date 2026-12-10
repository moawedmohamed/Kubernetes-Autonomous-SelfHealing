package kubernetes

import (
	"context"
	"fmt"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	clientset "k8s.io/client-go/kubernetes"
)

type ListPods struct {
	Client clientset.Interface
}

func (t ListPods) Name() string {
	return "list_pods"
}

func (t ListPods) Description() string {
	return "List all pods in the Kubernetes cluster"
}

func (t ListPods) Call(ctx context.Context, input string) (string, error) {
	if t.Client == nil {
		return "", fmt.Errorf("kubernetes client is not initialized")
	}
	version, err := t.Client.Discovery().ServerVersion()
	if err != nil {
		return "", fmt.Errorf("failed to get cluster version: %v", err)
	}
	pods, err := t.Client.CoreV1().Pods("").List(ctx, metav1.ListOptions{})
	if err != nil {
		return "", fmt.Errorf("failed to get cluster pods: %v", err)
	}
	podNames := make([]string, len(pods.Items))
	for i, pod := range pods.Items {
		podNames[i] = pod.Name
	}
	return fmt.Sprintf("Cluster Version: %s\nPods: %d\nPod Names: %v", version.GitVersion, len(pods.Items), podNames), nil
}
