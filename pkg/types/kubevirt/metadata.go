package kubevirt

// Metadata contains KubeVirt metadata (e.g. for uninstalling the cluster).
type Metadata struct {
	// InfraClusterKubeconfig is the path to the kubeconfig for the infra cluster.
	InfraClusterKubeconfig string `json:"infraClusterKubeconfig"`
	// Namespace is the namespace on the infra cluster where tenant resources live.
	Namespace string `json:"namespace"`
}
