package installer

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/gravitee-io-labs/gck/internal/config"
)

const (
	targetServer = "https://127.0.0.1:41001"
	otherServer  = "https://127.0.0.1:42002"
)

// twoClusterKubeconfig writes a kubeconfig holding kind-target and kind-other,
// with kind-other as current-context (the cluster created last), points
// KUBECONFIG at it and rules out the in-cluster config.
func twoClusterKubeconfig(t *testing.T) {
	t.Helper()
	const kubeconfig = `apiVersion: v1
kind: Config
current-context: kind-other
clusters:
- name: kind-target
  cluster:
    server: ` + targetServer + `
- name: kind-other
  cluster:
    server: ` + otherServer + `
users:
- name: kind-target
  user:
    token: target
- name: kind-other
  user:
    token: other
contexts:
- name: kind-target
  context:
    cluster: kind-target
    user: kind-target
- name: kind-other
  context:
    cluster: kind-other
    user: kind-other
`
	path := filepath.Join(t.TempDir(), "config")
	if err := os.WriteFile(path, []byte(kubeconfig), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("KUBECONFIG", path)
	t.Setenv("HELM_KUBECONTEXT", "")
	t.Setenv("KUBERNETES_SERVICE_HOST", "")
	t.Setenv("KUBERNETES_SERVICE_PORT", "")
}

func TestRestConfigTargetsKubeContextNotCurrentContext(t *testing.T) {
	twoClusterKubeconfig(t)

	cfg, err := restConfig("kind-target")
	if err != nil {
		t.Fatalf("restConfig: %v", err)
	}
	if cfg.Host != targetServer {
		t.Errorf("host = %s, want %s (kind-target, not the current-context kind-other)", cfg.Host, targetServer)
	}
}

func TestHelmSettingsTargetKubeContextNotCurrentContext(t *testing.T) {
	twoClusterKubeconfig(t)

	settings, err := helmSettings("kind-target", "apps")
	if err != nil {
		t.Fatalf("helmSettings: %v", err)
	}
	cfg, err := settings.RESTClientGetter().ToRESTConfig()
	if err != nil {
		t.Fatalf("ToRESTConfig: %v", err)
	}
	if cfg.Host != targetServer {
		t.Errorf("host = %s, want %s (kind-target, not the current-context kind-other)", cfg.Host, targetServer)
	}
	if ns := settings.Namespace(); ns != "apps" {
		t.Errorf("namespace = %q, want apps", ns)
	}
}

func TestKubeContextMissingFromKubeconfigFails(t *testing.T) {
	twoClusterKubeconfig(t)

	if _, err := restConfig("kind-gone"); err == nil {
		t.Error("restConfig: want an error for a context missing from the kubeconfig, got the config of another cluster")
	}
	if _, err := helmSettings("kind-gone", "default"); err == nil {
		t.Error("helmSettings: want an error for a context missing from the kubeconfig, got settings for another cluster")
	}
}

func TestEmptyKubeContextFails(t *testing.T) {
	twoClusterKubeconfig(t)

	if _, err := restConfig(""); !errors.Is(err, errNoKubeContext) {
		t.Errorf("restConfig: err = %v, want errNoKubeContext", err)
	}
	if _, err := helmSettings("", "default"); !errors.Is(err, errNoKubeContext) {
		t.Errorf("helmSettings: err = %v, want errNoKubeContext", err)
	}
}

// An install whose kube context is missing from the kubeconfig stops before
// touching any cluster, rather than applying to the current-context.
func TestManifestInstallFailsOnMissingKubeContext(t *testing.T) {
	twoClusterKubeconfig(t)

	comp := config.Component{
		Name: "app",
		K8s:  &config.K8sSpec{Manifests: []map[string]any{{"apiVersion": "v1", "kind": "ConfigMap"}}},
	}
	err := (&ManifestInstaller{}).Install(t.Context(), comp, t.TempDir(), InstallOpts{KubeContext: "kind-gone", DryRun: true})
	if err == nil {
		t.Fatal("want an error for a kube context missing from the kubeconfig")
	}
}
