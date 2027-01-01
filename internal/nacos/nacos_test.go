package nacos

import (
	"testing"
)

func TestGetJSONDataIncludesInstanceMetadata(t *testing.T) {
	n := &Nacos{
		Clusterdata: map[string]ClusterStatus{
			"127.0.0.1:8848": {
				HealthInstance: []ServerInstance{
					{
						NamespaceName: "prod",
						ServiceName:   "order-service",
						IpAddr:        "10.0.0.1:8080",
						Hostname:      "node-1",
						Weight:        "1.0",
						Pid:           "1234",
						Ip:            "10.0.0.1",
						Port:          "8080",
						GroupName:     "DEFAULT_GROUP",
						Container:     "否",
						Metadata: map[string]string{
							"contextPath":             "/orders",
							"management.context-path": "/actuator",
							"service":                 "should-not-override",
						},
					},
				},
			},
		},
	}

	res, err := n.GetJSONData("json", false)
	if err != nil {
		t.Fatalf("GetJSONData returned error: %v", err)
	}
	targets, ok := res.([]NacosTarget)
	if !ok || len(targets) != 1 {
		t.Fatalf("expected 1 NacosTarget, got %#v", res)
	}
	labels := targets[0].Labels
	if got := labels["contextPath"]; got != "/orders" {
		t.Fatalf("expected contextPath=/orders, got %q", got)
	}
	if got := labels["management_context_path"]; got != "/actuator" {
		t.Fatalf("expected management_context_path=/actuator, got %q", got)
	}
	if got := labels["service"]; got != "order-service" {
		t.Fatalf("expected built-in service label not to be overridden by metadata, got %q", got)
	}
}

func TestSanitizeMetadataLabelKey(t *testing.T) {
	cases := map[string]string{
		"contextPath":             "contextPath",
		"management.context-path": "management_context_path",
		"9lives":                  "_9lives",
		"":                        "",
	}
	for in, want := range cases {
		if got := sanitizeMetadataLabelKey(in); got != want {
			t.Fatalf("sanitizeMetadataLabelKey(%q) = %q, want %q", in, got, want)
		}
	}
}
