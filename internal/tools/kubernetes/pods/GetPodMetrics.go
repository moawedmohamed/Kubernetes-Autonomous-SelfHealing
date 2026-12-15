package pods

import (
	"context"
	"encoding/json"
	"fmt"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	metricsclient "k8s.io/metrics/pkg/client/clientset/versioned"
)

type GetMetrics struct {
	MetricsClient metricsclient.Interface
}

type PodMetricsInput struct {
	// The namespace to read pod metrics from.
	Namespace string `json:"namespace"`
	// Optional single pod name; when empty, all pods in the namespace are returned.
	PodName string `json:"podName"`
}

func (t GetMetrics) Name() string {
	return "get_pod_metrics"
}

func (t GetMetrics) Description() string {
	return "Retrieve live CPU and memory usage for pods from the metrics-server API (metrics.k8s.io). " +
		"Requires a namespace; optionally pass a podName to narrow to a single pod. " +
		"Use this to investigate OOMKilled, CPU throttling, or resource pressure - compare usage against " +
		"the pod's requests and limits. Returns the pod metrics with container CPU/memory usage."
}

func (t GetMetrics) Call(ctx context.Context, input string) (string, error) {
	if t.MetricsClient == nil {
		return "", fmt.Errorf("metrics client is not initialized")
	}

	var in PodMetricsInput
	if input != "" {
		if err := json.Unmarshal([]byte(input), &in); err != nil {
			return "", fmt.Errorf("failed to parse input: %w", err)
		}
	}
	if in.Namespace == "" {
		return "", fmt.Errorf("namespace is required")
	}

	var result any
	var err error
	if in.PodName != "" {
		result, err = t.MetricsClient.MetricsV1beta1().PodMetricses(in.Namespace).Get(ctx, in.PodName, metav1.GetOptions{})
	} else {
		result, err = t.MetricsClient.MetricsV1beta1().PodMetricses(in.Namespace).List(ctx, metav1.ListOptions{})
	}
	if err != nil {
		return "", fmt.Errorf("failed to get pod metrics (is metrics-server installed?): %w", err)
	}

	out, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal pod metrics: %w", err)
	}
	return string(out), nil
}
