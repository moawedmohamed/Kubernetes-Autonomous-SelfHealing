package cluster

import (
	"context"
	"encoding/json"
	"fmt"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	metricsv1beta1 "k8s.io/metrics/pkg/apis/metrics/v1beta1"
	metricsclient "k8s.io/metrics/pkg/client/clientset/versioned"
)

type NodeMetrics struct {
	Name      string            `json:"name"`
	Timestamp string            `json:"timestamp"`
	Window    string            `json:"window"`
	Usage     NodeResourceUsage `json:"usage"`
}

type NodeResourceUsage struct {
	CPU    string `json:"cpu"`
	Memory string `json:"memory"`
}

type NodeMetricsResponse struct {
	Nodes []NodeMetrics `json:"nodes"`
}

type GetNodeMetrics struct {
	MetricsClient metricsclient.Interface
}

type NodeMetricsInput struct {
	NodeName string `json:"nodeName"`
}

func (t GetNodeMetrics) Name() string {
	return "get_node_metrics"
}

func (t GetNodeMetrics) Description() string {
	return "Retrieve current resource usage metrics for Kubernetes nodes. " +
		"Use this tool when investigating node resource consumption, CPU or memory pressure, " +
		"high resource utilization, or potential node capacity issues. " +
		"Returns CPU and memory usage for each node. " +
		"If nodeName is provided, retrieves metrics for that specific node; " +
		"otherwise, retrieves metrics for all nodes in the cluster. " +
		"This tool uses the Kubernetes Metrics API and requires Metrics Server to be installed. " +
		"The returned metrics represent current resource usage, not historical measurements. " +
		"This tool is read-only."
}

func (t GetNodeMetrics) Call(ctx context.Context, input string) (string, error) {
	if t.MetricsClient == nil {
		return "", fmt.Errorf("metrics client is not initialized")
	}
	var params NodeMetricsInput
	if input != "" {
		if err := json.Unmarshal([]byte(input), &params); err != nil {
			return "", fmt.Errorf("failed to parse input: %w", err)
		}
	}

	response := NodeMetricsResponse{Nodes: []NodeMetrics{}}
	if params.NodeName != "" {
		nodeMetrics, err := t.MetricsClient.
			MetricsV1beta1().
			NodeMetricses().
			Get(ctx, params.NodeName, metav1.GetOptions{})
		if err != nil {
			return "", fmt.Errorf("failed to get node metrics: %w", err)
		}
		response.Nodes = append(response.Nodes, toNodeMetrics(nodeMetrics))
	} else {
		list, err := t.MetricsClient.
			MetricsV1beta1().
			NodeMetricses().
			List(ctx, metav1.ListOptions{})
		if err != nil {
			return "", fmt.Errorf("failed to get node metrics: %w", err)
		}
		for i := range list.Items {
			response.Nodes = append(response.Nodes, toNodeMetrics(&list.Items[i]))
		}
	}

	responseBytes, err := json.MarshalIndent(response, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal response: %w", err)
	}
	return string(responseBytes), nil
}

func toNodeMetrics(nodeMetrics *metricsv1beta1.NodeMetrics) NodeMetrics {
	return NodeMetrics{
		Name:      nodeMetrics.Name,
		Timestamp: nodeMetrics.Timestamp.String(),
		Window:    nodeMetrics.Window.String(),
		Usage: NodeResourceUsage{
			CPU:    nodeMetrics.Usage.Cpu().String(),
			Memory: nodeMetrics.Usage.Memory().String(),
		},
	}
}
