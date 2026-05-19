package clusterapi

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	igntypes "github.com/coreos/ignition/v2/config/v3_2/types"
	"github.com/sirupsen/logrus"
	"github.com/vincent-petithory/dataurl"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/util/wait"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/openshift/installer/pkg/asset/manifests/capiutils"
	"github.com/openshift/installer/pkg/asset/releaseimage"
	"github.com/openshift/installer/pkg/infrastructure/clusterapi"
	kubevirttypes "github.com/openshift/installer/pkg/types/kubevirt"
)

// Provider implements the KubeVirt CAPI infrastructure provider.
type Provider struct{}

var _ clusterapi.Provider = Provider{}
var _ clusterapi.PreProvider = Provider{}
var _ clusterapi.IgnitionProvider = Provider{}
var _ clusterapi.Timeouts = Provider{}

// Name returns the name of the KubeVirt provider.
func (Provider) Name() string {
	return kubevirttypes.Name
}

// PublicGatherEndpoint indicates how to reach the bootstrap node for log
// gathering. For KubeVirt in bridge mode the VMs are directly reachable via
// InternalIP; in pod mode we use the API load balancer.
func (Provider) PublicGatherEndpoint() clusterapi.GatherEndpoint {
	return clusterapi.InternalIP
}

// NetworkTimeout returns an extended timeout for KubeVirt network setup.
func (Provider) NetworkTimeout() time.Duration {
	return 20 * time.Minute
}

// ProvisionTimeout returns an extended timeout for KubeVirt machine provisioning
// since disk cloning on NFS/iSCSI storage can be slow.
func (Provider) ProvisionTimeout() time.Duration {
	return 60 * time.Minute
}

// PreProvision creates the RHCOS golden image DataVolume on the infra cluster.
// The CAPK controller will clone from this PVC when creating VM root disks.
func (Provider) PreProvision(ctx context.Context, in clusterapi.PreProvisionInput) error {
	platform := in.InstallConfig.Config.Platform.KubeVirt

	infraClient, err := infraClusterClient(platform.InfraClusterKubeconfig)
	if err != nil {
		return fmt.Errorf("failed to create infra cluster client: %w", err)
	}

	ns := platform.Namespace
	if err := ensureNamespace(ctx, infraClient, ns); err != nil {
		return fmt.Errorf("failed to ensure namespace %s: %w", ns, err)
	}

	rhcosURL := in.RhcosImage.ControlPlane
	if rhcosURL == "" {
		return fmt.Errorf("RHCOS image URL is empty for kubevirt platform")
	}

	dvName := fmt.Sprintf("%s-rhcos", in.InfraID)
	storageClass := platform.StorageClass
	logrus.Infof("Creating RHCOS golden image DataVolume %s/%s from %s", ns, dvName, rhcosURL)

	if err := createRHCOSDataVolume(ctx, infraClient, ns, dvName, storageClass, rhcosURL); err != nil {
		return fmt.Errorf("failed to create RHCOS DataVolume: %w", err)
	}

	logrus.Info("Waiting for RHCOS golden image to be ready...")
	if err := waitForDataVolumeReady(ctx, infraClient, ns, dvName); err != nil {
		return fmt.Errorf("RHCOS golden image provisioning failed: %w", err)
	}

	logrus.Info("RHCOS golden image is ready")
	return nil
}

