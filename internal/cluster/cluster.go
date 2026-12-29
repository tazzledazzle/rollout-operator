// Package cluster builds clients for target clusters.
package cluster

import (
	"context"
	"fmt"
	"time"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/client-go/tools/clientcmd"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// Provider returns a client for the cluster described by a kubeconfig Secret.
type Provider interface {
	For(ctx context.Context, namespace, secret string) (client.Client, error)
}

// SecretProvider reads kubeconfigs from Secrets. Reader should be uncached, so
// the operator needs only "get" on Secrets and does not hold them all in memory.
type SecretProvider struct{ Reader client.Reader }

// For implements Provider.
func (p SecretProvider) For(ctx context.Context, namespace, name string) (client.Client, error) {
	var s corev1.Secret
	if err := p.Reader.Get(ctx, client.ObjectKey{Namespace: namespace, Name: name}, &s); err != nil {
		return nil, err
	}
	cfg, err := clientcmd.RESTConfigFromKubeConfig(s.Data["kubeconfig"])
	if err != nil {
		return nil, fmt.Errorf("secret %s: %w", name, err)
	}
	// A kubeconfig plugin would run a command inside the operator pod.
	if cfg.ExecProvider != nil || cfg.AuthProvider != nil {
		return nil, fmt.Errorf("secret %s: exec and auth-provider credentials are not allowed", name)
	}
	cfg.Timeout = 10 * time.Second // one unreachable cluster must not stall the worker
	return client.New(cfg, client.Options{})
}
