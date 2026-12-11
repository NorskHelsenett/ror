// Package kubeconfig reads and writes kubeconfig files the way kubectl does.
//
// Unlike v1, it merges every file listed in $KUBECONFIG, writes each change
// back to the file that defines the entry, accepts an explicit path (as
// kubectl --kubeconfig does), and never overwrites a file it could not read.
package kubeconfig

import (
	"errors"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"k8s.io/client-go/tools/clientcmd"
	clientcmdapi "k8s.io/client-go/tools/clientcmd/api"
)

// KubeConfig is a kubeconfig, possibly merged from several files.
type KubeConfig struct {
	Config *clientcmdapi.Config
	// Path is the file that new entries and the current context are written to.
	Path   string
	Errors []error

	// access locates the files Config was read from, so Write can update each
	// entry in the file that defines it. It is nil when KubeConfig is built as
	// a struct literal; Write then treats Path as the only file.
	access *clientcmd.PathOptions
}

// MustLoadFromDefaultFile is like LoadFromDefaultFile but panics on error.
func MustLoadFromDefaultFile() *KubeConfig {
	config, err := LoadFromDefaultFile()
	if err != nil {
		panic(err)
	}
	return config
}

// MustLoadFromFile is like LoadFromFile but panics on error.
func MustLoadFromFile(path string) *KubeConfig {
	config, err := LoadFromFile(path)
	if err != nil {
		panic(err)
	}
	return config
}

// LoadFromDefaultFile is like Load("") but returns a not-exist error when none
// of the kubeconfig files exist.
func LoadFromDefaultFile() (*KubeConfig, error) {
	return loadExisting(pathOptions(""))
}

// LoadFromFile is like Load(path) but returns a not-exist error when the file
// does not exist.
func LoadFromFile(path string) (*KubeConfig, error) {
	return loadExisting(pathOptions(path))
}

// Load reads the kubeconfig the way kubectl does: only explicit when it is set,
// otherwise every file in $KUBECONFIG merged, where the first file to define a
// name wins, otherwise ~/.kube/config. Missing files are treated as empty, and
// Write creates them.
func Load(explicit string) (*KubeConfig, error) {
	return load(pathOptions(explicit))
}

// LoadOrNewKubeConfig is like Load("") but records a load error on the
// KubeConfig instead of returning it, so Write refuses to overwrite a file
// that could not be read.
func LoadOrNewKubeConfig() *KubeConfig {
	config, err := Load("")
	if err != nil {
		config = NewKubeConfig()
		config.Errors = append(config.Errors, err)
	}
	return config
}

// NewKubeConfig returns an empty kubeconfig for the default files. Writing it
// replaces their contents.
func NewKubeConfig() *KubeConfig {
	access := pathOptions("")
	return &KubeConfig{
		Config: clientcmdapi.NewConfig(),
		Path:   access.GetDefaultFilename(),
		access: access,
	}
}

func pathOptions(explicit string) *clientcmd.PathOptions {
	access := clientcmd.NewDefaultPathOptions()
	access.LoadingRules.ExplicitPath = explicit
	return access
}

func load(access *clientcmd.PathOptions) (*KubeConfig, error) {
	config, err := access.GetStartingConfig()
	if err != nil {
		return nil, fmt.Errorf("loading kubeconfig: %w", err)
	}
	return &KubeConfig{
		Config: config,
		Path:   access.GetDefaultFilename(),
		access: access,
	}, nil
}

func loadExisting(access *clientcmd.PathOptions) (*KubeConfig, error) {
	for _, path := range access.GetLoadingPrecedence() {
		if _, err := os.Stat(path); err == nil {
			return load(access)
		}
	}
	_, err := os.Stat(access.GetDefaultFilename())
	return nil, err
}

// IsExpired check if the selected contexts token is expired
func (k *KubeConfig) IsExpired(context string) (bool, error) {
	if k == nil {
		return true, nil
	}
	if errs := k.HandleErrors(); errs != nil {
		return true, errs
	}

	if k.Config.Contexts[context] == nil || k.Config.Contexts[context].AuthInfo == "" {
		return true, nil
	}

	authInfo, exists := k.Config.AuthInfos[k.Config.Contexts[context].AuthInfo]
	if !exists {
		return true, nil
	}

	if authInfo.Token == "" {
		// we can't check if the token is expired if it's not set
		return true, nil
	}
	token, _, err := new(jwt.Parser).ParseUnverified(authInfo.Token, jwt.MapClaims{})

	if err != nil {
		return true, err
	}

	claims := token.Claims.(jwt.MapClaims)

	expiry := int64(claims["exp"].(float64))
	now := time.Now().Unix()

	if now > expiry {
		return true, nil
	}

	return false, nil
}

func (k *KubeConfig) MemberOfGroup(context string, group string) (bool, error) {
	if k == nil {
		return false, nil
	}
	if errs := k.HandleErrors(); errs != nil {
		return false, errs
	}

	if k.Config.Contexts[context] == nil || k.Config.Contexts[context].AuthInfo == "" {
		return false, nil
	}

	authInfo, exists := k.Config.AuthInfos[k.Config.Contexts[context].AuthInfo]
	if !exists {
		return false, nil
	}

	if authInfo.Token == "" {
		// we can't check if the token is expired if it's not set
		return false, nil
	}
	token, _, err := new(jwt.Parser).ParseUnverified(authInfo.Token, jwt.MapClaims{})

	if err != nil {
		return false, err
	}

	claims := token.Claims.(jwt.MapClaims)

	groupsClaim, ok := claims["groups"]
	if !ok {
		return false, nil
	}

	groups, ok := groupsClaim.([]any)
	if !ok {
		return false, nil
	}

	for _, v := range groups {
		if fmt.Sprintf("%v", v) == group {
			return true, nil
		}
	}
	return false, nil
}

