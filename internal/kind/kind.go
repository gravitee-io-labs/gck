package kind

import (
	"fmt"
	"time"

	"sigs.k8s.io/kind/pkg/cluster"
)

const waitForReadyTimeout = 2 * time.Minute

// Create creates the named cluster from rawConfig unless it already exists. A
// non-empty nodeImage replaces the node image on every node, which sets the
// Kubernetes version; empty keeps the default of the Kind library gck embeds.
func Create(name string, rawConfig []byte, nodeImage string) error {
	provider := cluster.NewProvider()

	exists, err := Exists(name)
	if err != nil {
		return err
	}
	if exists {
		return nil
	}

	opts := []cluster.CreateOption{
		cluster.CreateWithRawConfig(rawConfig),
		cluster.CreateWithWaitForReady(waitForReadyTimeout),
	}
	if nodeImage != "" {
		opts = append(opts, cluster.CreateWithNodeImage(nodeImage))
	}
	return provider.Create(name, opts...)
}

func Delete(name string) error {
	provider := cluster.NewProvider()

	exists, err := Exists(name)
	if err != nil {
		return err
	}
	if !exists {
		return nil
	}

	return provider.Delete(name, "")
}

// KubeContext returns the kubeconfig context Kind writes for the named cluster.
func KubeContext(name string) string {
	return "kind-" + name
}

func Exists(name string) (bool, error) {
	provider := cluster.NewProvider()

	clusters, err := provider.List()
	if err != nil {
		return false, fmt.Errorf("listing Kind clusters: %w", err)
	}

	for _, c := range clusters {
		if c == name {
			return true, nil
		}
	}
	return false, nil
}
