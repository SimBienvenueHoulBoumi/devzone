package config

import (
	"os"
	"path/filepath"
	"strings"
)

// GitOpsRepo returns the GitOps repository address of a devzone folder. The
// environment wins over the [argocd] repo key of .argocd.conf, so a process
// running in the pod can receive the address of the workstation's repository.
// An address that is not a repository URL is rejected.
func GitOpsRepo(root string) string {
	value := gitOpsValue("DEVZONE_ARGOCD_REPO", root, "repo")
	if !strings.HasPrefix(value, "https://") && !strings.HasPrefix(value, "git@") {
		return ""
	}
	if strings.ContainsAny(value, " \t\r\n") {
		return ""
	}
	return value
}

// GitOpsProvider returns the provider of the GitOps repository of a devzone
// folder. The environment wins over the [argocd] provider key of .argocd.conf,
// with the same single rule as the repository address.
func GitOpsProvider(root string) string {
	value := gitOpsValue("DEVZONE_ARGOCD_PROVIDER", root, "provider")
	if strings.ContainsAny(value, " \t\r\n") {
		return ""
	}
	return value
}

// gitOpsValue reads one [argocd] key from the environment or from the config
// file of root. GetKeyInSection already discards invalid file values, so both
// readers of the GitOps settings share the same resolution rule.
func gitOpsValue(env, root, key string) string {
	if value := os.Getenv(env); value != "" {
		return value
	}
	return GetKeyInSection(filepath.Join(root, ".argocd.conf"), "argocd", key)
}
