package storage

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	clientset "k8s.io/client-go/kubernetes"
)

type StorageClassItem struct {
	Name                 string `json:"name"`
	Provisioner          string `json:"provisioner"`
	ReclaimPolicy        string `json:"reclaimPolicy"`
	VolumeBindingMode    string `json:"volumeBindingMode"`
	AllowVolumeExpansion bool   `json:"allowVolumeExpansion"`
	IsDefault            bool   `json:"isDefault"`
}

type ListStorageClassesResponse struct {
	StorageClasses []StorageClassItem `json:"storageClasses"`
	Total          int                `json:"total"`
}

type ListStorageClasses struct {
	Client clientset.Interface
}

func (t ListStorageClasses) Name() string {
	return "list_storage_classes"
}

func (t ListStorageClasses) Description() string {
	return `List the StorageClasses available in the Kubernetes cluster.

Use this tool when you need an overview of the storage provisioners configured
in the cluster, or to find the name of a StorageClass to inspect with
get_storage_class_details.

No input is required (StorageClasses are cluster-scoped).

Returns for each StorageClass:
- Name
- Provisioner
- Reclaim policy (Delete or Retain)
- Volume binding mode (Immediate or WaitForFirstConsumer)
- Whether volume expansion is allowed
- Whether it is the default StorageClass

This tool is read-only.`
}

func (t ListStorageClasses) Call(ctx context.Context, input string) (string, error) {
	if t.Client == nil {
		return "", fmt.Errorf("kubernetes client is not initialized")
	}

	list, err := t.Client.StorageV1().StorageClasses().List(ctx, metav1.ListOptions{})
	if err != nil {
		return "", fmt.Errorf("failed to list storage classes: %w", err)
	}

	items := make([]StorageClassItem, 0, len(list.Items))
	for i := range list.Items {
		storageClass := &list.Items[i]
		item := StorageClassItem{
			Name:        storageClass.Name,
			Provisioner: storageClass.Provisioner,
			IsDefault:   isDefaultStorageClass(storageClass),
		}
		if storageClass.ReclaimPolicy != nil {
			item.ReclaimPolicy = string(*storageClass.ReclaimPolicy)
		}
		if storageClass.VolumeBindingMode != nil {
			item.VolumeBindingMode = string(*storageClass.VolumeBindingMode)
		}
		if storageClass.AllowVolumeExpansion != nil {
			item.AllowVolumeExpansion = *storageClass.AllowVolumeExpansion
		}
		items = append(items, item)
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].Name < items[j].Name
	})

	response := ListStorageClassesResponse{
		StorageClasses: items,
		Total:          len(items),
	}
	responseJSON, err := json.MarshalIndent(response, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal storage classes: %w", err)
	}
	return string(responseJSON), nil
}
