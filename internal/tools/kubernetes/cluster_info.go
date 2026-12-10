package kubernetes

import (
	"context"
	"fmt"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	clientset "k8s.io/client-go/kubernetes"
)

type GetClusterInfo struct {
	Client clientset.Interface
}

func (t GetClusterInfo) Name() string {
	return "get_cluster_info"
}

func (t GetClusterInfo) Description() string {
	return "Get Kubernetes cluster version, nodes, namespaces and pods information"
}

func (t GetClusterInfo) Call(ctx context.Context, input string) (string, error) {
	if t.Client == nil {
		return "", fmt.Errorf("kubernetes client is not initialized")
	}
	version, err := t.Client.Discovery().ServerVersion()
	if err != nil {
		return "", fmt.Errorf("failed to get cluster version: %v", err)
	}
	nodes, err := t.Client.CoreV1().Nodes().List(ctx, metav1.ListOptions{})
	if err != nil {
		return "", fmt.Errorf("failed to get cluster nodes: %v", err)
	}
	namespaces, err := t.Client.CoreV1().Namespaces().List(ctx, metav1.ListOptions{})
	if err != nil {
		return "", fmt.Errorf("failed to get cluster namespaces: %v", err)
	}
	pods, err := t.Client.CoreV1().Pods("").List(ctx, metav1.ListOptions{})
	if err != nil {
		return "", fmt.Errorf("failed to get cluster pods: %v", err)
	}
	return fmt.Sprintf("Cluster Version: %s\nNodes: %d\nNamespaces: %d\nPods: %d", version.GitVersion, len(nodes.Items), len(namespaces.Items), len(pods.Items)), nil
}
