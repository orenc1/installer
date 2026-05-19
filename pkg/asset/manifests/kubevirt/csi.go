package kubevirt

import (
	"fmt"
	"os"

	corev1 "k8s.io/api/core/v1"
	storagev1 "k8s.io/api/storage/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"

	"github.com/openshift/installer/pkg/asset"
	kubevirttypes "github.com/openshift/installer/pkg/types/kubevirt"
)

const (
	csiDriverName       = "csi.kubevirt.io"
	csiNamespace        = "openshift-cluster-csi-drivers"
	csiCredSecretName   = "kubevirt-csi-infra-credentials"
)

// GenerateCSIManifests generates the manifests needed for the kubevirt-csi-driver
// to operate in the tenant cluster. This includes the infra credentials secret
// and StorageClass(es) mapping to the infra cluster.
func GenerateCSIManifests(infraID string, platform *kubevirttypes.Platform) ([]*asset.File, error) {
	files := []*asset.File{}

	kubeconfigData, err := os.ReadFile(platform.InfraClusterKubeconfig)
	if err != nil {
		return nil, fmt.Errorf("failed to read infra cluster kubeconfig from %s: %w", platform.InfraClusterKubeconfig, err)
	}

	infraCredentials := &corev1.Secret{
		TypeMeta: metav1.TypeMeta{
			APIVersion: "v1",
			Kind:       "Secret",
		},
		ObjectMeta: metav1.ObjectMeta{
			Name:      csiCredSecretName,
			Namespace: csiNamespace,
		},
		Type: corev1.SecretTypeOpaque,
		StringData: map[string]string{
			"infraClusterNamespace":  platform.Namespace,
			"infraClusterKubeconfig": string(kubeconfigData),
		},
	}

	data, err := marshalYAML(infraCredentials)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal CSI credentials secret: %w", err)
	}
	files = append(files, &asset.File{
		Filename: "openshift/99_kubevirt-csi-infra-credentials.yaml",
		Data:     data,
	})

	for infraSC, tenantSCName := range platform.InfraStorageClassMapping {
		sc := &storagev1.StorageClass{
			TypeMeta: metav1.TypeMeta{
				APIVersion: "storage.k8s.io/v1",
				Kind:       "StorageClass",
			},
			ObjectMeta: metav1.ObjectMeta{
				Name: tenantSCName,
			},
			Provisioner: csiDriverName,
			Parameters: map[string]string{
				"infraStorageClassName": infraSC,
				"bus":                   "scsi",
			},
			ReclaimPolicy:     ptr.To(corev1.PersistentVolumeReclaimDelete),
			AllowVolumeExpansion: ptr.To(true),
		}

		scData, err := marshalYAML(sc)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal StorageClass %s: %w", tenantSCName, err)
		}
		files = append(files, &asset.File{
			Filename: fmt.Sprintf("openshift/99_kubevirt-csi-storageclass-%s.yaml", tenantSCName),
			Data:     scData,
		})
	}

	return files, nil
}