// Ignition creates per-machine bootstrap data secrets with unique hostnames.
// KubeVirt VMs need unique hostnames but SELinux prevents reading the SMBIOS
// serial at runtime, so we bake each hostname into its own Ignition secret.
// It also injects node-image overlay services so the RHCOS base qcow2
// can pull and apply the full node image (providing kubelet, crio, etc.).
func (Provider) Ignition(ctx context.Context, in clusterapi.IgnitionInput) ([]*corev1.Secret, error) {
	infraID := in.InfraID
	ic := in.InstallConfig.Config
	masterReplicas := int64(3)
	if ic.ControlPlane != nil && ic.ControlPlane.Replicas != nil {
		masterReplicas = *ic.ControlPlane.Replicas
	}

	workerReplicas := int64(0)
	for _, pool := range ic.Compute {
		if pool.Replicas != nil {
			workerReplicas += *pool.Replicas
		}
	}

	releaseImg := os.Getenv("OPENSHIFT_INSTALL_RELEASE_IMAGE_OVERRIDE")
	if releaseImg == "" {
		var err error
		releaseImg, err = releaseimage.Default()
		if err != nil {
			return nil, fmt.Errorf("failed to determine release image: %w", err)
		}
	}

	bootstrapSecret := clusterapi.IgnitionSecret(in.BootstrapIgnData, infraID, "bootstrap")
	secrets := []*corev1.Secret{bootstrapSecret}

	for i := int64(0); i < masterReplicas; i++ {
		secret, err := ignitionSecretWithNodeImage(in.MasterIgnData, infraID, "master", i, releaseImg, ic.PullSecret)
		if err != nil {
			return nil, err
		}
		secrets = append(secrets, secret)
	}

	for i := int64(0); i < workerReplicas; i++ {
		secret, err := ignitionSecretWithNodeImage(in.WorkerIgnData, infraID, "worker", i, releaseImg, ic.PullSecret)
		if err != nil {
			return nil, err
		}
		secrets = append(secrets, secret)
	}

	return secrets, nil
}