// MergeYaml merges the clusters, users and contexts in yaml into the
// kubeconfig. Entries that already exist stay in the file that defines them,
// and contexts keep their namespace.
func (k *KubeConfig) MergeYaml(yaml []byte) *KubeConfig {
	mergeConfig, err := clientcmd.Load(yaml)
	if err != nil {
		k.Errors = append(k.Errors, err)
		return k
	}

	if k.Config == nil {
		k.Config = mergeConfig
		return k
	}

	for key, v := range mergeConfig.Clusters {
		if old := k.Config.Clusters[key]; old != nil {
			v.LocationOfOrigin = old.LocationOfOrigin
		}
		k.Config.Clusters[key] = v
	}
	for key, v := range mergeConfig.AuthInfos {
		if old := k.Config.AuthInfos[key]; old != nil {
			v.LocationOfOrigin = old.LocationOfOrigin
		}
		k.Config.AuthInfos[key] = v
	}
	for key, v := range mergeConfig.Contexts {
		if old := k.Config.Contexts[key]; old != nil {
			v.LocationOfOrigin = old.LocationOfOrigin
			if old.Namespace != "" {
				v.Namespace = old.Namespace
			}
		}
		k.Config.Contexts[key] = v
	}

	return k
}

// Write saves the kubeconfig the way kubectl does: changed entries are written
// to the file that defines them, new entries and the current context to Path,
// and removed entries are deleted from their file. Files that are not changed
// are left untouched.
func (k *KubeConfig) Write() error {
	if errs := k.HandleErrors(); errs != nil {
		return errs
	}

	if k.Config == nil {
		return errors.New("kubeconfig is nil")
	}
	access := k.access
	if access == nil {
		access = pathOptions(k.Path)
	}
	// Paths are not resolved when loading, so they must not be relativized
	// when writing.
	return clientcmd.ModifyConfig(access, *k.Config, false)
}

// Handle errors return a string of errors
func (k *KubeConfig) HandleErrors() error {
	if len(k.Errors) == 0 {
		return nil
	}

	var errs strings.Builder
	for _, err := range k.Errors {
		errs.WriteString(err.Error())
		errs.WriteByte('\n')
	}
	return fmt.Errorf("errors: %s", errs.String())
}

// SetCurrentContext sets the current context
func (k *KubeConfig) SetContext(context string) *KubeConfig {
	k.Config.CurrentContext = context
	return k
}

// GetCurrentContext gets the current context
func (k *KubeConfig) GetContext() (string, error) {
	if errs := k.HandleErrors(); errs != nil {
		return "", errs
	}
	return k.Config.CurrentContext, nil
}

// SetNamespace sets the namespace for the current context
func (k *KubeConfig) SetNamespace(namespace string) *KubeConfig {
	if errs := k.HandleErrors(); errs != nil {
		return k
	}

	context := k.Config.Contexts[k.Config.CurrentContext]
	context.Namespace = namespace
	k.Config.Contexts[k.Config.CurrentContext] = context
	err := k.Write()
	if err != nil {
		k.Errors = append(k.Errors, err)
	}
	return k
}

// RemoveExpiredContexts removes every context whose token has expired, prunes
// the user and cluster entries that are left unreferenced and clears the current
// context if it was removed. It returns the names of the removed contexts,
// sorted. Contexts without a token (for example client-certificate or exec based
// auth) are never considered expired and are left untouched.
func (k *KubeConfig) RemoveExpiredContexts() []string {
	if k == nil || k.Config == nil {
		return nil
	}

	var removed []string
	for name, context := range k.Config.Contexts {
		if context != nil && k.contextTokenExpired(context) {
			delete(k.Config.Contexts, name)
			removed = append(removed, name)
		}
	}
	if len(removed) == 0 {
		return nil
	}

	k.pruneOrphans()

	if _, ok := k.Config.Contexts[k.Config.CurrentContext]; !ok {
		k.Config.CurrentContext = ""
	}

	sort.Strings(removed)
	return removed
}

// contextTokenExpired reports whether the context's user has a token that has
// expired.
func (k *KubeConfig) contextTokenExpired(context *clientcmdapi.Context) bool {
	authInfo, ok := k.Config.AuthInfos[context.AuthInfo]
	if !ok || authInfo.Token == "" {
		return false
	}

	parsed, _, err := new(jwt.Parser).ParseUnverified(authInfo.Token, jwt.MapClaims{})
	if err != nil {
		return false
	}
	claims, ok := parsed.Claims.(jwt.MapClaims)
	if !ok {
		return false
	}
	exp, ok := claims["exp"].(float64)
	if !ok {
		return false
	}
	return time.Now().Unix() > int64(exp)
}

// pruneOrphans removes user and cluster entries that are no longer referenced by
// any remaining context.
func (k *KubeConfig) pruneOrphans() {
	usedAuthInfos := make(map[string]struct{})
	usedClusters := make(map[string]struct{})
	for _, context := range k.Config.Contexts {
		if context == nil {
			continue
		}
		usedAuthInfos[context.AuthInfo] = struct{}{}
		usedClusters[context.Cluster] = struct{}{}
	}

	for name := range k.Config.AuthInfos {
		if _, ok := usedAuthInfos[name]; !ok {
			delete(k.Config.AuthInfos, name)
		}
	}
	for name := range k.Config.Clusters {
		if _, ok := usedClusters[name]; !ok {
			delete(k.Config.Clusters, name)
		}
	}
}
