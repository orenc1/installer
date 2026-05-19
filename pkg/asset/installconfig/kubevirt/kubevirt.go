package kubevirt

import (
	"fmt"

	survey "github.com/AlecAivazis/survey/v2"

	"github.com/openshift/installer/pkg/types/kubevirt"
)

// Platform collects kubevirt-specific configuration via interactive prompts.
func Platform() (*kubevirt.Platform, error) {
	var infraKubeconfig string
	if err := survey.Ask([]*survey.Question{
		{
			Prompt: &survey.Input{
				Message: "Infra Cluster Kubeconfig",
				Help:    "The path to the kubeconfig file for the infrastructure cluster where KubeVirt (OpenShift Virtualization) is running.",
			},
			Validate: survey.Required,
		},
	}, &infraKubeconfig); err != nil {
		return nil, fmt.Errorf("failed to get infra cluster kubeconfig: %w", err)
	}

	var namespace string
	if err := survey.Ask([]*survey.Question{
		{
			Prompt: &survey.Input{
				Message: "Namespace",
				Help:    "The namespace on the infra cluster where the tenant cluster VMs and resources will be created.",
			},
			Validate: survey.Required,
		},
	}, &namespace); err != nil {
		return nil, fmt.Errorf("failed to get namespace: %w", err)
	}

	var storageClass string
	if err := survey.Ask([]*survey.Question{
		{
			Prompt: &survey.Input{
				Message: "Storage Class",
				Help:    "The storage class on the infra cluster used for VM disk PVCs.",
			},
			Validate: survey.Required,
		},
	}, &storageClass); err != nil {
		return nil, fmt.Errorf("failed to get storage class: %w", err)
	}

	networkMode := kubevirt.BridgeNetworkMode
	var networkModeStr string
	if err := survey.Ask([]*survey.Question{
		{
			Prompt: &survey.Select{
				Message: "Network Mode",
				Options: []string{string(kubevirt.BridgeNetworkMode), string(kubevirt.PodNetworkMode)},
				Default: string(kubevirt.BridgeNetworkMode),
				Help:    "Bridge mode connects VMs to a Multus bridge network for direct external access. Pod mode uses pod networking with masquerade.",
			},
		},
	}, &networkModeStr); err != nil {
		return nil, fmt.Errorf("failed to get network mode: %w", err)
	}
	networkMode = kubevirt.NetworkMode(networkModeStr)

	p := &kubevirt.Platform{
		InfraClusterKubeconfig: infraKubeconfig,
		Namespace:              namespace,
		StorageClass:           storageClass,
		NetworkMode:            networkMode,
	}

	if networkMode == kubevirt.BridgeNetworkMode {
		var networkName string
		if err := survey.Ask([]*survey.Question{
			{
				Prompt: &survey.Input{
					Message: "Network Attachment Definition",
					Help:    "The name of the Multus NetworkAttachmentDefinition (e.g., 'default/br-ext') for bridge mode networking.",
				},
				Validate: survey.Required,
			},
		}, &networkName); err != nil {
			return nil, fmt.Errorf("failed to get network name: %w", err)
		}
		p.NetworkName = networkName

		var apiVIP string
		if err := survey.Ask([]*survey.Question{
			{
				Prompt: &survey.Input{
					Message: "API VIP",
					Help:    "The virtual IP address for the API server on the bridge network.",
				},
				Validate: survey.Required,
			},
		}, &apiVIP); err != nil {
			return nil, fmt.Errorf("failed to get API VIP: %w", err)
		}
		p.APIVIPs = []string{apiVIP}

		var ingressVIP string
		if err := survey.Ask([]*survey.Question{
			{
				Prompt: &survey.Input{
					Message: "Ingress VIP",
					Help:    "The virtual IP address for ingress on the bridge network.",
				},
				Validate: survey.Required,
			},
		}, &ingressVIP); err != nil {
			return nil, fmt.Errorf("failed to get Ingress VIP: %w", err)
		}
		p.IngressVIPs = []string{ingressVIP}
	} else {
		p.APIServiceType = "LoadBalancer"
		p.IngressServiceType = "LoadBalancer"
	}

	return p, nil
}
