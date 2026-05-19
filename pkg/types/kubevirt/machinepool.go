package kubevirt

// MachinePool stores the configuration for a machine pool installed on KubeVirt.
type MachinePool struct {
	// NumCPUs is the number of virtual CPUs to assign to each VM.
	// +optional
	NumCPUs int32 `json:"cpus,omitempty"`

	// MemoryMiB is the size of a VM's memory in MiB.
	// +optional
	MemoryMiB int32 `json:"memoryMiB,omitempty"`

	// RootVolumeSizeGiB is the size of the root disk in GiB.
	// +optional
	RootVolumeSizeGiB int32 `json:"rootVolumeSizeGiB,omitempty"`

	// StorageClass overrides the platform-level storage class for this pool.
	// +optional
	StorageClass string `json:"storageClass,omitempty"`

	// NetworkInterfaceMultiQueue enables virtio multi-queue for network interfaces,
	// improving network throughput for high-bandwidth workloads.
	// +optional
	NetworkInterfaceMultiQueue bool `json:"networkInterfaceMultiQueue,omitempty"`
}

// Set sets the values from `required` to `p`.
func (p *MachinePool) Set(required *MachinePool) {
	if required == nil || p == nil {
		return
	}
	if required.NumCPUs != 0 {
		p.NumCPUs = required.NumCPUs
	}
	if required.MemoryMiB != 0 {
		p.MemoryMiB = required.MemoryMiB
	}
	if required.RootVolumeSizeGiB != 0 {
		p.RootVolumeSizeGiB = required.RootVolumeSizeGiB
	}
	if required.StorageClass != "" {
		p.StorageClass = required.StorageClass
	}
	if required.NetworkInterfaceMultiQueue {
		p.NetworkInterfaceMultiQueue = required.NetworkInterfaceMultiQueue
	}
}
