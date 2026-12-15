package storage

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	clientset "k8s.io/client-go/kubernetes"
)

type PVStatus string

const (
	PVStatusAvailable PVStatus = "Available"
	PVStatusBound     PVStatus = "Bound"
	PVStatusReleased  PVStatus = "Released"
	PVStatusFailed    PVStatus = "Failed"
)

type ListPVsResponse struct {
	Total int      `json:"total"`
	Items []PVItem `json:"items"`
}
type PVClient struct {
	Client clientset.Interface
}

type ListPVsInput struct {
	Status       string `json:"status"`
	StorageClass string `json:"storageClass"`
}

type PVItem struct {
	Name           string `json:"name"`
	Status         string `json:"status"`
	Capacity       string `json:"capacity"`
	StorageClass   string `json:"storageClass"`
	ReclaimPolicy  string `json:"reclaimPolicy"`
	ClaimNamespace string `json:"claimNamespace"`
	ClaimName      string `json:"claimName"`
}

func (t PVClient) Name() string {
	return "list_pvs"
}

func (t PVClient) Description() string {
	return `Lists PersistentVolumes (PVs) across the entire Kubernetes cluster.

Use this tool to discover available storage resources and investigate PV states.
It can help identify PVs that are Available, Bound, Released, or Failed,
and filter results by status or storage class.

For each PV, returns its name, status, capacity, storage class,
reclaim policy, and the namespace and name of the PVC bound to it.

PersistentVolumes are cluster-scoped resources, so namespace is not required.
Use get_pv_details to inspect a specific PersistentVolume in more detail.`
}

func (t PVClient) Call(ctx context.Context, input string) (string, error) {
	if t.Client == nil {
		return "", fmt.Errorf("kubernetes client is not initialized")
	}
	var params ListPVsInput
	err := json.Unmarshal([]byte(input), &params)
	if err != nil {
		return "", fmt.Errorf("failed to parse input: %w", err)
	}
	params.Status = strings.TrimSpace(params.Status)
	params.StorageClass = strings.TrimSpace(params.StorageClass)
	if params.Status != "" && !IsValidPVStatus(PVStatus(params.Status)) {
		return "", fmt.Errorf(
			"invalid PV status %q: allowed values are Available, Bound, Released, Failed",
			params.Status,
		)
	}
	pvList, err := t.Client.CoreV1().PersistentVolumes().List(ctx, metav1.ListOptions{})
	if err != nil {
		return "", fmt.Errorf("failed to list PersistentVolumes: %w", err)
	}

	filteredPVs := make([]PVItem, 0)

	for _, pv := range pvList.Items {
		if params.Status != "" && string(pv.Status.Phase) != params.Status {
			continue
		}
		if params.StorageClass != "" && pv.Spec.StorageClassName != params.StorageClass {
			continue
		}
		capacity := ""

		if storage, exists := pv.Spec.Capacity[corev1.ResourceStorage]; exists {
			capacity = storage.String()
		}
		reclaimPolicy := string(pv.Spec.PersistentVolumeReclaimPolicy)
		claimNamespace := ""
		claimName := ""

		if pv.Spec.ClaimRef != nil {
			claimNamespace = pv.Spec.ClaimRef.Namespace
			claimName = pv.Spec.ClaimRef.Name
		}

		pvItem := PVItem{
			Name:           pv.Name,
			Status:         string(pv.Status.Phase),
			Capacity:       capacity,
			StorageClass:   pv.Spec.StorageClassName,
			ReclaimPolicy:  reclaimPolicy,
			ClaimNamespace: claimNamespace,
			ClaimName:      claimName,
		}
		filteredPVs = append(filteredPVs, pvItem)
	}
	response := ListPVsResponse{
		Total: len(filteredPVs),
		Items: filteredPVs,
	}
	result, err := json.Marshal(response)
	return string(result), err
}

func IsValidPVStatus(status PVStatus) bool {
	switch status {
	case PVStatusAvailable,
		PVStatusBound,
		PVStatusReleased,
		PVStatusFailed:
		return true
	default:
		return false
	}
}
