package kubernetes

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/fields"
	clientset "k8s.io/client-go/kubernetes"
)

type GetEvents struct {
	Client clientset.Interface
}
type Event struct {
	// The name of the event.
	Name string `json:"name"`
	// The namespace of the event.
	Namespace string `json:"namespace"`
	// The reason for the event.
	Reason string `json:"reason"`
	// The message associated with the event.
	Message string `json:"message"`
	// The type of the event (Normal, Warning, etc.).
	Type         string `json:"type"`
	ResourceName string `json:"resourceName"`
	ResourceType string `json:"resourceType"`
	// The timestamp when the event was first seen.
	FirstSeen string `json:"firstSeen"`
	// The timestamp when the event was last seen.
	LastSeen        string `json:"lastSeen"`
	FirstSeenSource string `json:"firstSeenSource"`
	LastSeenSource  string `json:"lastSeenSource"`

	// The count of how many times this event has occurred.
	Count int32 `json:"count"`
}
type EventInput struct {
	// The namespace to filter events by.
	Namespace string `json:"namespace"`
	// The name of the resource to filter events by.
	ResourceName string `json:"resourceName"`
	// The type of the resource to filter events by (e.g., Pod, Deployment).
	ResourceType string `json:"resourceType"`
}

func (t GetEvents) Name() string {
	return "get_events"
}

func (t GetEvents) Description() string {
	return "Retrieve Kubernetes events from a namespace for cluster troubleshooting and investigation. Supports optional filtering by resource name and resource type. Returns event details including the involved resource, reason, message, event type, first and last observed timestamps, timestamp sources, and occurrence count. Use this tool to investigate warnings and failures such as FailedScheduling, FailedMount, and image pull errors."
}

func (t GetEvents) Call(ctx context.Context, input string) (string, error) {
	if t.Client == nil {
		return "", fmt.Errorf("kubernetes client is not initialized")
	}

	var eventInput EventInput
	err := json.Unmarshal([]byte(input), &eventInput)
	if err != nil {
		return "", fmt.Errorf("failed to parse input: %w", err)
	}
	if eventInput.Namespace == "" {
		return "", fmt.Errorf("namespace is required")
	}
	selector := fields.Set{}
	if eventInput.ResourceName != "" {
		selector["involvedObject.name"] = eventInput.ResourceName
	}
	if eventInput.ResourceType != "" {
		selector["involvedObject.kind"] = eventInput.ResourceType
	}
	listOptions := metav1.ListOptions{
		FieldSelector: selector.AsSelector().String(),
		Limit:         1000, // Limit the number of events returned to avoid overwhelming the output
	}
	events, err := t.Client.CoreV1().Events(eventInput.Namespace).List(ctx, listOptions)
	if err != nil {
		return "", fmt.Errorf("failed to get events: %w", err)
	}
	result := make([]Event, 0, len(events.Items))
	for _, e := range events.Items {
		firstSeen, lastSeen, firstSource, lastSource := getEventTimestamps(e)
		count := e.Count
		if e.Series != nil && e.Series.Count > 0 {
			// If the event is part of a series, use the series count instead of the individual event count
			count = e.Series.Count
		}
		result = append(result, Event{
			Name:            e.Name,
			Namespace:       e.Namespace,
			Reason:          e.Reason,
			Message:         e.Message,
			Type:            e.Type,
			ResourceName:    e.InvolvedObject.Name,
			ResourceType:    e.InvolvedObject.Kind,
			FirstSeen:       firstSeen,
			LastSeen:        lastSeen,
			FirstSeenSource: firstSource,
			LastSeenSource:  lastSource,
			Count:           count,
		})
	}

	resultJSON, err := json.Marshal(result)
	if err != nil {
		return "", fmt.Errorf("failed to marshal events: %w", err)
	}

	return string(resultJSON), nil
}

func getEventTimestamps(e corev1.Event) (string, string, string, string) {
	first := e.FirstTimestamp.Time
	last := e.LastTimestamp.Time
	firstSource := ""
	lastSource := ""

	// Determine first timestamp
	if !first.IsZero() {
		firstSource = "firstTimestamp"
	} else if !e.EventTime.Time.IsZero() {
		first = e.EventTime.Time
		firstSource = "eventTime"
	} else if !e.CreationTimestamp.Time.IsZero() {
		first = e.CreationTimestamp.Time
		firstSource = "creationTimestamp"
	}

	// Determine last timestamp
	if !last.IsZero() {
		lastSource = "lastTimestamp"
	} else if e.Series != nil && !e.Series.LastObservedTime.Time.IsZero() {
		last = e.Series.LastObservedTime.Time
		lastSource = "seriesLastObservedTime"
	} else if !e.EventTime.Time.IsZero() {
		last = e.EventTime.Time
		lastSource = "eventTime"
	} else if !e.CreationTimestamp.Time.IsZero() {
		last = e.CreationTimestamp.Time
		lastSource = "creationTimestamp"
	}

	var firstSeen, lastSeen string

	if !first.IsZero() {
		firstSeen = first.Format(time.RFC3339)
	}

	if !last.IsZero() {
		lastSeen = last.Format(time.RFC3339)
	}

	return firstSeen, lastSeen, firstSource, lastSource
}
