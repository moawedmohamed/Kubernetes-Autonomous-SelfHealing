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

type GetPVCEventsClient struct {
	Client clientset.Interface
}
type GetPVCEventsInput struct {
	Namespace string `json:"namespace"`
	PVCName   string `json:"pvcName"`
}
type PVCEvent struct {
	Name      string `json:"name"`
	Namespace string `json:"namespace"`
	Type      string `json:"type"`
	Reason    string `json:"reason"`
	Message   string `json:"message"`

	ResourceName string `json:"resourceName"`
	ResourceType string `json:"resourceType"`

	FirstSeen       string `json:"firstSeen"`
	LastSeen        string `json:"lastSeen"`
	FirstSeenSource string `json:"firstSeenSource"`
	LastSeenSource  string `json:"lastSeenSource"`

	Count int32 `json:"count"`
}

type PVCEventsResponse struct {
	PVCName   string     `json:"pvcName"`
	Namespace string     `json:"namespace"`
	Events    []PVCEvent `json:"events"`
	Total     int        `json:"total"`
}

func (t GetPVCEventsClient) Name() string {
	return "get_pvc_events"
}

func (t GetPVCEventsClient) Description() string {
	return "Retrieve Kubernetes events associated with a specific PersistentVolumeClaim (PVC). " +
		"Use this tool when investigating PVC-related issues, such as Pending or Lost PVCs, " +
		"volume provisioning failures, storage binding problems, or failed volume attachment. " +
		"Returns event details including type, reason, message, affected resource, " +
		"first seen time, last seen time, and occurrence count. " +
		"Requires namespace and pvcName. " +
		"This tool is read-only."
}

func (t GetPVCEventsClient) Call(ctx context.Context, input string) (string, error) {
	if t.Client == nil {
		return "", fmt.Errorf("kubernetes client is not initialized")
	}
	var params GetPVCEventsInput
	if err := json.Unmarshal([]byte(input), &params); err != nil {
		return "", fmt.Errorf("failed to parse input: %w", err)
	}
	params.Namespace = strings.TrimSpace(params.Namespace)
	params.PVCName = strings.TrimSpace(params.PVCName)
	if params.Namespace == "" || params.PVCName == "" {
		return "", fmt.Errorf("namespace and pvcName are required")
	}
	selector := fields.Set{"involvedObject.name": params.PVCName, "involvedObject.kind": "PersistentVolumeClaim"}.AsSelector().String()
	pvcEvents, err := t.Client.CoreV1().Events(params.Namespace).List(ctx, metav1.ListOptions{
		FieldSelector: selector,
	})
	if err != nil {
		return "", fmt.Errorf("failed to list events for PVC %s in namespace %s: %w", params.PVCName, params.Namespace, err)
	}
	formattedEvents := make([]PVCEvent, 0, len(pvcEvents.Items))
	for _, event := range pvcEvents.Items {
		firstSeen, lastSeen, firstSeenSource, lastSeenSource := cluster.GetEventTimestamps(event)
		count := event.Count

		if event.Series != nil && event.Series.Count > 0 {
			count = event.Series.Count
		}
		formattedEvents = append(formattedEvents, PVCEvent{
			Name:            event.Name,
			Namespace:       event.Namespace,
			Type:            event.Type,
			Reason:          event.Reason,
			Message:         event.Message,
			ResourceName:    event.InvolvedObject.Name,
			ResourceType:    event.InvolvedObject.Kind,
			FirstSeen:       firstSeen,
			LastSeen:        lastSeen,
			FirstSeenSource: firstSeenSource,
			LastSeenSource:  lastSeenSource,
			Count:           count,
		})
	}
	response := PVCEventsResponse{
		PVCName:   params.PVCName,
		Namespace: params.Namespace,
		Events:    formattedEvents,
		Total:     len(formattedEvents),
	}
	responseJSON, err := json.MarshalIndent(response, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal response: %w", err)
	}
	return string(responseJSON), nil
}
