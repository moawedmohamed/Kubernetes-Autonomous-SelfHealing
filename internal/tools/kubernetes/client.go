package kubernetes

import (
	clientset "k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

func NewClient() (clientset.Interface, error) {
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
	client, err := clientset.NewForConfig(config)
	if err != nil {
		return nil, err
	}
	return client, nil
}
