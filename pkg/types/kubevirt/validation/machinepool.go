package validation

import (
	"k8s.io/apimachinery/pkg/util/validation/field"

	"github.com/openshift/installer/pkg/types/kubevirt"
)

// ValidateMachinePool checks that the specified machine pool is valid.
func ValidateMachinePool(p *kubevirt.MachinePool, fldPath *field.Path) field.ErrorList {
	allErrs := field.ErrorList{}

	if p.NumCPUs < 0 {
		allErrs = append(allErrs, field.Invalid(fldPath.Child("cpus"), p.NumCPUs, "number of CPUs must not be negative"))
	}
	if p.MemoryMiB < 0 {
		allErrs = append(allErrs, field.Invalid(fldPath.Child("memoryMiB"), p.MemoryMiB, "memory must not be negative"))
	}
	if p.RootVolumeSizeGiB < 0 {
		allErrs = append(allErrs, field.Invalid(fldPath.Child("rootVolumeSizeGiB"), p.RootVolumeSizeGiB, "root volume size must not be negative"))
	}

	return allErrs
}