func ignitionSecretWithNodeImage(ignData []byte, infraID, role string, index int64, releaseImage, pullSecret string) (*corev1.Secret, error) {
	machineName := fmt.Sprintf("%s-%s-%d", infraID, role, index)

	ign := &igntypes.Config{}
	if err := json.Unmarshal(ignData, ign); err != nil {
		return nil, fmt.Errorf("failed to unmarshal %s-%d ignition: %w", role, index, err)
	}

	// Hostname
	ign.Storage.Files = append(ign.Storage.Files, igntypes.File{
		Node: igntypes.Node{
			Path:      "/etc/hostname",
			Overwrite: ptr.To(true),
		},
		FileEmbedded1: igntypes.FileEmbedded1{
			Mode: ptr.To(0644),
			Contents: igntypes.Resource{
				Source: ptr.To(dataurl.EncodeBytes([]byte(machineName))),
			},
		},
	})

	// resolv.conf symlink - needed so DNS works before node-image-overlay
	// provides the full /etc content. NetworkManager writes its generated
	// resolv.conf to /run/NetworkManager/resolv.conf.
	ign.Storage.Links = append(ign.Storage.Links, igntypes.Link{
		Node: igntypes.Node{
			Path:      "/etc/resolv.conf",
			Overwrite: ptr.To(true),
		},
		LinkEmbedded1: igntypes.LinkEmbedded1{
			Target: "/run/NetworkManager/resolv.conf",
		},
	})

	// Pull secret for node-image-pull to authenticate to the registry
	ign.Storage.Files = append(ign.Storage.Files, igntypes.File{
		Node: igntypes.Node{
			Path:      "/root/.docker/config.json",
			Overwrite: ptr.To(true),
		},
		FileEmbedded1: igntypes.FileEmbedded1{
			Mode: ptr.To(0600),
			Contents: igntypes.Resource{
				Source: ptr.To(dataurl.EncodeBytes([]byte(pullSecret))),
			},
		},
	})

	// release-image.sh - provides image_for() to locate images in the release payload
	releaseImageScript := fmt.Sprintf(`#!/usr/bin/env bash
if ! RELEASE_IMAGE_DIGEST=$( podman inspect %s  --format json | jq -r '.[].Digest as $digest | .[].RepoDigests[] | select(contains($digest))' ) || [[ -z "${RELEASE_IMAGE_DIGEST}" ]]; then
	echo "Warning: Could not resolve release image to pull by digest" 2>&1
	RELEASE_IMAGE_DIGEST="%s"
fi

image_for() {
    podman run --quiet --rm --net=none "${RELEASE_IMAGE_DIGEST}" image "${1}"
}
`, releaseImage, releaseImage)

	ign.Storage.Files = append(ign.Storage.Files, igntypes.File{
		Node: igntypes.Node{
			Path:      "/usr/local/bin/release-image.sh",
			Overwrite: ptr.To(true),
		},
		FileEmbedded1: igntypes.FileEmbedded1{
			Mode: ptr.To(0755),
			Contents: igntypes.Resource{
				Source: ptr.To(dataurl.EncodeBytes([]byte(releaseImageScript))),
			},
		},
	})

	// node-image-pull.sh - pulls the full RHCOS node image from the release payload
	nodeImagePullScript := `#!/bin/bash
set -euo pipefail

# If the checkout already exists (e.g. after a reboot), skip pulling
if [ -d /ostree/repo/tmp/node-image/usr/bin ] || [ -d /var/ostreecontainer/checkout/usr/bin ]; then
    echo "Node image already checked out, skipping pull"
    exit 0
fi

. /usr/local/bin/release-image.sh

coreos_img=rhel-coreos
until COREOS_IMAGE=$(image_for ${coreos_img}); do
    echo 'Failed to query release image; retrying...'
    sleep 10
done

booted_version=$(rpm-ostree status --json | jq -r .deployments[0].version)
echo "Currently on CoreOS version $booted_version"
echo "Target node image is $COREOS_IMAGE"

ostree_repo=/ostree/repo
ostree_checkout="${ostree_repo}/tmp/node-image"
hardlink='-H'
if test -f /run/ostree-live; then
    ostree_repo=/var/ostreecontainer/repo
    ostree_checkout=/var/ostreecontainer/checkout
    mkdir -p "${ostree_repo}"
    echo "In live environment; creating temporary repo to pull node image"
    ostree init --mode=bare --repo="${ostree_repo}"
    if [ -d /ostree/repo/refs/heads/ostree/container ]; then
        echo "Importing base content from system repo for deduplication"
        ostree pull-local --repo="${ostree_repo}" /ostree/repo
        df -h "${ostree_repo}"
    fi
    hardlink=''
else
    echo "Not in live environment"
    mount -o rw,remount /sysroot
fi

echo "Pulling ${COREOS_IMAGE}"
while ! ostree container image pull --authfile "/root/.docker/config.json" \
  "${ostree_repo}" ostree-unverified-image:docker://"${COREOS_IMAGE}"; do
    echo 'Failed to fetch node image; retrying...'
    sleep 10
done
df -h "${ostree_repo}"

ref=$(ostree refs --repo "${ostree_repo}" | grep ^ostree/container/image/docker)
if [ $(echo "$ref" | wc -l) != 1 ]; then
    echo "Expected single docker ref, found:"
    echo "$ref"
    exit 1
fi
ostree refs --repo "${ostree_repo}" "$ref" --create coreos/node-image 2>/dev/null || true

if test -f /run/ostree-live; then
    mount -o bind,ro /etc /ostree/deploy/*/deploy/*/etc
fi

etc_keep=$(ostree admin config-diff | cut -f5 -d' ' | sed -e 's,^,/usr/etc/,')

echo "Checking out node image content"
ostree checkout --repo "${ostree_repo}" ${hardlink} coreos/node-image "${ostree_checkout}" --skip-list=<(cat <<< "$etc_keep")

if grep -q coreos.liveiso= /proc/cmdline; then
    df -h "${ostree_repo}"
    echo "Deleting temporary repo"
    rm -rf "${ostree_repo}"
    df -h "${ostree_checkout}"
fi
`

	ign.Storage.Files = append(ign.Storage.Files, igntypes.File{
		Node: igntypes.Node{
			Path:      "/usr/local/bin/node-image-pull.sh",
			Overwrite: ptr.To(true),
		},
		FileEmbedded1: igntypes.FileEmbedded1{
			Mode: ptr.To(0755),
			Contents: igntypes.Resource{
				Source: ptr.To(dataurl.EncodeBytes([]byte(nodeImagePullScript))),
			},
		},
	})

	// node-image-overlay.sh - mounts the pulled node image over /usr
	nodeImageOverlayScript := `#!/bin/bash
set -euo pipefail

ostree_checkout=/ostree/repo/tmp/node-image
if [ ! -d "${ostree_checkout}" ]; then
    ostree_checkout=/var/ostreecontainer/checkout
fi

# Temporarily set SELinux permissive during overlay to handle
# unlabeled_t files in the ostree checkout
setenforce 0 2>/dev/null || true

echo "Overlaying node image content"
mount -o bind,ro "/usr/lib/modules" "${ostree_checkout}/usr/lib/modules"
mount -o rbind,ro "${ostree_checkout}/usr" /usr

# Selectively sync configs from the overlay. Full rsync of /usr/etc/
# overwrites MCS-provided SSH/PAM configs and breaks login on masters.
for dir in systemd crio containers sysctl.d kubernetes pki tmpfiles.d openvswitch; do
    if [ -d "${ostree_checkout}/usr/etc/${dir}" ]; then
        rsync -a "${ostree_checkout}/usr/etc/${dir}/" "/etc/${dir}/"
    fi
done

echo "Fixing SELinux labels for rsynced directories"
restorecon -R /etc/openvswitch /etc/systemd /etc/crio /etc/containers 2>/dev/null || true
mkdir -p /var/lib/openvswitch /var/log/openvswitch /run/openvswitch
restorecon -R /var/lib/openvswitch /var/log/openvswitch 2>/dev/null || true

echo "Reloading SELinux policy from overlay"
semodule -R 2>/dev/null || true

# Restore SELinux enforcement now that policy is loaded
setenforce 1 2>/dev/null || true

echo "Reloading systemd to pick up new unit files"
systemctl daemon-reload

# Apply sysctl settings
sysctl --system 2>/dev/null || true

systemctl --no-block try-restart sshd.service
`

	ign.Storage.Files = append(ign.Storage.Files, igntypes.File{
		Node: igntypes.Node{
			Path:      "/usr/local/bin/node-image-overlay.sh",
			Overwrite: ptr.To(true),
		},
		FileEmbedded1: igntypes.FileEmbedded1{
			Mode: ptr.To(0755),
			Contents: igntypes.Resource{
				Source: ptr.To(dataurl.EncodeBytes([]byte(nodeImageOverlayScript))),
			},
		},
	})

	// kubevirt-configure-ovs.sh - starts OVS, sets system-id,
	// creates br-ex and migrates the primary NIC to it for OVN-K.
	configureOVSScript := `#!/bin/bash
set -euo pipefail

# Detect primary NIC (first interface with a default route)
NIC=$(ip -4 route show default | awk '{print $5; exit}')
if [ -z "$NIC" ]; then
    NIC=$(ip -6 route show default | awk '{print $5; exit}')
fi
if [ -z "$NIC" ]; then
    echo "ERROR: Could not detect primary NIC"
    exit 1
fi

# Create required directories and fix SELinux labels
mkdir -p /etc/openvswitch /var/lib/openvswitch /var/log/openvswitch /run/openvswitch
restorecon -R /etc/openvswitch /var/lib/openvswitch /var/log/openvswitch 2>/dev/null || true
rm -f /etc/openvswitch/.conf.db.~lock~
if [ ! -f /etc/openvswitch/default.conf ]; then
    echo 'OVS_USER_ID="root:root"' > /etc/openvswitch/default.conf
fi

# Temporarily relax SELinux to avoid unlabeled_t issues on overlay
# (ostree checkout may have lost xattr labels in some conditions)
selinux_was_enforcing=0
if [ "$(getenforce)" = "Enforcing" ]; then
    selinux_was_enforcing=1
    setenforce 0
fi

# Wait for OVS via systemd (the drop-in ensures it starts after overlay)
if ! systemctl is-active --quiet openvswitch.service; then
    systemctl reset-failed ovsdb-server.service ovs-vswitchd.service openvswitch.service 2>/dev/null || true
    systemctl start openvswitch.service || {
        sleep 5
        systemctl reset-failed ovsdb-server.service ovs-vswitchd.service openvswitch.service 2>/dev/null || true
        systemctl start openvswitch.service
    }
fi
sleep 2

# Set system-id from machine-id
SYSTEM_ID=$(cat /etc/machine-id)
ovs-vsctl set Open_vSwitch . external_ids:system-id="$SYSTEM_ID"

# Create br-ex bridge with bridge-uplink external-id (required by OVN-K's GetNicName)
MAC=$(ip link show "$NIC" | awk '/link\/ether/ {print $2}')
ovs-vsctl --may-exist add-br br-ex -- \
    set bridge br-ex fail_mode=standalone protocols=OpenFlow13,OpenFlow15 -- \
    set bridge br-ex other-config:hwaddr="$MAC" -- \
    br-set-external-id br-ex bridge-id br-ex -- \
    br-set-external-id br-ex bridge-uplink "$NIC"

# Add the NIC to br-ex
ovs-vsctl --may-exist add-port br-ex "$NIC" -- \
    set port "$NIC" other-config:transient=true

# Migrate IP from NIC to br-ex
IP=$(ip -4 addr show "$NIC" | awk '/inet / {print $2}')
GW=$(ip -4 route show default | awk '{print $3; exit}')

if [ -n "$IP" ]; then
    ip addr flush dev "$NIC"
    ip addr add "$IP" dev br-ex
fi
ip link set br-ex up

if [ -n "$GW" ]; then
    ip route replace default via "$GW" dev br-ex
fi

echo "OVS configured: NIC=$NIC IP=$IP MAC=$MAC on br-ex"

# Restore SELinux enforcement
if [ "$selinux_was_enforcing" = "1" ]; then
    setenforce 1
fi
`

	ign.Storage.Files = append(ign.Storage.Files, igntypes.File{
		Node: igntypes.Node{
			Path:      "/usr/local/bin/kubevirt-configure-ovs.sh",
			Overwrite: ptr.To(true),
		},
		FileEmbedded1: igntypes.FileEmbedded1{
			Mode: ptr.To(0755),
			Contents: igntypes.Resource{
				Source: ptr.To(dataurl.EncodeBytes([]byte(configureOVSScript))),
			},
		},
	})

	// Kubelet-required sysctl settings
	kubeletSysctl := `vm.overcommit_memory=1
kernel.panic=10
kernel.panic_on_oops=1
`
	ign.Storage.Files = append(ign.Storage.Files, igntypes.File{
		Node: igntypes.Node{
			Path:      "/etc/sysctl.d/90-kubelet.conf",
			Overwrite: ptr.To(true),
		},
		FileEmbedded1: igntypes.FileEmbedded1{
			Mode: ptr.To(0644),
			Contents: igntypes.Resource{
				Source: ptr.To(dataurl.EncodeBytes([]byte(kubeletSysctl))),
			},
		},
	})

	// Systemd generator that sets default.target to node-image-overlay.target
	// when the base image doesn't have openshift-clients (i.e., needs the overlay)
	nodeImageGenerator := `#!/bin/bash
set -euo pipefail

UNIT_DIR="${1:-/tmp}"

if ! rpm -q openshift-clients &>/dev/null; then
    ln -sf "/etc/systemd/system/node-image-overlay.target" \
        "${UNIT_DIR}/default.target"
fi
`

	ign.Storage.Files = append(ign.Storage.Files, igntypes.File{
		Node: igntypes.Node{
			Path:      "/etc/systemd/system-generators/node-image-overlay-generator",
			Overwrite: ptr.To(true),
		},
		FileEmbedded1: igntypes.FileEmbedded1{
			Mode: ptr.To(0755),
			Contents: igntypes.Resource{
				Source: ptr.To(dataurl.EncodeBytes([]byte(nodeImageGenerator))),
			},
		},
	})

	// Systemd units for node-image overlay
	ign.Systemd.Units = append(ign.Systemd.Units,
		igntypes.Unit{
			Name: "node-image-pull.service",
			Contents: ptr.To(`[Unit]
Description=Node Image Pull
Wants=var-ostreecontainer.mount
Requires=network.target NetworkManager.service
After=network.target var-ostreecontainer.mount

[Service]
Type=oneshot
ExecStartPre=chcon --reference=/usr/bin/ostree /usr/local/bin/node-image-pull.sh
ExecStart=/usr/local/bin/node-image-pull.sh
MountFlags=slave
RemainAfterExit=yes
`),
		},
		igntypes.Unit{
			Name: "node-image-overlay.service",
			Contents: ptr.To(`[Unit]
Description=Node Image Overlay
Requires=node-image-pull.service
After=node-image-pull.service

[Service]
Type=oneshot
ExecStart=/usr/local/bin/node-image-overlay.sh
RemainAfterExit=yes
`),
		},
		igntypes.Unit{
			Name: "node-image-overlay.target",
			Contents: ptr.To(`[Unit]
Description=Node Image Overlay Target
Requires=basic.target
Requires=sshd.service getty.target systemd-user-sessions.service
Requires=node-image-overlay.service
Requires=node-image-finish.service
`),
		},
		igntypes.Unit{
			Name: "node-image-finish.service",
			Contents: ptr.To(`[Unit]
Description=Node Image Finish
Requires=node-image-overlay.service
After=node-image-overlay.service

[Service]
Type=oneshot
ExecStart=/usr/bin/echo "Node image overlay complete; switching back to multi-user.target"
ExecStart=/usr/bin/systemctl --no-block isolate multi-user.target
ExecStartPost=/usr/bin/touch /var/run/NetworkManager/resolv.conf
KillMode=none
`),
		},
		// Drop-ins for OVS services to wait for the node-image overlay
		// which provides OVS binaries in /usr
		igntypes.Unit{
			Name: "ovsdb-server.service",
			Dropins: []igntypes.Dropin{
				{
					Name: "10-wait-for-overlay.conf",
					Contents: ptr.To(`[Unit]
After=node-image-overlay.service
Requires=node-image-overlay.service
`),
				},
			},
		},
		igntypes.Unit{
			Name: "ovs-vswitchd.service",
			Dropins: []igntypes.Dropin{
				{
					Name: "10-wait-for-overlay.conf",
					Contents: ptr.To(`[Unit]
After=node-image-overlay.service
Requires=node-image-overlay.service
`),
				},
			},
		},
		igntypes.Unit{
			Name: "ovs-configuration.service",
			Dropins: []igntypes.Dropin{
				{
					Name: "10-wait-for-overlay.conf",
					Contents: ptr.To(`[Unit]
After=node-image-overlay.service kubevirt-configure-ovs.service
Requires=node-image-overlay.service
`),
				},
			},
		},
		// Configure OVS for OVN-K: start openvswitch, set system-id,
		// create br-ex, migrate primary NIC to br-ex.
		igntypes.Unit{
			Name:    "kubevirt-configure-ovs.service",
			Enabled: ptr.To(true),
			Contents: ptr.To(`[Unit]
Description=Configure OVS for OVN-Kubernetes on KubeVirt
After=node-image-overlay.service NetworkManager-wait-online.service openvswitch.service
Requires=node-image-overlay.service
Wants=openvswitch.service NetworkManager-wait-online.service
StartLimitIntervalSec=120
StartLimitBurst=5

[Service]
Type=oneshot
ExecStart=/usr/local/bin/kubevirt-configure-ovs.sh
RemainAfterExit=yes
Restart=on-failure
RestartSec=10

[Install]
WantedBy=multi-user.target
`),
		},
		// Trigger on-prem-resolv-prepender on every boot so kubelet
		// passes its ExecCondition check for the done marker file.
		igntypes.Unit{
			Name:    "kubevirt-trigger-resolv-prepender.service",
			Enabled: ptr.To(true),
			Contents: ptr.To(`[Unit]
Description=Trigger resolv-prepender path unit for KubeVirt
After=NetworkManager.service kubevirt-configure-ovs.service
Wants=NetworkManager.service

[Service]
Type=oneshot
ExecStart=/usr/bin/touch /var/run/NetworkManager/resolv.conf
RemainAfterExit=yes

[Install]
WantedBy=multi-user.target
`),
		},
	)

	data, err := json.Marshal(ign)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal %s-%d ignition: %w", role, index, err)
	}

	secret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{
			Name:      machineName,
			Namespace: capiutils.Namespace,
			Labels: map[string]string{
				"cluster.x-k8s.io/cluster-name": infraID,
			},
		},
		Data: map[string][]byte{
			"format": []byte("ignition"),
			"value":  data,
		},
	}
	secret.SetGroupVersionKind(corev1.SchemeGroupVersion.WithKind("Secret"))
	return secret, nil
}

