package kubernetes

import (
	"context"
	"encoding/json"
	"fmt"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

type GetPodEvents struct {
	Client kubernetes.Interface
}

func (t GetPodEvents) Name() string {
	return "get_pod_events"
}

func (t GetPodEvents) Description() string {
	return "Get Kubernetes events for a specific pod. Input JSON: {\"namespace\":\"default\",\"podName\":\"demo-nginx\"}"
}

type PodEventInfo struct {
	Type           string `json:"type"`
	Reason         string `json:"reason"`
	Message        string `json:"message"`
	Count          int32  `json:"count"`
	FirstTimestamp string `json:"firstTimestamp,omitempty"`
	LastTimestamp  string `json:"lastTimestamp,omitempty"`
}
type GetPodEventsInput struct {
	Namespace string `json:"namespace"`
	PodName   string `json:"podName"`
}

func (t GetPodEvents) Call(ctx context.Context, input string) (string, error) {
	if t.Client == nil {
		return "", fmt.Errorf("kubernetes client is not initialized")
	}
	var params GetPodEventsInput
	err := json.Unmarshal([]byte(input), &params)
	if err != nil {
		return "", fmt.Errorf("failed to parse input: %w", err)
	}
	if params.Namespace == "" || params.PodName == "" {
		return "", fmt.Errorf("namespace and podName are required")
	}
	event, err := t.Client.CoreV1().Events(params.Namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return "", fmt.Errorf("failed to get pod events: %w", err)
	}
	podEvents := make([]PodEventInfo, 0, len(event.Items))
	for _, e := range event.Items {
		if e.InvolvedObject.Kind == "Pod" && e.InvolvedObject.Name == params.PodName {
			podEvents = append(podEvents, PodEventInfo{
				Type:           e.Type,
				Reason:         e.Reason,
				Message:        e.Message,
				Count:          e.Count,
				FirstTimestamp: e.FirstTimestamp.String(),
				LastTimestamp:  e.LastTimestamp.String(),
			})
		}
	}

	podEventsJSON, err := json.MarshalIndent(podEvents, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal pod events: %w", err)
	}
	return string(podEventsJSON), nil
}
