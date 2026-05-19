package kubevirt

import (
	"context"
	"fmt"
	"time"

	"github.com/sirupsen/logrus"
	"k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"

	"github.com/openshift/installer/pkg/destroy/providers"
	installertypes "github.com/openshift/installer/pkg/types"
)

type clusterUninstaller struct {
	infraID   string
	namespace string
	client    kubernetes.Interface
	logger    logrus.FieldLogger
}

// New returns a KubeVirt destroyer from ClusterMetadata.
func New(logger logrus.FieldLogger, metadata *installertypes.ClusterMetadata) (providers.Destroyer, error) {
	kubevirtMeta := metadata.ClusterPlatformMetadata.KubeVirt
	if kubevirtMeta == nil {
		return nil, fmt.Errorf("kubevirt metadata is nil")
	}

	restConfig, err := clientcmd.BuildConfigFromFlags("", kubevirtMeta.InfraClusterKubeconfig)
	if err != nil {
		return nil, fmt.Errorf("failed to build rest config from infra kubeconfig: %w", err)
	}

	client, err := kubernetes.NewForConfig(restConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create kubernetes client: %w", err)
	}

	return &clusterUninstaller{
		infraID:   metadata.InfraID,
		namespace: kubevirtMeta.Namespace,
		client:    client,
		logger:    logger,
	}, nil
}

// Run destroys all KubeVirt resources in the tenant namespace on the infra cluster.
func (u *clusterUninstaller) Run() (*installertypes.ClusterQuota, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()

	u.logger.Infof("Destroying KubeVirt resources in namespace %s on infra cluster", u.namespace)

	err := u.client.CoreV1().Namespaces().Delete(ctx, u.namespace, metav1.DeleteOptions{})
	if err != nil && !errors.IsNotFound(err) {
		return nil, fmt.Errorf("failed to delete namespace %s: %w", u.namespace, err)
	}

	if err == nil {
		u.logger.Infof("Namespace %s deletion initiated", u.namespace)
	}

	return nil, nil
}
