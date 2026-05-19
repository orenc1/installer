package kubevirt

import (
	"fmt"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/utils/ptr"
	clusterv1 "sigs.k8s.io/cluster-api/api/core/v1beta1"

	"github.com/openshift/installer/pkg/asset"
	"github.com/openshift/installer/pkg/asset/manifests/capiutils"
	"github.com/openshift/installer/pkg/types"
	kubevirttypes "github.com/openshift/installer/pkg/types/kubevirt"
)

// GenerateMachines generates CAPI Machine and KubevirtMachine manifests for
// the given role (master, bootstrap, worker).
func GenerateMachines(infraID string, ic *types.InstallConfig, pool *types.MachinePool, role string) ([]*asset.RuntimeFile, error) {
	mpool := pool.Platform.KubeVirt
	if mpool == nil {
		mpool = &kubevirttypes.MachinePool{}
	}

	platform := ic.Platform.KubeVirt
	storageClass := platform.StorageClass
	if mpool.StorageClass != "" {
		storageClass = mpool.StorageClass
	}

	total := int64(1)
	if role != "bootstrap" && pool.Replicas != nil {
		total = *pool.Replicas
	}

	result := make([]*asset.RuntimeFile, 0, total*2)
	for i := int64(0); i < total; i++ {
		var machineName string
		if role == "bootstrap" {
			machineName = capiutils.GenerateBoostrapMachineName(infraID)
		} else {
			machineName = fmt.Sprintf("%s-%s-%d", infraID, role, i)
		}

		machineSpec := machineSpec(mpool, platform, storageClass, infraID, machineName)

		machineLabels := map[string]interface{}{
			"cluster.x-k8s.io/cluster-name":    infraID,
			"topology.cluster.x-k8s.io/zone":   "default",
			"topology.cluster.x-k8s.io/region": "default",
		}
		capiLabels := map[string]string{
			"cluster.x-k8s.io/cluster-name": infraID,
		}
		if role == "master" {
			machineLabels["cluster.x-k8s.io/control-plane"] = ""
			capiLabels["cluster.x-k8s.io/control-plane"] = ""
		}

		kubevirtMachine := &unstructured.Unstructured{
			Object: map[string]interface{}{
				"apiVersion": "infrastructure.cluster.x-k8s.io/v1alpha1",
				"kind":       "KubevirtMachine",
				"metadata": map[string]interface{}{
					"name":      machineName,
					"namespace": capiutils.Namespace,
					"labels":    machineLabels,
				},
				"spec": machineSpec,
			},
		}

		machine := &clusterv1.Machine{
			ObjectMeta: metav1.ObjectMeta{
				Name:      machineName,
				Namespace: capiutils.Namespace,
				Labels:    capiLabels,
			},
			Spec: clusterv1.MachineSpec{
				ClusterName: infraID,
				Bootstrap: clusterv1.Bootstrap{
					DataSecretName: ptr.To(func() string {
						if role == "bootstrap" {
							return fmt.Sprintf("%s-bootstrap", infraID)
						}
						return fmt.Sprintf("%s-%s-%d", infraID, role, i)
					}()),
				},
				InfrastructureRef: corev1.ObjectReference{
					APIVersion: "infrastructure.cluster.x-k8s.io/v1alpha1",
					Kind:       "KubevirtMachine",
					Name:       machineName,
					Namespace:  capiutils.Namespace,
				},
			},
		}
		machine.SetGroupVersionKind(clusterv1.GroupVersion.WithKind("Machine"))

		result = append(result,
			&asset.RuntimeFile{
				Object: kubevirtMachine,
				File:   asset.File{Filename: fmt.Sprintf("10_inframachine_%s.yaml", machineName)},
			},
			&asset.RuntimeFile{
				Object: machine,
				File:   asset.File{Filename: fmt.Sprintf("10_machine_%s.yaml", machineName)},
			},
		)
	}

	return result, nil
}

func machineSpec(mpool *kubevirttypes.MachinePool, platform *kubevirttypes.Platform, storageClass, infraID, machineName string) map[string]interface{} {
	cpuCores := int64(mpool.NumCPUs)
	if cpuCores == 0 {
		cpuCores = 4
	}
	memoryMiB := int64(mpool.MemoryMiB)
	if memoryMiB == 0 {
		memoryMiB = 16384
	}
	rootVolGiB := int64(mpool.RootVolumeSizeGiB)
	if rootVolGiB == 0 {
		rootVolGiB = 120
	}

	interfaces := []map[string]interface{}{}
	networks := []map[string]interface{}{}

	if platform.NetworkMode == kubevirttypes.BridgeNetworkMode && platform.NetworkName != "" {
		interfaces = append(interfaces, map[string]interface{}{
			"name":   "host-net",
			"bridge": map[string]interface{}{},
		})
		networks = append(networks, map[string]interface{}{
			"name": "host-net",
			"multus": map[string]interface{}{
				"networkName": platform.NetworkName,
			},
		})
	} else {
		interfaces = append(interfaces, map[string]interface{}{
			"name":       "default",
			"masquerade": map[string]interface{}{},
		})
		networks = append(networks, map[string]interface{}{
			"name": "default",
			"pod":  map[string]interface{}{},
		})
	}

	spec := map[string]interface{}{
		"virtualMachineTemplate": map[string]interface{}{
			"metadata": map[string]interface{}{
				"namespace": platform.Namespace,
			},
			"spec": map[string]interface{}{
				"runStrategy": "Always",
				"template": map[string]interface{}{
					"spec": map[string]interface{}{
						"hostname": machineName,
						"domain": map[string]interface{}{
							"firmware": map[string]interface{}{
								"serial": machineName,
							},
							"cpu": map[string]interface{}{
								"cores": cpuCores,
							},
							"memory": map[string]interface{}{
								"guest": resource.NewQuantity(memoryMiB*1024*1024, resource.BinarySI).String(),
							},
							"devices": map[string]interface{}{
								"interfaces":            interfaces,
								"networkInterfaceMultiqueue": mpool.NetworkInterfaceMultiQueue,
								"disks": []map[string]interface{}{
									{
										"name": "rootdisk",
										"disk": map[string]interface{}{
											"bus": "virtio",
										},
									},
								},
							},
						},
						"networks": networks,
						"volumes": []map[string]interface{}{
							{
								"name": "rootdisk",
								"dataVolume": map[string]interface{}{
									"name": fmt.Sprintf("%s-rootdisk", machineName),
								},
							},
						},
					},
				},
				"dataVolumeTemplates": []map[string]interface{}{
					{
						"metadata": map[string]interface{}{
							"name": fmt.Sprintf("%s-rootdisk", machineName),
						},
						"spec": map[string]interface{}{
							"pvc": map[string]interface{}{
								"accessModes": []string{"ReadWriteOnce"},
								"resources": map[string]interface{}{
									"requests": map[string]interface{}{
										"storage": resource.NewQuantity(rootVolGiB*1024*1024*1024, resource.BinarySI).String(),
									},
								},
								"storageClassName": storageClass,
							},
							"source": map[string]interface{}{
								"pvc": map[string]interface{}{
									"namespace": platform.Namespace,
									"name":      fmt.Sprintf("%s-rhcos", infraID),
								},
							},
						},
					},
				},
			},
		},
	}

	return spec
}

