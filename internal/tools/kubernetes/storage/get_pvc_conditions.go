package storage

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	clientset "k8s.io/client-go/kubernetes"
)

type GetPVCConditionsClient struct {
	Client clientset.Interface
}
type GetPVCConditionsInput struct {
	Namespace string `json:"namespace"`
	PVCName   string `json:"pvcName"`
}

type PVCCondition struct {
	Type               string `json:"type"`
	Status             string `json:"status"`
	Reason             string `json:"reason"`
	Message            string `json:"message"`
	LastProbeTime      string `json:"lastProbeTime"`
	LastTransitionTime string `json:"lastTransitionTime"`
}

type GetPVCConditionsResponse struct {
	PVCName    string         `json:"pvcName"`
	Namespace  string         `json:"namespace"`
	Phase      string         `json:"phase"`
	Conditions []PVCCondition `json:"conditions"`
	Total      int            `json:"total"`
}

func (c GetPVCConditionsClient) Name() string {
	return "get_pvc_conditions"
}

func (c GetPVCConditionsClient) Description() string {
	return "Retrieve the status conditions of a specific Kubernetes PersistentVolumeClaim (PVC). " +
		"Use this tool when investigating PVC lifecycle issues, " +
		"volume resizing operations, filesystem expansion problems, " +
		"or when the PVC phase alone does not provide enough information " +
		"to understand its current state. " +
		"Returns the PVC phase and condition details, including type, status, " +
		"reason, message, last probe time, and last transition time. " +
		"Requires namespace and pvcName. " +
		"This tool is read-only."
}

func (c GetPVCConditionsClient) Call(ctx context.Context, input string) (string, error) {
	if c.Client == nil {
		return "", fmt.Errorf("kubernetes client is not initialized")
	}
	var params GetPVCConditionsInput

	err := json.Unmarshal([]byte(input), &params)
	if err != nil {
		return "", fmt.Errorf("failed to parse input: %w", err)
	}
	params.Namespace = strings.TrimSpace(params.Namespace)
	params.PVCName = strings.TrimSpace(params.PVCName)
	if params.Namespace == "" || params.PVCName == "" {
		return "", fmt.Errorf("namespace and pvcName are required parameters")
	}

	pvc, err := c.Client.CoreV1().PersistentVolumeClaims(params.Namespace).Get(ctx, params.PVCName, metav1.GetOptions{})
	if err != nil {
		return "", fmt.Errorf("failed to retrieve PVC %s in namespace %s: %w", params.PVCName, params.Namespace, err)
	}

	conditions := make([]PVCCondition, len(pvc.Status.Conditions))
	for i, condition := range pvc.Status.Conditions {
		conditions[i] = PVCCondition{
			Type:               string(condition.Type),
			Status:             string(condition.Status),
			Reason:             condition.Reason,
			Message:            condition.Message,
			LastProbeTime:      formatConditionTime(condition.LastProbeTime),
			LastTransitionTime: formatConditionTime(condition.LastTransitionTime),
		}
	}

	response := GetPVCConditionsResponse{
		PVCName:    pvc.Name,
		Namespace:  pvc.Namespace,
		Phase:      string(pvc.Status.Phase),
		Conditions: conditions,
		Total:      len(conditions),
	}

	responseJSON, err := json.Marshal(response)
	if err != nil {
		return "", fmt.Errorf("failed to marshal response: %w", err)
	}
	return string(responseJSON), nil
}

func formatConditionTime(t metav1.Time) string {
	if t.IsZero() {
		return ""
	}

	return t.Format(time.RFC3339)
}
