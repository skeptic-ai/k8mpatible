package client

import (
	"testing"

	"github.com/Masterminds/semver/v3"
)

// Upstream matrices describe support or testing, not proof of failure outside it.
func TestDecember2026CompatibilityBoundaries(t *testing.T) {
	for _, tc := range []struct {
		file, tool, release, target string
		want                        int
	}{
		{"external-secrets", "external-secrets", "2.14.0", "1.37.0", Compatible},
		{"external-secrets", "external-secrets", "2.14.0", "1.37.9", Compatible},
		{"external-secrets", "external-secrets", "2.14.0", "1.38.0", NotCompatible},
		{"opentelemetry-collector", "opentelemetry-operator", "0.162.0", "1.25.0", Compatible},
		{"opentelemetry-collector", "opentelemetry-operator", "0.162.0", "1.37.9", Compatible},
		{"opentelemetry-collector", "opentelemetry-operator", "0.162.0", "1.38.0", NotCompatible},
		{"opentelemetry-collector", "opentelemetry-operator", "0.163.0", "1.25.0", Compatible},
		{"opentelemetry-collector", "opentelemetry-operator", "0.163.0", "1.37.9", Compatible},
		{"opentelemetry-collector", "opentelemetry-operator", "0.163.0", "1.38.0", NotCompatible},
		{"external-dns", "external-dns", "0.24.0", "1.20.9", NotCompatible},
		{"external-dns", "external-dns", "0.24.0", "1.21.0", Compatible},
		{"external-dns", "external-dns", "0.24.0", "1.37.3", Compatible},
		{"istio", "Istio", "1.32.0", "1.33.0", Compatible},
		{"istio", "Istio", "1.32.0", "1.37.9", Compatible},
		{"istio", "Istio", "1.32.0", "1.38.0", NotCompatible},
		{"kyverno", "kyverno", "1.20.0", "1.34.0", Compatible},
		{"kyverno", "kyverno", "1.20.0", "1.37.9", Compatible},
		{"kyverno", "kyverno", "1.20.0", "1.38.0", NotCompatible},
		{"nginx-ingress", "nginx-ingress-controller", "5.8.1", "1.30.0", Compatible},
		{"nginx-ingress", "nginx-ingress-controller", "5.8.1", "1.37.9", Compatible},
		{"nginx-ingress", "nginx-ingress-controller", "5.8.1", "1.38.0", NotCompatible},
		{"flux", "flux", "2.10.1", "1.35.1", NotCompatible},
		{"flux", "flux", "2.10.1", "1.35.2", Compatible},
		{"flux", "flux", "2.10.1", "1.36.0", NotCompatible},
		{"flux", "flux", "2.10.1", "1.36.1", Compatible},
		{"flux", "flux", "2.10.1", "1.37.9", Compatible},
		{"flux", "flux", "2.10.1", "1.38.0", NotCompatible},
		{"argocd", "argocd", "3.6.3", "1.34.0", Compatible},
		{"argocd", "argocd", "3.6.3", "1.37.9", Compatible},
		{"argocd", "argocd", "3.6.3", "1.38.0", NotCompatible},
		{"external-secrets", "external-secrets", "2.15.0", "1.37.0", Compatible},
		{"external-secrets", "external-secrets", "2.15.0", "1.37.9", Compatible},
		{"external-secrets", "external-secrets", "2.15.0", "1.38.0", NotCompatible},
		{"opentelemetry-collector", "opentelemetry-operator", "0.164.0", "1.25.0", Compatible},
		{"opentelemetry-collector", "opentelemetry-operator", "0.164.0", "1.37.9", Compatible},
		{"opentelemetry-collector", "opentelemetry-operator", "0.164.0", "1.38.0", NotCompatible},
		{"velero", "velero", "1.19.0", "1.18.0", Compatible},
		{"velero", "velero", "1.19.0", "1.35.9", Compatible},
		{"velero", "velero", "1.19.0", "1.36.0", Compatible},
		{"velero", "velero", "1.19.0", "1.37.9", Compatible},
		{"velero", "velero", "1.19.0", "1.38.0", NotCompatible},
	} {
		t.Run(tc.tool+"/"+tc.release+"/"+tc.target, func(t *testing.T) {
			graph, err := LoadGraphFromYAML("compatibility/" + tc.file + ".yaml")
			if err != nil {
				t.Fatal(err)
			}
			got, reason := graph.CheckCompatibility(tc.tool, semver.MustParse(tc.release), Kubernetes, semver.MustParse(tc.target))
			if got != tc.want {
				t.Errorf("got %d (%s), want %d", got, reason, tc.want)
			}
		})
	}
}

func TestDecember2026OperatorCertManagerBoundaries(t *testing.T) {
	graph, err := LoadGraphFromYAML("compatibility/opentelemetry-collector.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for _, release := range []string{"0.162.0", "0.163.0", "0.164.0"} {
		for _, tc := range []struct {
			version string
			want    int
		}{
			{"1.0.0", Compatible}, {"1.99.9", Compatible}, {"2.0.0", NotCompatible},
		} {
			t.Run(release+"/"+tc.version, func(t *testing.T) {
				got, reason := graph.CheckCompatibility("opentelemetry-operator", semver.MustParse(release), "cert-manager", semver.MustParse(tc.version))
				if got != tc.want {
					t.Errorf("got %d (%s), want %d", got, reason, tc.want)
				}
			})
		}
	}
}
