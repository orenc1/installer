package kubevirt

import (
	"fmt"
	"os"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"

	"github.com/openshift/installer/pkg/asset"
	"github.com/openshift/installer/pkg/asset/installconfig"
	"github.com/openshift/installer/pkg/asset/manifests/capiutils"
	kubevirttypes "github.com/openshift/installer/pkg/types/kubevirt"
)

// GenerateClusterAssets generates the KubevirtCluster and related CAPI
// infrastructure manifests for the KubeVirt platform.
func GenerateClusterAssets(installConfig *installconfig.InstallConfig, clusterID *installconfig.ClusterID) (*capiutils.GenerateClusterAssetsOutput, error) {
	ic := installConfig.Config
	platform := ic.Platform.KubeVirt

	clusterName := clusterID.InfraID

	var controlPlaneEndpointHost string
	var controlPlaneEndpointPort int64 = 6443

	if platform.NetworkMode == kubevirttypes.BridgeNetworkMode && len(platform.APIVIPs) > 0 {
		controlPlaneEndpointHost = platform.APIVIPs[0]
	} else {
		controlPlaneEndpointHost = fmt.Sprintf("api.%s.%s", ic.ObjectMeta.Name, ic.BaseDomain)
	}

	kubevirtCluster := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "infrastructure.cluster.x-k8s.io/v1alpha1",
			"kind":       "KubevirtCluster",
			"metadata": map[string]interface{}{
				"name":      clusterName,
				"namespace": capiutils.Namespace,
			},
			"spec": map[string]interface{}{
				"controlPlaneEndpoint": map[string]interface{}{
					"host": controlPlaneEndpointHost,
					"port": controlPlaneEndpointPort,
				},
				"infraClusterSecretRef": map[string]interface{}{
					"name":      fmt.Sprintf("%s-infra-credentials", clusterName),
					"namespace": capiutils.Namespace,
				},
			},
		},
	}

	if platform.NetworkMode == kubevirttypes.PodNetworkMode {
		serviceType := corev1.ServiceTypeLoadBalancer
		if platform.APIServiceType == "NodePort" {
			serviceType = corev1.ServiceTypeNodePort
		}
		spec := kubevirtCluster.Object["spec"].(map[string]interface{})
		spec["controlPlaneServiceTemplate"] = map[string]interface{}{
			"spec": map[string]interface{}{
				"type": string(serviceType),
			},
		}
	}

	infraRef := &corev1.ObjectReference{
		APIVersion: "infrastructure.cluster.x-k8s.io/v1alpha1",
		Kind:       "KubevirtCluster",
		Name:       clusterName,
		Namespace:  capiutils.Namespace,
	}

	kubeconfigData, err := os.ReadFile(platform.InfraClusterKubeconfig)
	if err != nil {
		return nil, fmt.Errorf("failed to read infra cluster kubeconfig from %s: %w", platform.InfraClusterKubeconfig, err)
	}

	infraCredentialsSecret := &corev1.Secret{
		TypeMeta: metav1.TypeMeta{
			APIVersion: "v1",
			Kind:       "Secret",
		},
		ObjectMeta: metav1.ObjectMeta{
			Name:      fmt.Sprintf("%s-infra-credentials", clusterName),
			Namespace: capiutils.Namespace,
		},
		Type: corev1.SecretTypeOpaque,
		StringData: map[string]string{
			"kubeconfig": string(kubeconfigData),
		},
	}

	return &capiutils.GenerateClusterAssetsOutput{
		Manifests: []*asset.RuntimeFile{
			{
				Object: kubevirtCluster,
				File:   asset.File{Filename: "01_kubevirt-cluster.yaml"},
			},
			{
				Object: infraCredentialsSecret,
				File:   asset.File{Filename: "00_kubevirt-infra-credentials.yaml"},
			},
		},
		InfrastructureRefs: []*corev1.ObjectReference{infraRef},
	}, nil
}
