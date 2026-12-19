package ingress

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	corev1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/fake"
)

func ptr[T any](v T) *T { return &v }

func testIngress() *networkingv1.Ingress {
	pathType := networkingv1.PathTypePrefix
	resourceKind := "StorageBucket"
	created := time.Date(2024, time.May, 1, 12, 30, 0, 0, time.UTC)

	return &networkingv1.Ingress{
		ObjectMeta: metav1.ObjectMeta{
			Name:              "test-ingress",
			Namespace:         "default",
			CreationTimestamp: metav1.NewTime(created),
		},
		Spec: networkingv1.IngressSpec{
			IngressClassName: ptr("nginx"),
			DefaultBackend: &networkingv1.IngressBackend{
				Service: &networkingv1.IngressServiceBackend{
					Name: "default-svc",
					Port: networkingv1.ServiceBackendPort{Number: 80},
				},
			},
			Rules: []networkingv1.IngressRule{
				{
					Host: "example.com",
					IngressRuleValue: networkingv1.IngressRuleValue{
						HTTP: &networkingv1.HTTPIngressRuleValue{
							Paths: []networkingv1.HTTPIngressPath{
								{
									Path:     "/",
									PathType: &pathType,
									Backend: networkingv1.IngressBackend{
										Service: &networkingv1.IngressServiceBackend{
											Name: "web",
											Port: networkingv1.ServiceBackendPort{Name: "http"},
										},
									},
								},
								{
									Path:     "/bucket",
									PathType: &pathType,
									Backend: networkingv1.IngressBackend{
										Resource: &corev1.TypedLocalObjectReference{
											APIGroup: ptr("storage.example.com"),
											Kind:     resourceKind,
											Name:     "bucket",
										},
									},
								},
							},
						},
					},
				},
				{
					Host: "example.com",
				},
				{
					Host: "",
				},
			},
			TLS: []networkingv1.IngressTLS{
				{Hosts: []string{"example.com"}, SecretName: "tls-secret"},
			},
		},
		Status: networkingv1.IngressStatus{
			LoadBalancer: networkingv1.IngressLoadBalancerStatus{
				Ingress: []networkingv1.IngressLoadBalancerIngress{
					{IP: "203.0.113.10"},
					{Hostname: "lb.example.com"},
				},
			},
		},
	}
}

func TestIngressClientCall(t *testing.T) {
	tool := IngressClient{Client: fake.NewClientset(testIngress())}

	out, err := tool.Call(context.Background(), `{"namespace":"default","name":"test-ingress"}`)
	if err != nil {
		t.Fatalf("Call returned error: %v", err)
	}

	var details IngressDetails
	if err := json.Unmarshal([]byte(out), &details); err != nil {
		t.Fatalf("unmarshal output: %v", err)
	}

	if details.Name != "test-ingress" || details.Namespace != "default" {
		t.Errorf("unexpected name/namespace: %s/%s", details.Namespace, details.Name)
	}
	if details.ClassName != "nginx" {
		t.Errorf("ClassName = %q, want nginx", details.ClassName)
	}
	if want := "2024-05-01T12:30:00Z"; details.CreatedAt != want {
		t.Errorf("CreatedAt = %q, want %q", details.CreatedAt, want)
	}
	if len(details.Hosts) != 1 || details.Hosts[0] != "example.com" {
		t.Errorf("Hosts = %v, want [example.com]", details.Hosts)
	}
	if details.Annotations == nil {
		t.Error("Annotations is nil, want empty map")
	}
	if details.DefaultBackend == nil {
		t.Fatal("DefaultBackend is nil")
	}
	if details.DefaultBackend.BackendType != "Service" || details.DefaultBackend.ServiceName != "default-svc" || details.DefaultBackend.ServicePort != "80" {
		t.Errorf("unexpected DefaultBackend: %+v", *details.DefaultBackend)
	}
	if len(details.Rules) != 1 {
		t.Fatalf("Rules length = %d, want 1", len(details.Rules))
	}
	paths := details.Rules[0].Paths
	if len(paths) != 2 {
		t.Fatalf("Paths length = %d, want 2", len(paths))
	}
	if paths[0].BackendType != "Service" || paths[0].ServiceName != "web" || paths[0].ServicePort != "http" {
		t.Errorf("unexpected service path: %+v", paths[0])
	}
	if paths[1].BackendType != "Resource" || paths[1].ResourceName != "bucket" || paths[1].ResourceKind != "StorageBucket" {
		t.Errorf("unexpected resource path: %+v", paths[1])
	}
	if len(details.Address) != 2 {
		t.Errorf("Address = %v, want 2 entries", details.Address)
	}
	if len(details.TLS) != 1 || details.TLS[0].SecretName != "tls-secret" {
		t.Errorf("unexpected TLS: %+v", details.TLS)
	}
}

func TestIngressClientCallValidation(t *testing.T) {
	tool := IngressClient{Client: fake.NewClientset()}
	cases := []struct {
		name  string
		input string
	}{
		{"invalid json", `{`},
		{"missing name", `{"namespace":"default"}`},
		{"missing namespace", `{"name":"test-ingress"}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := tool.Call(context.Background(), tc.input); err == nil {
				t.Fatal("expected error, got nil")
			}
		})
	}
}

func TestIngressClientCallNotFound(t *testing.T) {
	tool := IngressClient{Client: fake.NewClientset()}
	_, err := tool.Call(context.Background(), `{"namespace":"default","name":"missing"}`)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "failed to retrieve Ingress") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestIngressClientCallNilClient(t *testing.T) {
	tool := IngressClient{}
	if _, err := tool.Call(context.Background(), `{"namespace":"default","name":"test-ingress"}`); err == nil {
		t.Fatal("expected error, got nil")
	}
}
