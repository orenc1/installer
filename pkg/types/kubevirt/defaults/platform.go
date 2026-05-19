package defaults

import (
	"github.com/openshift/installer/pkg/types/kubevirt"
)

const (
	defaultCPUsMaster         int32 = 8
	defaultCPUsWorker         int32 = 4
	defaultMemoryMiBMaster    int32 = 32768
	defaultMemoryMiBWorker    int32 = 16384
	defaultRootVolumeSizeGiB  int32 = 120
	defaultNetworkMode              = kubevirt.BridgeNetworkMode
	defaultAPIServiceType           = "LoadBalancer"
	defaultIngressServiceType       = "LoadBalancer"
)

// SetPlatformDefaults sets the defaults for the platform.
func SetPlatformDefaults(p *kubevirt.Platform) {
	if p.NetworkMode == "" {
		p.NetworkMode = defaultNetworkMode
	}
	if p.NetworkMode == kubevirt.PodNetworkMode {
		if p.APIServiceType == "" {
			p.APIServiceType = defaultAPIServiceType
		}
		if p.IngressServiceType == "" {
			p.IngressServiceType = defaultIngressServiceType
		}
	}
}

// DefaultMachinePoolPlatform returns the default machine pool configuration
// for the given role.
func DefaultMachinePoolPlatform(role string) kubevirt.MachinePool {
	var cpus, memory int32
	switch role {
	case "master":
		cpus = defaultCPUsMaster
		memory = defaultMemoryMiBMaster
	default:
		cpus = defaultCPUsWorker
		memory = defaultMemoryMiBWorker
	}
	return kubevirt.MachinePool{
		NumCPUs:           cpus,
		MemoryMiB:         memory,
		RootVolumeSizeGiB: defaultRootVolumeSizeGiB,
	}
}
