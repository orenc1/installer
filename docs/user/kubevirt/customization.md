# KubeVirt Platform Customization

## Platform Configuration

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `infraClusterKubeconfig` | string | Yes | Path to the kubeconfig for the infra cluster |
| `namespace` | string | Yes | Namespace on infra cluster for tenant resources |
| `storageClass` | string | Yes | Storage class for VM disk PVCs |
| `networkMode` | string | No | `Bridge` (default) or `Pod` |
| `networkName` | string | Bridge mode | Multus NAD name (e.g., `default/br-ext`) |
| `apiVIPs` | []string | Bridge mode | VIP(s) for the API server |
| `ingressVIPs` | []string | Bridge mode | VIP(s) for ingress |
| `apiServiceType` | string | Pod mode | `LoadBalancer` or `NodePort` |
| `ingressServiceType` | string | Pod mode | `LoadBalancer` or `NodePort` |
| `infraStorageClassMapping` | map | No | Maps infra SC names to tenant SC names |
| `defaultMachinePlatform` | object | No | Default VM config for all pools |

## Machine Pool Configuration

| Field | Type | Default (Master) | Default (Worker) | Description |
|-------|------|------------------|------------------|-------------|
| `cpus` | int32 | 8 | 4 | Number of vCPUs |
| `memoryMiB` | int32 | 32768 | 16384 | Memory in MiB |
| `rootVolumeSizeGiB` | int32 | 120 | 120 | Root disk size in GiB |
| `storageClass` | string | (platform) | (platform) | Per-pool SC override |
| `networkInterfaceMultiQueue` | bool | false | false | Enable virtio multi-queue |

## Storage Class Mapping

The `infraStorageClassMapping` maps infra cluster storage class names to the names exposed in the tenant cluster by the kubevirt-csi-driver. For example:

```yaml
infraStorageClassMapping:
  ocs-storagecluster-ceph-rbd: kubevirt-csi-infra
  ocs-storagecluster-cephfs: kubevirt-csi-infra-fs
```

This creates StorageClasses in the tenant cluster (`kubevirt-csi-infra`, `kubevirt-csi-infra-fs`) that provision PVCs on the infra cluster using the corresponding infra StorageClasses.
