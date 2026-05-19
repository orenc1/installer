# KubeVirt Platform Troubleshooting

## Common Issues

### VMs not starting

Check VirtualMachine status on the infra cluster:

```sh
oc --kubeconfig=/path/to/infra-kubeconfig -n <namespace> get vm
oc --kubeconfig=/path/to/infra-kubeconfig -n <namespace> get vmi
```

Common causes:
- Insufficient resources (CPU, memory, or storage) on the infra cluster
- Storage class not available or not able to provision PVCs
- RHCOS DataVolume import failed (check CDI pods)

### Bootstrap not completing

Check bootstrap VM logs:

```sh
oc --kubeconfig=/path/to/infra-kubeconfig -n <namespace> get vmi
oc --kubeconfig=/path/to/infra-kubeconfig -n <namespace> logs virt-launcher-<bootstrap-vm>
```

For Bridge mode, verify the VM got an IP on the bridge network:

```sh
oc --kubeconfig=/path/to/infra-kubeconfig -n <namespace> get vmi -o jsonpath='{.items[*].status.interfaces}'
```

### DNS resolution failures

In Bridge mode, ensure DNS records point to the VIP addresses:
- `api.<cluster>.<base-domain>` -> API VIP
- `*.apps.<cluster>.<base-domain>` -> Ingress VIP

In Pod mode, ensure DNS records point to the LoadBalancer service external IPs:

```sh
oc --kubeconfig=/path/to/infra-kubeconfig -n <namespace> get svc
```

### kubevirt-csi-driver not working

Check the CSI driver pods in the tenant cluster:

```sh
oc -n openshift-cluster-csi-drivers get pods
oc -n openshift-cluster-csi-drivers logs <csi-driver-pod>
```

Verify the infra credentials secret exists:

```sh
oc -n openshift-cluster-csi-drivers get secret kubevirt-csi-infra-credentials
```

### LoadBalancer services stuck in Pending

Check the cloud-controller-manager:

```sh
oc -n openshift-cloud-controller-manager get pods
oc -n openshift-cloud-controller-manager logs <ccm-pod>
```

Verify the infra cluster supports creating Services of the required type.

## Gathering Logs

Use the installer's gather command:

```sh
openshift-install gather bootstrap --dir=<installation-directory>
```

Or connect to VMs directly via the infra cluster:

```sh
oc --kubeconfig=/path/to/infra-kubeconfig -n <namespace> get vmi
virtctl -n <namespace> ssh core@<vm-name>
```
