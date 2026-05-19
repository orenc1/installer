# KubeVirt Platform Development Guide

## Architecture

The KubeVirt platform deploys OCP as VMs on an existing OpenShift cluster with OpenShift Virtualization. The installer uses Cluster API Provider KubeVirt (CAPK) to manage the VM lifecycle.

### Key Components

- **Platform types**: `pkg/types/kubevirt/` - Platform, MachinePool, Metadata structs
- **Install config survey**: `pkg/asset/installconfig/kubevirt/` - Interactive prompts
- **CAPI machines**: `pkg/asset/machines/kubevirt/` - KubevirtMachine generation
- **Manifests**: `pkg/asset/manifests/kubevirt/` - KubevirtCluster, CSI, CCM configs
- **Infrastructure provider**: `pkg/infrastructure/kubevirt/clusterapi/` - CAPI provider hooks
- **Destroy**: `pkg/destroy/kubevirt/` - Cluster teardown
- **CAPK binary**: `cluster-api/providers/kubevirt/` - Build stub for the CAPK controller

### How It Works

1. User provides install-config with kubevirt platform and infra cluster kubeconfig
2. Installer generates CAPK manifests (KubevirtCluster, KubevirtMachine)
3. Local CAPI control plane runs CAPK controller
4. CAPK creates VMs on the infra cluster in the specified namespace
5. VMs boot with RHCOS and ignition configs
6. Bootstrap forms the cluster, then is torn down
7. kubevirt-csi-driver and cloud-provider-kubevirt are deployed in the tenant cluster

### Networking

Two modes:
- **Bridge**: VMs on Multus bridge network with VIPs (like baremetal)
- **Pod**: VMs on pod network with Services for API/Ingress exposure

### Adding Dependencies

CAPK is vendored under `cluster-api/providers/kubevirt/`. To update:

1. Update `go.mod` in `cluster-api/providers/kubevirt/`
2. Run `go mod tidy && go mod vendor` in that directory
3. Regenerate infrastructure components YAML in `data/data/cluster-api/`
4. Update the root `go.mod` if any shared types changed
