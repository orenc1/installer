package kubevirt

// NetworkMode defines the networking mode for KubeVirt VMs.
// +kubebuilder:validation:Enum=Bridge;Pod
type NetworkMode string

const (
	// BridgeNetworkMode attaches VMs to a Multus bridge network for direct
	// external access on the host network.
	BridgeNetworkMode NetworkMode = "Bridge"

	// PodNetworkMode uses pod networking with masquerade. API/Ingress are
	// exposed via Services on the infra cluster.
	PodNetworkMode NetworkMode = "Pod"
)

// Platform stores any global configuration used for KubeVirt platforms.
type Platform struct {
	// InfraClusterKubeconfig is the path to the kubeconfig for the infrastructure
	// cluster where KubeVirt (OpenShift Virtualization) is running.
	InfraClusterKubeconfig string `json:"infraClusterKubeconfig"`

	// Namespace is the namespace on the infra cluster where the tenant cluster
	// resources (VMs, services, secrets) will be created.
	Namespace string `json:"namespace"`

	// NetworkMode determines how VMs are connected to the network.
	// "Bridge" (default) attaches VMs to a Multus bridge network for direct
	// external access. "Pod" uses pod networking with masquerade.
	// +kubebuilder:default=Bridge
	// +optional
	NetworkMode NetworkMode `json:"networkMode,omitempty"`

	// NetworkName is the name of the Multus NetworkAttachmentDefinition for
	// bridge mode networking (e.g., "default/br-ext"). Required when NetworkMode
	// is Bridge; ignored in Pod mode.
	// +optional
	NetworkName string `json:"networkName,omitempty"`

	// StorageClass is the storage class on the infra cluster used for VM disk PVCs.
	StorageClass string `json:"storageClass"`

	// InfraStorageClassMapping maps infra cluster storage class names to the
	// storage class names exposed in the tenant cluster by the kubevirt-csi-driver.
	// +optional
	InfraStorageClassMapping map[string]string `json:"infraStorageClassMapping,omitempty"`

	// APIServiceType is the Kubernetes Service type used to expose the tenant
	// cluster API server on the infra cluster. Used primarily in Pod network mode.
	// +kubebuilder:validation:Enum=LoadBalancer;NodePort
	// +optional
	APIServiceType string `json:"apiServiceType,omitempty"`

	// IngressServiceType is the Kubernetes Service type used to expose the tenant
	// cluster ingress on the infra cluster. Used primarily in Pod network mode.
	// +kubebuilder:validation:Enum=LoadBalancer;NodePort
	// +optional
	IngressServiceType string `json:"ingressServiceType,omitempty"`

	// APIVIPs contains the VIP(s) for the API endpoint in Bridge networking mode.
	// In dual stack clusters it contains an IPv4 and IPv6 address, otherwise only one VIP.
	// +kubebuilder:validation:MaxItems=2
	// +kubebuilder:validation:Format=ip
	// +optional
	APIVIPs []string `json:"apiVIPs,omitempty"`

	// IngressVIPs contains the VIP(s) for ingress in Bridge networking mode.
	// In dual stack clusters it contains an IPv4 and IPv6 address, otherwise only one VIP.
	// +kubebuilder:validation:MaxItems=2
	// +kubebuilder:validation:Format=ip
	// +optional
	IngressVIPs []string `json:"ingressVIPs,omitempty"`

	// DefaultMachinePlatform is the default configuration used when installing
	// on KubeVirt for machine pools which do not define their own platform
	// configuration.
	// +optional
	DefaultMachinePlatform *MachinePool `json:"defaultMachinePlatform,omitempty"`
}
