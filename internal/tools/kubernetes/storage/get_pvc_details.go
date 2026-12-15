package storage

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	clientset "k8s.io/client-go/kubernetes"
)

type PvcClient struct {
	Client clientset.Interface
}

type PVCDetails struct {
	Name             string            `json:"name"`
	Namespace        string            `json:"namespace"`
	Status           string            `json:"status"`
	VolumeName       string            `json:"volumeName"`
	StorageClassName string            `json:"storageClassName"`
	AccessModes      []string          `json:"accessModes"`
	Capacity         map[string]string `json:"capacity"`
	RequestedStorage string            `json:"requestedStorage"`
	VolumeMode       string            `json:"volumeMode"`
	CreatedAt        string            `json:"createdAt"`
}
type PVCInput struct {
	Namespace string `json:"namespace"`
	PVCName   string `json:"pvcName"`
}

func (c PvcClient) Name() string {
	return "get_pvc_details"
}

func (c PvcClient) Description() string {
	return "Retrieve detailed information about a PersistentVolumeClaim (PVC) " +
		"in a specific Kubernetes namespace. " +
		"Use this tool when investigating storage-related issues, " +
		"such as Pods stuck in Pending state, unbound PVCs, " +
		"storage provisioning failures, or volume binding problems. " +
		"Returns PVC status, requested storage, bound PersistentVolume, " +
		"storage class, access modes, volume mode, and creation timestamp. " +
		"Requires namespace and pvcName. This tool is read-only."
}

func (c PvcClient) Call(ctx context.Context, input string) (string, error) {
	if c.Client == nil {
		return "", fmt.Errorf("kubernetes client is not initialized")
	}

	var pvcInput PVCInput
	err := json.Unmarshal([]byte(input), &pvcInput)
	if err != nil {
		return "", fmt.Errorf("failed to parse input: %v", err)
	}
	pvcInput.Namespace = strings.TrimSpace(pvcInput.Namespace)
	pvcInput.PVCName = strings.TrimSpace(pvcInput.PVCName)
	if pvcInput.Namespace == "" || pvcInput.PVCName == "" {
		return "", fmt.Errorf("namespace and pvcName are required")
	}

	pvc, err := c.Client.CoreV1().PersistentVolumeClaims(pvcInput.Namespace).Get(ctx, pvcInput.PVCName, metav1.GetOptions{})
	if err != nil {
		return "", fmt.Errorf("failed to get PVC: %v", err)
	}
	accessModes := make([]string, len(pvc.Spec.AccessModes))
	for i, mode := range pvc.Spec.AccessModes {
		accessModes[i] = string(mode)
	}
	capacity := make(map[string]string)
	for resourceName, quantity := range pvc.Status.Capacity {
		capacity[string(resourceName)] = quantity.String()
	}
	storageClassName := ""

	if pvc.Spec.StorageClassName != nil {
		storageClassName = *pvc.Spec.StorageClassName
	}
	volumeMode := ""

	if pvc.Spec.VolumeMode != nil {
		volumeMode = string(*pvc.Spec.VolumeMode)
	}
	requestedStorage := ""

	if quantity := pvc.Spec.Resources.Requests.Storage(); quantity != nil {
		requestedStorage = quantity.String()
	}
	pvcDetails := PVCDetails{
		Name:             pvc.Name,
		Namespace:        pvc.Namespace,
		Status:           string(pvc.Status.Phase),
		VolumeName:       pvc.Spec.VolumeName,
		StorageClassName: storageClassName,
		AccessModes:      accessModes,
		Capacity:         capacity,
		RequestedStorage: requestedStorage,
		VolumeMode:       volumeMode,
		CreatedAt:        pvc.CreationTimestamp.String(),
	}

	detailsJSON, err := json.MarshalIndent(pvcDetails, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal PVC details: %v", err)
	}
	return string(detailsJSON), nil
}
