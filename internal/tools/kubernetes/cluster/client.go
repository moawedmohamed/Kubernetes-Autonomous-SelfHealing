package cluster

import (
	"fmt"

	clientset "k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
	metricsclient "k8s.io/metrics/pkg/client/clientset/versioned"
)

type Clients struct {
	Kubernetes clientset.Interface
	Metrics    metricsclient.Interface
}

func NewClients() (*Clients, error) {
	config, err := rest.InClusterConfig()
	if err != nil {
		loadingRules := clientcmd.NewDefaultClientConfigLoadingRules()
		config, err = clientcmd.
			NewNonInteractiveDeferredLoadingClientConfig(loadingRules, &clientcmd.ConfigOverrides{}).
			ClientConfig()
		if err != nil {
			return nil, err
		}
	}
	return NewClientsFromConfig(config)
}

// NewClientsFromConfig builds Kubernetes and metrics clients from an existing
// REST config. It does not contact the cluster.
func NewClientsFromConfig(config *rest.Config) (*Clients, error) {
	if config == nil {
		return nil, fmt.Errorf("rest config is nil")
	}
	kubeClient, err := clientset.NewForConfig(config)
	if err != nil {
		return nil, err
	}
	metricsClient, err := metricsclient.NewForConfig(config)
	if err != nil {
		return nil, err
	}
	return &Clients{Kubernetes: kubeClient, Metrics: metricsClient}, nil
}

func NewClient() (clientset.Interface, error) {
	clients, err := NewClients()
	if err != nil {
		return nil, err
	}
	return clients.Kubernetes, nil
}
