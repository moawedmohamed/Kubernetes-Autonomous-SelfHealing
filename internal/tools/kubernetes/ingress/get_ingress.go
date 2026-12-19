package ingress

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	networkingv1 "k8s.io/api/networking/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	clientset "k8s.io/client-go/kubernetes"
)

type IngressClient struct {
	Client clientset.Interface
}
type IngressInput struct {
	Namespace string `json:"namespace"`
	Name      string `json:"name"`
}
type IngressDetails struct {
	Name           string            `json:"name"`
	Namespace      string            `json:"namespace"`
	ClassName      string            `json:"className"`
	DefaultBackend *IngressPath      `json:"defaultBackend,omitempty"`
	Hosts          []string          `json:"hosts"`
	Rules          []IngressRule     `json:"rules"`
	TLS            []IngressTLS      `json:"tls"`
	Address        []string          `json:"address"`
	Annotations    map[string]string `json:"annotations"`
	CreatedAt      string            `json:"createdAt"`
}

type IngressRule struct {
	Host  string        `json:"host"`
	Paths []IngressPath `json:"paths"`
}

type IngressPath struct {
	Path         string `json:"path"`
	PathType     string `json:"pathType"`
	BackendType  string `json:"backendType"`
	ServiceName  string `json:"serviceName,omitempty"`
	ServicePort  string `json:"servicePort,omitempty"`
	ResourceName string `json:"resourceName,omitempty"`
	ResourceKind string `json:"resourceKind,omitempty"`
}
type IngressTLS struct {
	Hosts      []string `json:"hosts"`
	SecretName string   `json:"secretName"`
}

func (i IngressClient) Name() string {
	return "get_ingress"
}

func (i IngressClient) Description() string {
	return `Retrieves detailed configuration and routing information
				about a specific Kubernetes Ingress resource.

				Use this tool to investigate HTTP/HTTPS routing and external access issues.

				Returns:
				- Ingress name and namespace
				- IngressClass name
				- Configured hostnames
				- Default backend, if configured
				- Routing rules and paths
				- Backend Service or Resource details
				- TLS hosts and associated Secret names
				- LoadBalancer IP addresses or hostnames
				- Ingress annotations
				- Creation timestamp

				Use this tool when:
				- Investigating why an application is not accessible externally.
				- Checking how incoming traffic is routed to Kubernetes Services.
				- Verifying host and path routing configuration.
				- Investigating HTTPS and TLS configuration.
				- Identifying which Service receives traffic for a specific host or path.

				The Ingress is a namespaced resource, so both name and namespace are required.

				Use get_service_details to investigate a backend Service
				and its configuration when needed.

				This tool is read-only and does not modify Kubernetes resources.`
}

func (i IngressClient) Call(ctx context.Context, input string) (string, error) {
	if i.Client == nil {
		return "", fmt.Errorf("kubernetes client is not initialized")
	}

	var params IngressInput
	err := json.Unmarshal([]byte(input), &params)
	if err != nil {
		return "", fmt.Errorf("failed to parse input: %w", err)
	}
	params.Name = strings.TrimSpace(params.Name)
	params.Namespace = strings.TrimSpace(params.Namespace)

	if params.Name == "" || params.Namespace == "" {
		return "", fmt.Errorf("both name and namespace are required")
	}

	ingress, err := i.Client.NetworkingV1().Ingresses(params.Namespace).Get(ctx, params.Name, metav1.GetOptions{})
	if err != nil {
		return "", fmt.Errorf("failed to retrieve Ingress: %w", err)
	}
	rules := make([]IngressRule, 0, len(ingress.Spec.Rules))
	for _, rule := range ingress.Spec.Rules {
		if rule.HTTP != nil {
			ingressRule := IngressRule{
				Host:  rule.Host,
				Paths: make([]IngressPath, 0, len(rule.HTTP.Paths)),
			}
			for _, path := range rule.HTTP.Paths {
				if path.PathType == nil {
					return "", fmt.Errorf("pathType is nil for path %s in rule for host %s", path.Path, rule.Host)
				}
				ingressPath := ingressPathFromBackend(path.Backend)
				ingressPath.Path = path.Path
				ingressPath.PathType = string(*path.PathType)
				ingressRule.Paths = append(ingressRule.Paths, ingressPath)
			}
			rules = append(rules, ingressRule)
		}
	}
	tls := make([]IngressTLS, 0, len(ingress.Spec.TLS))
	for _, t := range ingress.Spec.TLS {
		tls = append(tls, IngressTLS{
			Hosts:      t.Hosts,
			SecretName: t.SecretName,
		})
	}
	addresses := make([]string, 0, len(ingress.Status.LoadBalancer.Ingress))

	for _, lb := range ingress.Status.LoadBalancer.Ingress {
		if lb.IP != "" {
			addresses = append(addresses, lb.IP)
		}

		if lb.Hostname != "" {
			addresses = append(addresses, lb.Hostname)
		}

	}
	hosts := make([]string, 0, len(ingress.Spec.Rules))
	seenHosts := make(map[string]struct{}, len(ingress.Spec.Rules))
	for _, rule := range ingress.Spec.Rules {
		if rule.Host == "" {
			continue
		}
		if _, ok := seenHosts[rule.Host]; ok {
			continue
		}
		seenHosts[rule.Host] = struct{}{}
		hosts = append(hosts, rule.Host)
	}
	annotations := ingress.Annotations
	if annotations == nil {
		annotations = map[string]string{}
	}
	details := IngressDetails{
		Name:        ingress.Name,
		Namespace:   ingress.Namespace,
		ClassName:   "",
		Hosts:       hosts,
		Rules:       rules,
		TLS:         tls,
		Address:     addresses,
		Annotations: annotations,
		CreatedAt:   ingress.CreationTimestamp.Format(time.RFC3339),
	}
	if ingress.Spec.IngressClassName != nil {
		details.ClassName = *ingress.Spec.IngressClassName
	}
	if ingress.Spec.DefaultBackend != nil {
		defaultBackend := ingressPathFromBackend(*ingress.Spec.DefaultBackend)
		details.DefaultBackend = &defaultBackend
	}

	resultBytes, err := json.Marshal(details)
	if err != nil {
		return "", fmt.Errorf("failed to marshal Ingress details: %w", err)
	}
	return string(resultBytes), nil
}

func ingressPathFromBackend(backend networkingv1.IngressBackend) IngressPath {
	path := IngressPath{}
	if backend.Service != nil {
		path.BackendType = "Service"
		path.ServiceName = backend.Service.Name
		if backend.Service.Port.Name != "" {
			path.ServicePort = backend.Service.Port.Name
		} else {
			path.ServicePort = fmt.Sprintf("%d", backend.Service.Port.Number)
		}
	} else if backend.Resource != nil {
		path.BackendType = "Resource"
		path.ResourceName = backend.Resource.Name
		path.ResourceKind = backend.Resource.Kind
	}
	return path
}
