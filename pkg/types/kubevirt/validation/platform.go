package validation

import (
	"k8s.io/apimachinery/pkg/util/validation/field"

	"github.com/openshift/installer/pkg/types/kubevirt"
)

// ValidatePlatform checks that the specified platform is valid.
func ValidatePlatform(p *kubevirt.Platform, fldPath *field.Path) field.ErrorList {
	allErrs := field.ErrorList{}

	if p.InfraClusterKubeconfig == "" {
		allErrs = append(allErrs, field.Required(fldPath.Child("infraClusterKubeconfig"), "must specify the path to the infra cluster kubeconfig"))
	}
	if p.Namespace == "" {
		allErrs = append(allErrs, field.Required(fldPath.Child("namespace"), "must specify the namespace for tenant resources"))
	}
	if p.StorageClass == "" {
		allErrs = append(allErrs, field.Required(fldPath.Child("storageClass"), "must specify a storage class for VM disks"))
	}

	switch p.NetworkMode {
	case kubevirt.BridgeNetworkMode:
		if p.NetworkName == "" {
			allErrs = append(allErrs, field.Required(fldPath.Child("networkName"), "must specify the NetworkAttachmentDefinition name in Bridge mode"))
		}
		if len(p.APIVIPs) == 0 {
			allErrs = append(allErrs, field.Required(fldPath.Child("apiVIPs"), "must specify at least one API VIP in Bridge mode"))
		}
		if len(p.IngressVIPs) == 0 {
			allErrs = append(allErrs, field.Required(fldPath.Child("ingressVIPs"), "must specify at least one Ingress VIP in Bridge mode"))
		}
	case kubevirt.PodNetworkMode:
		if p.APIServiceType == "" {
			allErrs = append(allErrs, field.Required(fldPath.Child("apiServiceType"), "must specify API service type in Pod mode"))
		}
		if p.IngressServiceType == "" {
			allErrs = append(allErrs, field.Required(fldPath.Child("ingressServiceType"), "must specify Ingress service type in Pod mode"))
		}
	case "":
		// Will be defaulted
	default:
		allErrs = append(allErrs, field.NotSupported(fldPath.Child("networkMode"), p.NetworkMode, []string{string(kubevirt.BridgeNetworkMode), string(kubevirt.PodNetworkMode)}))
	}

	if len(p.APIVIPs) > 2 {
		allErrs = append(allErrs, field.TooMany(fldPath.Child("apiVIPs"), len(p.APIVIPs), 2))
	}
	if len(p.IngressVIPs) > 2 {
		allErrs = append(allErrs, field.TooMany(fldPath.Child("ingressVIPs"), len(p.IngressVIPs), 2))
	}

	if p.DefaultMachinePlatform != nil {
		allErrs = append(allErrs, ValidateMachinePool(p.DefaultMachinePlatform, fldPath.Child("defaultMachinePlatform"))...)
	}

	return allErrs
}
