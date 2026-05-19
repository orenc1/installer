package validation

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"k8s.io/apimachinery/pkg/util/validation/field"

	"github.com/openshift/installer/pkg/types/kubevirt"
)

func TestValidateMachinePool(t *testing.T) {
	cases := []struct {
		name     string
		pool     *kubevirt.MachinePool
		wantErrs int
	}{
		{
			name: "valid machine pool",
			pool: &kubevirt.MachinePool{
				NumCPUs:           4,
				MemoryMiB:         16384,
				RootVolumeSizeGiB: 120,
			},
			wantErrs: 0,
		},
		{
			name:     "empty machine pool defaults",
			pool:     &kubevirt.MachinePool{},
			wantErrs: 0,
		},
		{
			name: "negative CPUs",
			pool: &kubevirt.MachinePool{
				NumCPUs: -1,
			},
			wantErrs: 1,
		},
		{
			name: "negative memory",
			pool: &kubevirt.MachinePool{
				MemoryMiB: -1,
			},
			wantErrs: 1,
		},
		{
			name: "negative root volume",
			pool: &kubevirt.MachinePool{
				RootVolumeSizeGiB: -1,
			},
			wantErrs: 1,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			errs := ValidateMachinePool(tc.pool, field.NewPath("test"))
			assert.Len(t, errs, tc.wantErrs, "unexpected number of errors: %v", errs)
		})
	}
}
