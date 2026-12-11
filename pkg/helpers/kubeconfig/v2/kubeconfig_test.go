package kubeconfig_test

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/NorskHelsenett/ror/pkg/helpers/kubeconfig/v2"
	"github.com/golang-jwt/jwt/v5"
	"k8s.io/client-go/tools/clientcmd"
	clientcmdapi "k8s.io/client-go/tools/clientcmd/api"
)

// These tests set KUBECONFIG, so they cannot run in parallel.

func TestLoadMergesKubeconfigFiles(t *testing.T) {
	dir := t.TempDir()
	a, b := filepath.Join(dir, "a"), filepath.Join(dir, "b")
	writeConfig(t, a, entry("shared", "https://a", token(t, time.Hour)), entry("only-a", "https://a", token(t, time.Hour)))
	writeConfig(t, b, entry("shared", "https://b", token(t, time.Hour)), entry("only-b", "https://b", token(t, time.Hour)))
	setKubeconfigEnv(t, a, b)

	kc, err := kubeconfig.Load("")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if got, want := contextNames(kc.Config), []string{"only-a", "only-b", "shared"}; !slices.Equal(got, want) {
		t.Errorf("contexts = %v, want %v", got, want)
	}
	if got := kc.Config.Clusters["shared"].Server; got != "https://a" {
		t.Errorf("shared cluster server = %q, want the first file's %q", got, "https://a")
	}
}

func TestWriteUpdatesEntriesInTheFileThatDefinesThem(t *testing.T) {
	dir := t.TempDir()
	a, b := filepath.Join(dir, "a"), filepath.Join(dir, "b")
	writeConfig(t, a, entry("only-a", "https://a", token(t, time.Hour)))
	writeConfig(t, b, entry("only-b", "https://b", token(t, time.Hour)))
	setKubeconfigEnv(t, a, b)
	before := readFile(t, a)

	kc, err := kubeconfig.Load("")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	refreshed := token(t, 2*time.Hour)
	if err := kc.MergeYaml(yamlFor(t, entry("only-b", "https://b", refreshed))).Write(); err != nil {
		t.Fatalf("Write: %v", err)
	}

	if got := readConfig(t, b).AuthInfos["only-b"].Token; got != refreshed {
		t.Errorf("token in b = %q, want the refreshed token", got)
	}
	if !bytes.Equal(readFile(t, a), before) {
		t.Errorf("a was modified:\n%s", readFile(t, a))
	}
}

func TestWriteAddsNewEntriesToTheFirstExistingFile(t *testing.T) {
	dir := t.TempDir()
	missing, b, c := filepath.Join(dir, "missing"), filepath.Join(dir, "b"), filepath.Join(dir, "c")
	writeConfig(t, b, entry("only-b", "https://b", token(t, time.Hour)))
	writeConfig(t, c, entry("only-c", "https://c", token(t, time.Hour)))
	setKubeconfigEnv(t, missing, b, c)
	before := readFile(t, c)

	kc, err := kubeconfig.Load("")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if err := kc.MergeYaml(yamlFor(t, entry("new", "https://new", token(t, time.Hour)))).SetContext("new").Write(); err != nil {
		t.Fatalf("Write: %v", err)
	}

	got := readConfig(t, b)
	if got.Contexts["new"] == nil || got.CurrentContext != "new" {
		t.Errorf("b contexts = %v, current-context = %q; want new context selected", contextNames(got), got.CurrentContext)
	}
	if !bytes.Equal(readFile(t, c), before) {
		t.Errorf("c was modified:\n%s", readFile(t, c))
	}
	if _, err := os.Stat(missing); !os.IsNotExist(err) {
		t.Errorf("missing file was created: %v", err)
	}
}

func TestWriteRemovesExpiredContextsFromTheFileThatDefinesThem(t *testing.T) {
	dir := t.TempDir()
	a, b := filepath.Join(dir, "a"), filepath.Join(dir, "b")
	writeConfig(t, a, entry("fresh", "https://a", token(t, time.Hour)))
	writeConfig(t, b, entry("expired", "https://b", token(t, -time.Hour)), entry("also-fresh", "https://b", token(t, time.Hour)))
	setKubeconfigEnv(t, a, b)
	before := readFile(t, a)

	kc, err := kubeconfig.Load("")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if removed := kc.RemoveExpiredContexts(); !slices.Equal(removed, []string{"expired"}) {
		t.Fatalf("removed = %v, want [expired]", removed)
	}
	if err := kc.Write(); err != nil {
		t.Fatalf("Write: %v", err)
	}

	got := readConfig(t, b)
	if got.Contexts["expired"] != nil || got.AuthInfos["expired"] != nil || got.Clusters["expired"] != nil {
		t.Errorf("expired entries still in b: %v", contextNames(got))
	}
	if got.Contexts["also-fresh"] == nil {
		t.Error("also-fresh context was removed from b")
	}
	if !bytes.Equal(readFile(t, a), before) {
		t.Errorf("a was modified:\n%s", readFile(t, a))
	}
}

