package kubevirt

import (
	"fmt"
	"os"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/openshift/installer/pkg/asset"
	kubevirttypes "github.com/openshift/installer/pkg/types/kubevirt"
)

const (
	ccmNamespace      = "openshift-cloud-controller-manager"
	ccmCredSecretName = "kubevirt-cloud-credentials"
)

// GenerateCCMManifests generates the manifests needed for the kubevirt
// cloud-controller-manager to operate in the tenant cluster. The CCM is
// deployed by the cluster-cloud-controller-manager-operator when the
// Infrastructure CR sets CloudControllerManagerState to External.
func GenerateCCMManifests(infraID string, platform *kubevirttypes.Platform) ([]*asset.File, error) {
	files := []*asset.File{}

	kubeconfigData, err := os.ReadFile(platform.InfraClusterKubeconfig)
	if err != nil {
		return nil, fmt.Errorf("failed to read infra cluster kubeconfig from %s: %w", platform.InfraClusterKubeconfig, err)
	}

	ccmCredentials := &corev1.Secret{
		TypeMeta: metav1.TypeMeta{
			APIVersion: "v1",
			Kind:       "Secret",
		},
		ObjectMeta: metav1.ObjectMeta{
			Name:      ccmCredSecretName,
			Namespace: ccmNamespace,
		},
		Type: corev1.SecretTypeOpaque,
		StringData: map[string]string{
			"kubeconfig": string(kubeconfigData),
		},
	}

	credData, err := marshalYAML(ccmCredentials)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal CCM credentials secret: %w", err)
	}
	files = append(files, &asset.File{
		Filename: "openshift/99_kubevirt-ccm-credentials.yaml",
		Data:     credData,
	})

	ccmConfig := &corev1.ConfigMap{
		TypeMeta: metav1.TypeMeta{
			APIVersion: "v1",
			Kind:       "ConfigMap",
		},
		ObjectMeta: metav1.ObjectMeta{
			Name:      "cloud-conf",
			Namespace: ccmNamespace,
		},
		Data: map[string]string{
			"cloud-config": fmt.Sprintf(`[Global]
namespace = %s
infraClusterKubeconfigSecretName = %s
[LoadBalancer]
creationPollInterval = 5
creationPollTimeout = 60
`, platform.Namespace, ccmCredSecretName),
		},
	}

	configData, err := marshalYAML(ccmConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal CCM config: %w", err)
	}
	files = append(files, &asset.File{
		Filename: "openshift/99_kubevirt-ccm-cloud-config.yaml",
		Data:     configData,
	})

	return files, nil
}
