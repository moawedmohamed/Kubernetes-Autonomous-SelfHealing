package storage

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	cluster "github.com/moawedmohamed/go-ai-agent/internal/tools/kubernetes/cluster"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/fields"
	clientset "k8s.io/client-go/kubernetes"
)

type PVEventsClient struct {
	Client clientset.Interface
}
type PVEvent struct {
	Name         string `json:"name"`
	Namespace    string `json:"namespace"`
	Type         string `json:"type"`
	Reason       string `json:"reason"`
	Message      string `json:"message"`
	ResourceName string `json:"resourceName"`
	ResourceType string `json:"resourceType"`
	FirstSeen    string `json:"firstSeen"`
	LastSeen     string `json:"lastSeen"`
	Count        int32  `json:"count"`
}

type GetPVEventsResponse struct {
	PVName string    `json:"pvName"`
	Events []PVEvent `json:"events"`
	Total  int       `json:"total"`
}

type GetPVEventsInput struct {
	PVName string `json:"pvName"`
}

func (t PVEventsClient) Name() string {
	return "get_pv_events"
}

func (t PVEventsClient) Description() string {
	return `Retrieves Kubernetes events associated with a specific PersistentVolume (PV).

		Use this tool to investigate PV-related problems and understand
		why a PersistentVolume may be unavailable, released, or failing.

		Returns event details including:
		- Event type (Normal or Warning)
		- Reason and message
		- Affected resource name and type
		- First and last observed timestamps
		- Event occurrence count

		PersistentVolumes are cluster-scoped resources, so only the PV name is required.

		Use this tool when investigating PV binding issues, storage provisioning
		problems, reclaim policy behavior, or other PV lifecycle events.

		This tool searches events across all namespaces and filters them
		by the PV's name and resource kind.`
}

func (t PVEventsClient) Call(ctx context.Context, input string) (string, error) {
	if t.Client == nil {
		return "", fmt.Errorf("kubernetes client is not initialized")
	}
	var params GetPVEventsInput
	err := json.Unmarshal([]byte(input), &params)
	if err != nil {
		return "", fmt.Errorf("failed to parse input: %w", err)
	}

	pvName := strings.TrimSpace(params.PVName)
	if pvName == "" {
		return "", fmt.Errorf("PV name is required")
	}
	selector := fields.Set{
		"involvedObject.name": pvName,
		"involvedObject.kind": "PersistentVolume",
	}.AsSelector().String()
	events, err := t.Client.CoreV1().Events("").List(ctx, metav1.ListOptions{
		FieldSelector: selector,
	})
	if err != nil {
		return "", fmt.Errorf("failed to list events for PV %q: %w", pvName, err)
	}
	response := GetPVEventsResponse{
		PVName: pvName,
		Events: make([]PVEvent, 0, len(events.Items)),
		Total:  len(events.Items),
	}

	for _, event := range events.Items {
		count := event.Count

		if event.Series != nil && event.Series.Count > 0 {
			count = event.Series.Count
		}
		firstSeen, lastSeen, _, _ := cluster.GetEventTimestamps(event)
		response.Events = append(response.Events, PVEvent{
			Name:         event.Name,
			Namespace:    event.Namespace,
			Type:         event.Type,
			Reason:       event.Reason,
			Message:      event.Message,
			ResourceName: event.InvolvedObject.Name,
			ResourceType: event.InvolvedObject.Kind,
			FirstSeen:    firstSeen,
			LastSeen:     lastSeen,
			Count:        count,
		})
	}

	result, err := json.Marshal(response)
	if err != nil {
		return "", fmt.Errorf("failed to marshal response: %w", err)
	}
	return string(result), nil
}
