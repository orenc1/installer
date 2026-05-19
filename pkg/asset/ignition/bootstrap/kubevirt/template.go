package kubevirt

import (
	"github.com/openshift/installer/pkg/types/kubevirt"
)

// TemplateData holds data specific to templates used for the kubevirt platform.
type TemplateData struct {
	// APIVIPs are the Virtual IP addresses for the API server.
	APIVIPs []string
	// IngressVIPs are the Virtual IP addresses for ingress.
	IngressVIPs []string
	// ClusterDomain is the cluster's full domain.
	ClusterDomain string
	// HasVIPs indicates whether the platform uses self-managed VIPs (bridge mode).
	HasVIPs bool
}

// GetTemplateData returns platform-specific data for bootstrap templates.
func GetTemplateData(config *kubevirt.Platform, clusterDomain string) *TemplateData {
	return &TemplateData{
		APIVIPs:       config.APIVIPs,
		IngressVIPs:   config.IngressVIPs,
		ClusterDomain: clusterDomain,
		HasVIPs:       len(config.APIVIPs) > 0,
	}
}