func TestMalformedKubeconfigIsNeverOverwritten(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config")
	malformed := []byte("this: [is not a kubeconfig")
	if err := os.WriteFile(path, malformed, 0o600); err != nil {
		t.Fatal(err)
	}
	setKubeconfigEnv(t, path)

	if _, err := kubeconfig.Load(""); err == nil {
		t.Error("Load succeeded on a malformed file")
	}
	err := kubeconfig.LoadOrNewKubeConfig().MergeYaml(yamlFor(t, entry("new", "https://new", token(t, time.Hour)))).Write()
	if err == nil {
		t.Error("LoadOrNewKubeConfig().Write() succeeded on a malformed file")
	}
	if !bytes.Equal(readFile(t, path), malformed) {
		t.Errorf("malformed file was overwritten:\n%s", readFile(t, path))
	}
}

func TestLoadExplicitPathIgnoresKUBECONFIG(t *testing.T) {
	dir := t.TempDir()
	envFile, explicit := filepath.Join(dir, "env"), filepath.Join(dir, "nested", "explicit")
	writeConfig(t, envFile, entry("from-env", "https://env", token(t, time.Hour)))
	setKubeconfigEnv(t, envFile)
	before := readFile(t, envFile)

	kc, err := kubeconfig.Load(explicit)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(kc.Config.Contexts) != 0 {
		t.Errorf("contexts = %v, want none from a missing explicit file", contextNames(kc.Config))
	}
	if err := kc.MergeYaml(yamlFor(t, entry("new", "https://new", token(t, time.Hour)))).SetContext("new").Write(); err != nil {
		t.Fatalf("Write: %v", err)
	}

	if got := readConfig(t, explicit); got.Contexts["new"] == nil || got.CurrentContext != "new" {
		t.Errorf("explicit file contexts = %v, current-context = %q", contextNames(got), got.CurrentContext)
	}
	if !bytes.Equal(readFile(t, envFile), before) {
		t.Errorf("KUBECONFIG file was modified:\n%s", readFile(t, envFile))
	}
}

func TestLoadFromFileRequiresAnExistingFile(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing")
	setKubeconfigEnv(t, missing)

	if _, err := kubeconfig.LoadFromFile(missing); !os.IsNotExist(err) {
		t.Errorf("LoadFromFile err = %v, want not-exist", err)
	}
	if _, err := kubeconfig.LoadFromDefaultFile(); !os.IsNotExist(err) {
		t.Errorf("LoadFromDefaultFile err = %v, want not-exist", err)
	}
}

func TestMergeYamlInvalidYamlBlocksWrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config")
	writeConfig(t, path, entry("existing", "https://a", token(t, time.Hour)))
	setKubeconfigEnv(t, path)
	before := readFile(t, path)

	kc, err := kubeconfig.Load("")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if err := kc.MergeYaml([]byte("not: [yaml")).Write(); err == nil {
		t.Error("Write succeeded after merging invalid yaml")
	}
	if !bytes.Equal(readFile(t, path), before) {
		t.Errorf("file was modified:\n%s", readFile(t, path))
	}
}

type testEntry struct {
	name, server, token string
}

func entry(name, server, token string) testEntry {
	return testEntry{name: name, server: server, token: token}
}

func configFor(entries ...testEntry) *clientcmdapi.Config {
	config := clientcmdapi.NewConfig()
	for _, e := range entries {
		config.Clusters[e.name] = &clientcmdapi.Cluster{Server: e.server}
		config.AuthInfos[e.name] = &clientcmdapi.AuthInfo{Token: e.token}
		config.Contexts[e.name] = &clientcmdapi.Context{Cluster: e.name, AuthInfo: e.name}
	}
	return config
}

func yamlFor(t *testing.T, entries ...testEntry) []byte {
	t.Helper()
	data, err := clientcmd.Write(*configFor(entries...))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func writeConfig(t *testing.T, path string, entries ...testEntry) {
	t.Helper()
	if err := clientcmd.WriteToFile(*configFor(entries...), path); err != nil {
		t.Fatal(err)
	}
}

func readConfig(t *testing.T, path string) *clientcmdapi.Config {
	t.Helper()
	config, err := clientcmd.LoadFromFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return config
}

func readFile(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func setKubeconfigEnv(t *testing.T, paths ...string) {
	t.Helper()
	t.Setenv(clientcmd.RecommendedConfigPathEnvVar, strings.Join(paths, string(os.PathListSeparator)))
}

func contextNames(config *clientcmdapi.Config) []string {
	names := make([]string, 0, len(config.Contexts))
	for name := range config.Contexts {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

func token(t *testing.T, validFor time.Duration) string {
	t.Helper()
	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"exp": time.Now().Add(validFor).Unix(),
	}).SignedString([]byte("test"))
	if err != nil {
		t.Fatal(err)
	}
	return signed
}
