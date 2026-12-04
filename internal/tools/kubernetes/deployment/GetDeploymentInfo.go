package kubernetes

import (
	"context"
	"encoding/json"
	"fmt"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	clientset "k8s.io/client-go/kubernetes"
)

type DeploymentInfo struct {
	Client clientset.Interface
}
type DeploymentInfoInput struct {
	Namespace      string `json:"namespace"`
	DeploymentName string `json:"deploymentName"`
}

func (d DeploymentInfo) Name() string {
	return "get_deployment_info"
}

func (d DeploymentInfo) Description() string {
	return "Get details of a specific deployment in the Kubernetes cluster. Input should be in the format 'namespace/deployment_name'."
}

func (d DeploymentInfo) Call(ctx context.Context, input string) (string, error) {
	var deploymentInput DeploymentInfoInput
	err := json.Unmarshal([]byte(input), &deploymentInput)
	if err != nil {
		return "", fmt.Errorf("failed to parse input: %v", err)
	}

	if deploymentInput.Namespace == "" || deploymentInput.DeploymentName == "" {
		return "", fmt.Errorf("namespace and deploymentName must be provided")
	}

	deployment, err := d.Client.AppsV1().Deployments(deploymentInput.Namespace).Get(ctx, deploymentInput.DeploymentName, metav1.GetOptions{})
	if err != nil {
		return "", fmt.Errorf("failed to get deployment details: %v", err)
	}
	deploymentDetails, err := json.MarshalIndent(deployment, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal deployment details: %v", err)
	}
	return string(deploymentDetails), nil
}
