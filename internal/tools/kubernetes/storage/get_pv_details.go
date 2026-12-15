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

type PVDetailsClinet struct {
	Client clientset.Interface
}
type PVDetails struct {
	Name           string   `json:"name"`
	Status         string   `json:"status"`
	Capacity       string   `json:"capacity"`
	AccessModes    []string `json:"accessModes"`
	ReclaimPolicy  string   `json:"reclaimPolicy"`
	StorageClass   string   `json:"storageClass"`
	VolumeMode     string   `json:"volumeMode"`
	ClaimNamespace string   `json:"claimNamespace"`
	ClaimName      string   `json:"claimName"`
	CreatedAt      string   `json:"createdAt"`
}
type PVDetailsInput struct {
	Name string `json:"name"`
}

func (t PVDetailsClinet) Name() string {
	return "get_pv_details"
}

func (t PVDetailsClinet) Description() string {
	return `Retrieves detailed information about a specific PersistentVolume (PV).

Use this tool to investigate a PV's configuration and lifecycle state,
including its capacity, access modes, reclaim policy, storage class,
volume mode, and creation timestamp.

Also returns the namespace and name of the PVC associated with the PV,
if it has a claim reference.

Use this tool when investigating storage binding issues,
checking PV configuration, or understanding the relationship
between a PersistentVolume and its PersistentVolumeClaim.

PersistentVolumes are cluster-scoped resources.
The PV name is required; namespace is not needed.`
}

func (t PVDetailsClinet) Call(ctx context.Context, input string) (string, error) {
	if t.Client == nil {
		return "", fmt.Errorf("kubernetes client is not initialized")
	}
	var params PVDetailsInput
	err := json.Unmarshal([]byte(input), &params)
	if err != nil {
		return "", fmt.Errorf("failed to parse input: %w", err)
	}

	params.Name = strings.TrimSpace(params.Name)
	if params.Name == "" {
		return "", fmt.Errorf("PV name is required")
	}

	pv, err := t.Client.CoreV1().PersistentVolumes().Get(ctx, params.Name, metav1.GetOptions{})
	if err != nil {
		return "", fmt.Errorf("failed to get PV details: %w", err)
	}
	accessMode := make([]string, 0, len(pv.Spec.AccessModes))
	for _, acc := range pv.Spec.AccessModes {
		accessMode = append(accessMode, string(acc))
	}
	claimNamespace := ""
	claimName := ""

	if pv.Spec.ClaimRef != nil {
		claimNamespace = pv.Spec.ClaimRef.Namespace
		claimName = pv.Spec.ClaimRef.Name
	}
	volumeMode := ""

	if pv.Spec.VolumeMode != nil {
		volumeMode = string(*pv.Spec.VolumeMode)
	}
	details := PVDetails{
		Name:           pv.Name,
		Status:         string(pv.Status.Phase),
		Capacity:       pv.Spec.Capacity.Storage().String(),
		AccessModes:    accessMode,
		ReclaimPolicy:  string(pv.Spec.PersistentVolumeReclaimPolicy),
		StorageClass:   pv.Spec.StorageClassName,
		VolumeMode:     volumeMode,
		ClaimNamespace: claimNamespace,
		ClaimName:      claimName,
		CreatedAt:      pv.CreationTimestamp.Format(time.RFC3339),
	}

	result, err := json.Marshal(details)
	if err != nil {
		return "", fmt.Errorf("failed to marshal PV details: %w", err)
	}
	return string(result), nil
}
