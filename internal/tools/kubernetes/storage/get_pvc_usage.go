package storage

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	clientset "k8s.io/client-go/kubernetes"
)

type PVCUsageResult struct {
	PVCName        string          `json:"pvcName"`
	Namespace      string          `json:"namespace"`
	CapacityBytes  uint64          `json:"capacityBytes"`
	UsedBytes      uint64          `json:"usedBytes"`
	AvailableBytes uint64          `json:"availableBytes"`
	UsedPercent    float64         `json:"usedPercent"`
	Inodes         uint64          `json:"inodes,omitempty"`
	InodesUsed     uint64          `json:"inodesUsed,omitempty"`
	InodesFree     uint64          `json:"inodesFree,omitempty"`
	Mounts         []PVCMountUsage `json:"mounts"`
}

type PVCMountUsage struct {
	Pod            string  `json:"pod"`
	Node           string  `json:"node"`
	CapacityBytes  uint64  `json:"capacityBytes"`
	UsedBytes      uint64  `json:"usedBytes"`
	AvailableBytes uint64  `json:"availableBytes"`
	UsedPercent    float64 `json:"usedPercent"`
}

type GetPVCUsage struct {
	Client clientset.Interface
}

type GetPVCUsageInput struct {
	Namespace string `json:"namespace"`
	PVCName   string `json:"pvcName"`
}

func (t GetPVCUsage) Name() string {
	return "get_pvc_usage"
}

func (t GetPVCUsage) Description() string {
	return "Retrieve current disk usage for a PersistentVolumeClaim (PVC). " +
		"Use this tool when investigating storage pressure, volumes running out of space, " +
		"or a pod whose disk usage is close to the PVC capacity. " +
		"Reads volume stats from the kubelet Summary API for the pods that mount the PVC, " +
		"so the PVC must currently be mounted by a running pod. " +
		"Requires namespace and pvcName. " +
		"Requires RBAC permission to read the nodes/proxy subresource. " +
		"Returns capacity, used, and available bytes plus a used percentage, per mounting pod. " +
		"This tool is read-only."
}

func (t GetPVCUsage) Call(ctx context.Context, input string) (string, error) {
	if t.Client == nil {
		return "", fmt.Errorf("kubernetes client is not initialized")
	}
	var params GetPVCUsageInput
	if input != "" {
		if err := json.Unmarshal([]byte(input), &params); err != nil {
			return "", fmt.Errorf("failed to parse input: %w", err)
		}
	}
	namespace := strings.TrimSpace(params.Namespace)
	pvcName := strings.TrimSpace(params.PVCName)
	if namespace == "" || pvcName == "" {
		return "", fmt.Errorf("namespace and pvcName are required")
	}

	if _, err := t.Client.CoreV1().PersistentVolumeClaims(namespace).Get(ctx, pvcName, metav1.GetOptions{}); err != nil {
		return "", fmt.Errorf("failed to get persistent volume claim: %w", err)
	}

	pods, err := t.Client.CoreV1().Pods(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return "", fmt.Errorf("failed to list pods: %w", err)
	}

	nodePods := make(map[string][]string)
	for i := range pods.Items {
		pod := &pods.Items[i]
		if pod.Spec.NodeName == "" || !podUsesPVC(pod, pvcName) {
			continue
		}
		nodePods[pod.Spec.NodeName] = append(nodePods[pod.Spec.NodeName], pod.Name)
	}
	if len(nodePods) == 0 {
		return "", fmt.Errorf("no running pod mounts PVC %q; kubelet volume stats are only available while the PVC is mounted", pvcName)
	}

	result := PVCUsageResult{
		PVCName:   pvcName,
		Namespace: namespace,
		Mounts:    []PVCMountUsage{},
	}
	restClient := t.Client.Discovery().RESTClient()
	if restClient == nil {
		return "", fmt.Errorf("failed to obtain REST client for kubelet stats")
	}

	for node, podNames := range nodePods {
		path := "/api/v1/nodes/" + node + "/proxy/stats/summary"
		raw, resClentErr := restClient.Get().AbsPath(path).DoRaw(ctx)
		if resClentErr != nil {
			return "", fmt.Errorf("failed to read kubelet stats from node %q: %w", node, err)
		}
		var summary kubeletSummary
		if marshalErr := json.Unmarshal(raw, &summary); marshalErr != nil {
			return "", fmt.Errorf("failed to parse kubelet stats from node %q: %w", node, err)
		}
		for _, pod := range summary.Pods {
			if pod.PodRef.Namespace != namespace || !contains(podNames, pod.PodRef.Name) {
				continue
			}
			for _, volume := range pod.Volume {
				if volume.PVCRef == nil || volume.PVCRef.Name != pvcName || volume.PVCRef.Namespace != namespace {
					continue
				}
				mount := PVCMountUsage{
					Pod:            pod.PodRef.Name,
					Node:           node,
					CapacityBytes:  derefUint64(volume.CapacityBytes),
					UsedBytes:      derefUint64(volume.UsedBytes),
					AvailableBytes: derefUint64(volume.AvailableBytes),
				}
				mount.UsedPercent = usedPercent(mount.UsedBytes, mount.CapacityBytes)
				result.Mounts = append(result.Mounts, mount)

				if mount.CapacityBytes >= result.CapacityBytes {
					result.CapacityBytes = mount.CapacityBytes
					result.UsedBytes = mount.UsedBytes
					result.AvailableBytes = mount.AvailableBytes
					result.Inodes = derefUint64(volume.Inodes)
					result.InodesUsed = derefUint64(volume.InodesUsed)
					result.InodesFree = derefUint64(volume.InodesFree)
				}
			}
		}
	}
	if len(result.Mounts) == 0 {
		return "", fmt.Errorf("kubelet did not report volume stats for PVC %q (the volume type may not expose usage)", pvcName)
	}
	result.UsedPercent = usedPercent(result.UsedBytes, result.CapacityBytes)

	responseJSON, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal response: %w", err)
	}
	return string(responseJSON), nil
}

type kubeletSummary struct {
	Pods []kubeletPodStats `json:"pods"`
}

type kubeletPodStats struct {
	PodRef kubeletPodRef   `json:"podRef"`
	Volume []kubeletVolume `json:"volume"`
}

type kubeletPodRef struct {
	Name      string `json:"name"`
	Namespace string `json:"namespace"`
}

type kubeletVolume struct {
	Name           string         `json:"name"`
	PVCRef         *kubeletPVCRef `json:"pvcRef"`
	CapacityBytes  *uint64        `json:"capacityBytes"`
	UsedBytes      *uint64        `json:"usedBytes"`
	AvailableBytes *uint64        `json:"availableBytes"`
	Inodes         *uint64        `json:"inodes"`
	InodesUsed     *uint64        `json:"inodesUsed"`
	InodesFree     *uint64        `json:"inodesFree"`
}

type kubeletPVCRef struct {
	Name      string `json:"name"`
	Namespace string `json:"namespace"`
}

func podUsesPVC(pod *corev1.Pod, pvcName string) bool {
	for _, volume := range pod.Spec.Volumes {
		if volume.PersistentVolumeClaim != nil && volume.PersistentVolumeClaim.ClaimName == pvcName {
			return true
		}
	}
	return false
}

func contains(values []string, target string) bool {
	return slices.Contains(values, target)
}

func derefUint64(value *uint64) uint64 {
	if value == nil {
		return 0
	}
	return *value
}

func usedPercent(used, capacity uint64) float64 {
	if capacity == 0 {
		return 0
	}
	return float64(used) / float64(capacity) * 100
}
