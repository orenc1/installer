# KubeVirt Platform (OpenShift on OpenShift Virtualization)

This platform enables deploying a full OpenShift cluster (control plane + workers) as KubeVirt virtual machines running on an existing OpenShift cluster with OpenShift Virtualization (CNV) installed. This is sometimes called "nested OCP" or "OpenShift-on-OpenShift Virtualization."

Unlike HyperShift/Hosted Control Planes, this creates a standard self-hosted OCP cluster with full master and worker nodes running as VMs.

## Prerequisites

- An existing OpenShift cluster ("infra cluster") with:
  - OpenShift Virtualization (CNV) operator installed and running
  - Sufficient compute, memory, and storage resources for the tenant VMs
  - A storage class for VM disk PVCs (e.g., ODF/OCS)
  - CDI (Containerized Data Importer) installed (usually installed with CNV)
- For Bridge networking mode (recommended):
  - Multus CNI configured with a bridge `NetworkAttachmentDefinition` connected to the external/host network
  - Available IP addresses on the bridge network for VIPs and node IPs
- For Pod networking mode:
  - Load balancer support on the infra cluster (e.g., MetalLB, cloud LB)
- A kubeconfig file with cluster-admin access to the infra cluster
- DNS configured to resolve `api.<cluster>.<base-domain>` and `*.apps.<cluster>.<base-domain>`

## Quick Start

1. Download the `openshift-install` binary.

2. Create an `install-config.yaml`:

```yaml
apiVersion: v1
metadata:
  name: my-kubevirt-cluster
baseDomain: example.com
controlPlane:
  name: master
  replicas: 3
  platform:
    kubevirt:
      cpus: 8
      memoryMiB: 32768
      rootVolumeSizeGiB: 120
compute:
  - name: worker
    replicas: 3
    platform:
      kubevirt:
        cpus: 4
        memoryMiB: 16384
        rootVolumeSizeGiB: 120
platform:
  kubevirt:
    infraClusterKubeconfig: /path/to/infra-kubeconfig
    namespace: my-tenant-cluster
    storageClass: ocs-storagecluster-ceph-rbd
    networkMode: Bridge
    networkName: default/br-ext
    apiVIPs:
      - 192.168.1.100
    ingressVIPs:
      - 192.168.1.101
    infraStorageClassMapping:
      ocs-storagecluster-ceph-rbd: kubevirt-csi-infra
pullSecret: '<your-pull-secret>'
sshKey: 'ssh-rsa ...'
```

3. Create the cluster:

```sh
openshift-install create cluster --dir=<installation-directory>
```

4. Destroy the cluster:

```sh
openshift-install destroy cluster --dir=<installation-directory>
```

## Networking Modes

### Bridge Mode (Recommended)

VMs are connected to a Multus bridge network, making them directly accessible from the physical/host network. This provides the best performance and simplest networking model.

Requirements:
- A `NetworkAttachmentDefinition` on the infra cluster
- `apiVIPs` and `ingressVIPs` on the bridge network
- DNS pointing to the VIPs

### Pod Mode

VMs use the infra cluster's pod network with masquerade. The API and ingress endpoints are exposed via Kubernetes Services on the infra cluster.

Requirements:
- Load balancer support on the infra cluster
- DNS pointing to the load balancer IPs

## Integrated Components

The installer automatically sets up:

- **kubevirt-csi-driver**: Provides persistent storage to workloads in the tenant cluster, backed by the infra cluster's storage
- **cloud-provider-kubevirt**: Enables LoadBalancer-type Services in the tenant cluster by mirroring them on the infra cluster
- **Cluster API Provider KubeVirt (CAPK)**: Manages the VM lifecycle for machine scaling and updates
