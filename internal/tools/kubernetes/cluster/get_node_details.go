package cluster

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

type GetNodeDetails struct {
	Client clientset.Interface
}
type NodeInput struct {
	// The name of the node to retrieve details for.
	NodeName string `json:"nodeName"`
}

type NodeDetails struct {
	Name          string            `json:"name"`
	UID           string            `json:"uid"`
	Status        NodeStatus        `json:"status"`
	Unschedulable bool              `json:"unschedulable"`
	Capacity      map[string]string `json:"capacity"`
	Allocatable   map[string]string `json:"allocatable"`
	Taints        []NodeTaint       `json:"taints"`
	Addresses     []NodeAddress     `json:"addresses"`
	NodeInfo      NodeInfo          `json:"nodeInfo"`
	CreatedAt     string            `json:"createdAt"`
}

type NodeStatus struct {
	Ready          string `json:"ready"`
	MemoryPressure string `json:"memoryPressure"`
	DiskPressure   string `json:"diskPressure"`
	PIDPressure    string `json:"pidPressure"`
}
type NodeTaint struct {
	Key    string `json:"key"`
	Value  string `json:"value"`
	Effect string `json:"effect"`
}

type NodeAddress struct {
	Type    string `json:"type"`
	Address string `json:"address"`
}

type NodeInfo struct {
	OS               string `json:"os"`
	Architecture     string `json:"architecture"`
	KernelVersion    string `json:"kernelVersion"`
	KubeletVersion   string `json:"kubeletVersion"`
	ContainerRuntime string `json:"containerRuntime"`
}

func (t GetNodeDetails) Name() string {
	return "get_node_details"
}

func (t GetNodeDetails) Description() string {
	return "Retrieve detailed information about a specific Kubernetes node by its name. " +
		"Use this tool when investigating node-related issues, such as Pods stuck in Pending state, " +
		"FailedScheduling events, node NotReady conditions, resource pressure, or scheduling constraints. " +
		"Returns the node's status conditions, CPU and memory capacity and allocatable resources, " +
		"taints, addresses, scheduling status, creation timestamp, operating system, architecture, " +
		"kernel version, kubelet version, and container runtime. " +
		"Requires a nodeName identifying the target node. " +
		"This tool is read-only and retrieves information about one node at a time."
}

func (t GetNodeDetails) Call(ctx context.Context, input string) (string, error) {
	if t.Client == nil {
		return "", fmt.Errorf("kubernetes client is not initialized")
	}
	var nodeInput NodeInput

	err := json.Unmarshal([]byte(input), &nodeInput)
	if err != nil {
		return "", fmt.Errorf("failed to parse input: %w", err)
	}
	nodeInput.NodeName = strings.TrimSpace(nodeInput.NodeName)

	if nodeInput.NodeName == "" {
		return "", fmt.Errorf("nodeName is required")
	}
	node, err := t.Client.CoreV1().Nodes().Get(ctx, nodeInput.NodeName, metav1.GetOptions{})
	if err != nil {
		return "", fmt.Errorf("failed to get node details: %w", err)
	}
	addresses := make([]NodeAddress, 0, len(node.Status.Addresses))

	for _, address := range node.Status.Addresses {
		addresses = append(addresses, NodeAddress{
			Type:    string(address.Type),
			Address: address.Address,
		})
	}
	taints := make([]NodeTaint, 0, len(node.Spec.Taints))
	for _, taint := range node.Spec.Taints {
		taints = append(taints, NodeTaint{
			Key:    taint.Key,
			Value:  taint.Value,
			Effect: string(taint.Effect),
		})
	}

	nodeStatus := NodeStatus{}
	for _, condition := range node.Status.Conditions {
		switch condition.Type {
		case corev1.NodeReady:
			nodeStatus.Ready = string(condition.Status)
		case corev1.NodeMemoryPressure:
			nodeStatus.MemoryPressure = string(condition.Status)
		case corev1.NodeDiskPressure:
			nodeStatus.DiskPressure = string(condition.Status)
		case corev1.NodePIDPressure:
			nodeStatus.PIDPressure = string(condition.Status)
		}
	}
	nodeInfo := NodeInfo{
		OS:               node.Status.NodeInfo.OperatingSystem,
		Architecture:     node.Status.NodeInfo.Architecture,
		KernelVersion:    node.Status.NodeInfo.KernelVersion,
		KubeletVersion:   node.Status.NodeInfo.KubeletVersion,
		ContainerRuntime: node.Status.NodeInfo.ContainerRuntimeVersion,
	}
	capacity := map[string]string{}
	for key, value := range node.Status.Capacity {
		capacity[string(key)] = value.String()
	}
	allocatable := map[string]string{}
	for key, value := range node.Status.Allocatable {
		allocatable[string(key)] = value.String()
	}
	nodeDetails := NodeDetails{
		Name:          node.Name,
		UID:           string(node.UID),
		Status:        nodeStatus,
		Allocatable:   allocatable,
		Unschedulable: node.Spec.Unschedulable,
		Capacity:      capacity,
		CreatedAt:     node.CreationTimestamp.Format(time.RFC3339),
		Taints:        taints,
		Addresses:     addresses,
		NodeInfo:      nodeInfo,
	}
	result, err := json.MarshalIndent(nodeDetails, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal node details: %w", err)
	}
	return string(result), nil
}
