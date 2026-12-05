package installer

import (
	"errors"

	"helm.sh/helm/v3/pkg/cli"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

// errNoKubeContext is returned when an install has no kube context to target.
// There is no fallback to the kubeconfig's current-context: that context is
// whatever cluster was created or switched to last, not the one being installed.
var errNoKubeContext = errors.New("no kube context set for the target cluster")

// restConfig returns the client config for the cluster behind kubeContext.
// Inside a pod it is the in-cluster config. Otherwise kubeContext is loaded
// from the kubeconfig (KUBECONFIG or ~/.kube/config), whatever that file's
// current-context is, and a context missing from it is an error.
func restConfig(kubeContext string) (*rest.Config, error) {
	if cfg, err := rest.InClusterConfig(); err == nil {
		return cfg, nil
	}
	if kubeContext == "" {
		return nil, errNoKubeContext
	}
	return clientcmd.NewNonInteractiveDeferredLoadingClientConfig(
		clientcmd.NewDefaultClientConfigLoadingRules(),
		&clientcmd.ConfigOverrides{CurrentContext: kubeContext},
	).ClientConfig()
}

// helmSettings returns Helm settings that target the cluster behind
// kubeContext, resolved the same way as restConfig: Helm's KubeContext feeds
// the same kubeconfig loading rules with the same context override. The
// context is resolved here, so a missing one fails before any Helm action runs.
// Helm's client getter keeps the namespace it first resolves with, so it is
// set before that resolution.
func helmSettings(kubeContext, namespace string) (*cli.EnvSettings, error) {
	settings := cli.New()
	settings.SetNamespace(namespace)
	if _, err := rest.InClusterConfig(); err == nil {
		// Helm falls back to the in-cluster config on its own.
		return settings, nil
	}
	if kubeContext == "" {
		return nil, errNoKubeContext
	}
	settings.KubeContext = kubeContext
	if _, err := settings.RESTClientGetter().ToRESTConfig(); err != nil {
		return nil, err
	}
	return settings, nil
}
