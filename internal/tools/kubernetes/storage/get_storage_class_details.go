package storage

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	storagev1 "k8s.io/api/storage/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	clientset "k8s.io/client-go/kubernetes"
)

type StorageClassDetailsClient struct {
	Client clientset.Interface
}

type StorageClassDetails struct {
	Name                 string            `json:"name"`
	Provisioner          string            `json:"provisioner"`
	ReclaimPolicy        string            `json:"reclaimPolicy"`
	VolumeBindingMode    string            `json:"volumeBindingMode"`
	AllowVolumeExpansion bool              `json:"allowVolumeExpansion"`
	Parameters           map[string]string `json:"parameters"`
	MountOptions         []string          `json:"mountOptions"`
	IsDefault            bool              `json:"isDefault"`
	CreatedAt            string            `json:"createdAt"`
}

type GetStorageClassDetailsInput struct {
	Name string `json:"name"`
}

type GetStorageClassInput struct {
	Name string `json:"name"`
}

func (t StorageClassDetailsClient) Name() string {
	return "get_storage_class_details"
}

func (t StorageClassDetailsClient) Description() string {
	return `Retrieves detailed configuration information about a specific Kubernetes StorageClass.

Use this tool to investigate storage provisioning and configuration issues.

Returns:
- StorageClass name
- Provisioner responsible for creating PersistentVolumes
- Reclaim policy (Delete or Retain)
- Volume binding mode (Immediate or WaitForFirstConsumer)
- Whether volume expansion is allowed
- Storage provisioner parameters
- Mount options
- Whether it is the default StorageClass
- Creation timestamp

Use this tool when:
- Investigating why a PersistentVolumeClaim is stuck in Pending state.
- Checking which provisioner is responsible for dynamic volume provisioning.
- Understanding volume binding behavior.
- Checking whether a StorageClass supports volume expansion.
- Investigating storage configuration or provisioning problems.

The StorageClass is a cluster-scoped resource, so only its name is required. No namespace is needed.

If investigating a PVC, get its storageClassName from get_pvc_details and use it as the name input for this tool.`
}

func (t StorageClassDetailsClient) Call(ctx context.Context, input string) (string, error) {
	if t.Client == nil {
		return "", fmt.Errorf("kubernetes client is not initialized")
	}

	var params GetStorageClassDetailsInput

	if err := json.Unmarshal([]byte(input), &params); err != nil {
		return "", fmt.Errorf("failed to parse input: %w", err)
	}

	params.Name = strings.TrimSpace(params.Name)

	if params.Name == "" {
		return "", fmt.Errorf("storage class name is required")
	}
	storageClass, err := t.Client.StorageV1().StorageClasses().Get(ctx, params.Name, metav1.GetOptions{})
	if err != nil {
		return "", fmt.Errorf("failed to get StorageClass %q: %w", params.Name, err)
	}
	mountOptions := make([]string, 0, len(storageClass.MountOptions))
	mountOptions = append(mountOptions, storageClass.MountOptions...)

	parameters := make(map[string]string, len(storageClass.Parameters))
	for key, value := range storageClass.Parameters {
		parameters[key] = value
	}

	allowVolumeExpansion := false
	if storageClass.AllowVolumeExpansion != nil {
		allowVolumeExpansion = *storageClass.AllowVolumeExpansion
	}

	reclaimPolicy := ""
	if storageClass.ReclaimPolicy != nil {
		reclaimPolicy = string(*storageClass.ReclaimPolicy)
	}

	volumeBindingMode := ""
	if storageClass.VolumeBindingMode != nil {
		volumeBindingMode = string(*storageClass.VolumeBindingMode)
	}

	details := StorageClassDetails{
		Name:                 storageClass.Name,
		Provisioner:          storageClass.Provisioner,
		ReclaimPolicy:        reclaimPolicy,
		VolumeBindingMode:    volumeBindingMode,
		AllowVolumeExpansion: allowVolumeExpansion,
		Parameters:           parameters,
		MountOptions:         mountOptions,
		IsDefault:            isDefaultStorageClass(storageClass),
		CreatedAt:            storageClass.CreationTimestamp.Format(time.RFC3339),
	}

	responseJSON, err := json.MarshalIndent(details, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal StorageClass details: %w", err)
	}
	return string(responseJSON), nil
}

func isDefaultStorageClass(storageClass *storagev1.StorageClass) bool {
	if storageClass.Annotations == nil {
		return false
	}
	if storageClass.Annotations["storageclass.kubernetes.io/is-default-class"] == "true" {
		return true
	}
	return storageClass.Annotations["storageclass.beta.kubernetes.io/is-default-class"] == "true"
}
