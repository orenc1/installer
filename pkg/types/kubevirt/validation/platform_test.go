package validation

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"k8s.io/apimachinery/pkg/util/validation/field"

	"github.com/openshift/installer/pkg/types/kubevirt"
)

func validBridgePlatform() *kubevirt.Platform {
	return &kubevirt.Platform{
		InfraClusterKubeconfig: "/path/to/kubeconfig",
		Namespace:              "test-ns",
		StorageClass:           "standard",
		NetworkMode:            kubevirt.BridgeNetworkMode,
		NetworkName:            "default/br-ext",
		APIVIPs:                []string{"192.168.1.100"},
		IngressVIPs:            []string{"192.168.1.101"},
	}
}

func validPodPlatform() *kubevirt.Platform {
	return &kubevirt.Platform{
		InfraClusterKubeconfig: "/path/to/kubeconfig",
		Namespace:              "test-ns",
		StorageClass:           "standard",
		NetworkMode:            kubevirt.PodNetworkMode,
		APIServiceType:         "LoadBalancer",
		IngressServiceType:     "LoadBalancer",
	}
}

func TestValidatePlatform(t *testing.T) {
	cases := []struct {
		name     string
		platform *kubevirt.Platform
		wantErrs int
	}{
		{
			name:     "valid bridge platform",
			platform: validBridgePlatform(),
			wantErrs: 0,
		},
		{
			name:     "valid pod platform",
			platform: validPodPlatform(),
			wantErrs: 0,
		},
		{
			name: "missing infra kubeconfig",
			platform: func() *kubevirt.Platform {
				p := validBridgePlatform()
				p.InfraClusterKubeconfig = ""
				return p
			}(),
			wantErrs: 1,
		},
		{
			name: "missing namespace",
			platform: func() *kubevirt.Platform {
				p := validBridgePlatform()
				p.Namespace = ""
				return p
			}(),
			wantErrs: 1,
		},
		{
			name: "missing storage class",
			platform: func() *kubevirt.Platform {
				p := validBridgePlatform()
				p.StorageClass = ""
				return p
			}(),
			wantErrs: 1,
		},
		{
			name: "bridge mode missing network name",
			platform: func() *kubevirt.Platform {
				p := validBridgePlatform()
				p.NetworkName = ""
				return p
			}(),
			wantErrs: 1,
		},
		{
			name: "bridge mode missing API VIPs",
			platform: func() *kubevirt.Platform {
				p := validBridgePlatform()
				p.APIVIPs = nil
				return p
			}(),
			wantErrs: 1,
		},
		{
			name: "bridge mode missing Ingress VIPs",
			platform: func() *kubevirt.Platform {
				p := validBridgePlatform()
				p.IngressVIPs = nil
				return p
			}(),
			wantErrs: 1,
		},
		{
			name: "pod mode missing API service type",
			platform: func() *kubevirt.Platform {
				p := validPodPlatform()
				p.APIServiceType = ""
				return p
			}(),
			wantErrs: 1,
		},
		{
			name: "pod mode missing Ingress service type",
			platform: func() *kubevirt.Platform {
				p := validPodPlatform()
				p.IngressServiceType = ""
				return p
			}(),
			wantErrs: 1,
		},
		{
			name: "too many API VIPs",
			platform: func() *kubevirt.Platform {
				p := validBridgePlatform()
				p.APIVIPs = []string{"1.1.1.1", "2.2.2.2", "3.3.3.3"}
				return p
			}(),
			wantErrs: 1,
		},
		{
			name: "invalid network mode",
			platform: func() *kubevirt.Platform {
				p := validBridgePlatform()
				p.NetworkMode = "Invalid"
				return p
			}(),
			wantErrs: 1,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			errs := ValidatePlatform(tc.platform, field.NewPath("test"))
			assert.Len(t, errs, tc.wantErrs, "unexpected number of errors: %v", errs)
		})
	}
}