func infraClusterClient(kubeconfigPath string) (client.Client, error) {
	kubeconfigData, err := os.ReadFile(kubeconfigPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read kubeconfig %s: %w", kubeconfigPath, err)
	}

	restConfig, err := clientcmd.RESTConfigFromKubeConfig(kubeconfigData)
	if err != nil {
		return nil, fmt.Errorf("failed to build REST config: %w", err)
	}

	cl, err := client.New(restConfig, client.Options{})
	if err != nil {
		return nil, fmt.Errorf("failed to create client: %w", err)
	}

	return cl, nil
}

func ensureNamespace(ctx context.Context, cl client.Client, name string) error {
	ns := &corev1.Namespace{
		ObjectMeta: metav1.ObjectMeta{Name: name},
	}
	if err := cl.Create(ctx, ns); err != nil {
		if errors.IsAlreadyExists(err) {
			return nil
		}
		return err
	}
	return nil
}

func createRHCOSDataVolume(ctx context.Context, cl client.Client, namespace, name, storageClass, imageURL string) error {
	dv := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "cdi.kubevirt.io/v1beta1",
			"kind":       "DataVolume",
			"metadata": map[string]interface{}{
				"name":      name,
				"namespace": namespace,
			},
			"spec": map[string]interface{}{
				"source": map[string]interface{}{
					"http": map[string]interface{}{
						"url": imageURL,
					},
				},
				"pvc": map[string]interface{}{
					"accessModes": []interface{}{"ReadWriteOnce"},
					"resources": map[string]interface{}{
						"requests": map[string]interface{}{
							"storage": resource.NewQuantity(30*1024*1024*1024, resource.BinarySI).String(),
						},
					},
					"storageClassName": storageClass,
				},
			},
		},
	}
	dv.SetGroupVersionKind(schema.GroupVersionKind{
		Group:   "cdi.kubevirt.io",
		Version: "v1beta1",
		Kind:    "DataVolume",
	})

	existing := &unstructured.Unstructured{}
	existing.SetGroupVersionKind(schema.GroupVersionKind{
		Group:   "cdi.kubevirt.io",
		Version: "v1beta1",
		Kind:    "DataVolume",
	})
	err := cl.Get(ctx, client.ObjectKey{Namespace: namespace, Name: name}, existing)
	if err == nil {
		logrus.Infof("RHCOS DataVolume %s/%s already exists, reusing", namespace, name)
		return nil
	}
	if !errors.IsNotFound(err) {
		return fmt.Errorf("failed to check for existing DataVolume: %w", err)
	}

	return cl.Create(ctx, dv)
}

func waitForDataVolumeReady(ctx context.Context, cl client.Client, namespace, name string) error {
	dvGVK := schema.GroupVersionKind{
		Group:   "cdi.kubevirt.io",
		Version: "v1beta1",
		Kind:    "DataVolume",
	}

	return wait.PollUntilContextTimeout(ctx, 15*time.Second, 30*time.Minute, true, func(ctx context.Context) (bool, error) {
		dv := &unstructured.Unstructured{}
		dv.SetGroupVersionKind(dvGVK)
		if err := cl.Get(ctx, client.ObjectKey{Namespace: namespace, Name: name}, dv); err != nil {
			return false, fmt.Errorf("failed to get DataVolume: %w", err)
		}

		phase, found, _ := unstructured.NestedString(dv.Object, "status", "phase")
		if !found {
			logrus.Debug("DataVolume has no status phase yet")
			return false, nil
		}

		progress, _, _ := unstructured.NestedString(dv.Object, "status", "progress")
		logrus.Debugf("RHCOS DataVolume phase=%s progress=%s", phase, progress)

		switch phase {
		case "Succeeded":
			return true, nil
		case "Failed":
			return false, fmt.Errorf("DataVolume import failed")
		default:
			return false, nil
		}
	})
}
