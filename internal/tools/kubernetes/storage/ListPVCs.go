package storage

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	clientset "k8s.io/client-go/kubernetes"
)

type PersistentVolumeClaimInfo struct {
	Name             string   `json:"name"`
	Namespace        string   `json:"namespace"`
	Status           string   `json:"status"`
	VolumeName       string   `json:"volumeName,omitempty"`
	StorageClassName string   `json:"storageClassName,omitempty"`
	Capacity         string   `json:"capacity,omitempty"`
	AccessModes      []string `json:"accessModes"`
	CreatedAt        string   `json:"createdAt,omitempty"`
}

type ListPVCs struct {
	Client clientset.Interface
}

type ListPVCsInput struct {
	Namespace string `json:"namespace"`
}

func (t ListPVCs) Name() string {
	return "list_pvcs"
}

func (t ListPVCs) Description() string {
	return `List PersistentVolumeClaims (PVCs) in a Kubernetes namespace.

Use this tool when you need to investigate storage issues, such as pods stuck
in Pending due to unbound claims, missing storage classes, or capacity problems.

Required input:
{
    "namespace": "default"
}

Pass an empty namespace to list PVCs across all namespaces.

Returns for each PVC:
- Name and namespace
- Status/phase (Pending, Bound, Lost)
- Bound volume name
- Storage class
- Capacity
- Access modes
- Creation timestamp`
}

func (t ListPVCs) Call(ctx context.Context, input string) (string, error) {
	if t.Client == nil {
		return "", fmt.Errorf("kubernetes client is not initialized")
	}
	var params ListPVCsInput
	if input != "" {
		if err := json.Unmarshal([]byte(input), &params); err != nil {
			return "", fmt.Errorf("failed to parse input: %w", err)
		}
	}

	list, err := t.Client.CoreV1().PersistentVolumeClaims(strings.TrimSpace(params.Namespace)).List(ctx, metav1.ListOptions{})
	if err != nil {
		return "", fmt.Errorf("failed to list persistent volume claims: %w", err)
	}

	infos := make([]PersistentVolumeClaimInfo, 0, len(list.Items))
	for i := range list.Items {
		infos = append(infos, toPVCInfo(&list.Items[i]))
	}
	sort.Slice(infos, func(i, j int) bool {
		if infos[i].Namespace == infos[j].Namespace {
			return infos[i].Name < infos[j].Name
		}
		return infos[i].Namespace < infos[j].Namespace
	})

	result, err := json.MarshalIndent(infos, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal persistent volume claims: %w", err)
	}
	return string(result), nil
}

func toPVCInfo(pvc *corev1.PersistentVolumeClaim) PersistentVolumeClaimInfo {
	info := PersistentVolumeClaimInfo{
		Name:        pvc.Name,
		Namespace:   pvc.Namespace,
		Status:      string(pvc.Status.Phase),
		VolumeName:  pvc.Spec.VolumeName,
		AccessModes: make([]string, 0, len(pvc.Spec.AccessModes)),
		CreatedAt:   pvc.CreationTimestamp.String(),
	}
	if pvc.Spec.StorageClassName != nil {
		info.StorageClassName = *pvc.Spec.StorageClassName
	}
	if capacity, ok := pvc.Status.Capacity[corev1.ResourceStorage]; ok {
		info.Capacity = capacity.String()
	} else if request, ok := pvc.Spec.Resources.Requests[corev1.ResourceStorage]; ok {
		info.Capacity = request.String()
	}
	for _, mode := range pvc.Spec.AccessModes {
		info.AccessModes = append(info.AccessModes, string(mode))
	}
	return info
}
