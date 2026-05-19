package defaults

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/openshift/installer/pkg/types/kubevirt"
)

func TestSetPlatformDefaults(t *testing.T) {
	t.Run("sets bridge as default network mode", func(t *testing.T) {
		p := &kubevirt.Platform{}
		SetPlatformDefaults(p)
		assert.Equal(t, kubevirt.BridgeNetworkMode, p.NetworkMode)
	})

	t.Run("does not override explicit network mode", func(t *testing.T) {
		p := &kubevirt.Platform{NetworkMode: kubevirt.PodNetworkMode}
		SetPlatformDefaults(p)
		assert.Equal(t, kubevirt.PodNetworkMode, p.NetworkMode)
	})

	t.Run("sets default service types in pod mode", func(t *testing.T) {
		p := &kubevirt.Platform{NetworkMode: kubevirt.PodNetworkMode}
		SetPlatformDefaults(p)
		assert.Equal(t, "LoadBalancer", p.APIServiceType)
		assert.Equal(t, "LoadBalancer", p.IngressServiceType)
	})

	t.Run("does not set service types in bridge mode", func(t *testing.T) {
		p := &kubevirt.Platform{NetworkMode: kubevirt.BridgeNetworkMode}
		SetPlatformDefaults(p)
		assert.Empty(t, p.APIServiceType)
		assert.Empty(t, p.IngressServiceType)
	})
}

func TestDefaultMachinePoolPlatform(t *testing.T) {
	t.Run("master defaults", func(t *testing.T) {
		mp := DefaultMachinePoolPlatform("master")
		assert.Equal(t, int32(8), mp.NumCPUs)
		assert.Equal(t, int32(32768), mp.MemoryMiB)
		assert.Equal(t, int32(120), mp.RootVolumeSizeGiB)
	})

	t.Run("worker defaults", func(t *testing.T) {
		mp := DefaultMachinePoolPlatform("worker")
		assert.Equal(t, int32(4), mp.NumCPUs)
		assert.Equal(t, int32(16384), mp.MemoryMiB)
		assert.Equal(t, int32(120), mp.RootVolumeSizeGiB)
	})
}
