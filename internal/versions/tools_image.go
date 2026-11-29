package versions

import "fmt"

// ImageTools lists the workspace image tools in the order used by --tools,
// so reports and comparisons stay aligned with the shell implementation.
var ImageTools = []string{"go", "k9s", "actionlint", "gitleaks", "kind"}

// toolRepositories maps image tools published on GitHub to their repository.
// Go is published on go.dev and therefore has no GitHub repository entry.
var toolRepositories = map[string]string{
	"k9s":        "derailed/k9s",
	"actionlint": "rhysd/actionlint",
	"gitleaks":   "gitleaks/gitleaks",
	"kind":       "kubernetes-sigs/kind",
}

// ToolRepo returns the GitHub repository releasing tool. Go is published on
// go.dev instead of GitHub, so it returns an empty repository and no error.
func ToolRepo(tool string) (string, error) {
	if !ToolKnown(tool) {
		return "", fmt.Errorf("versions: unknown tool: %s", tool)
	}
	return toolRepositories[tool], nil
}

// ToolArchiveURL returns the download URL of tool for version and arch, using
// the same URL shapes as tools-image.sh. arch is the dpkg architecture name:
// arm64 or amd64. An unknown tool or architecture is reported as an error.
func ToolArchiveURL(tool, version, arch string) (string, error) {
	if !ToolKnown(tool) {
		return "", fmt.Errorf("versions: unknown tool: %s", tool)
	}
	if arch != "arm64" && arch != "amd64" {
		return "", fmt.Errorf("versions: unsupported architecture: %s", arch)
	}
	switch tool {
	case "go":
		return fmt.Sprintf("https://go.dev/dl/go%s.linux-%s.tar.gz", version, arch), nil
	case "k9s":
		return fmt.Sprintf("https://github.com/derailed/k9s/releases/download/v%s/k9s_Linux_%s.tar.gz", version, arch), nil
	case "actionlint":
		return fmt.Sprintf("https://github.com/rhysd/actionlint/releases/download/v%s/actionlint_%s_linux_%s.tar.gz", version, version, arch), nil
	case "gitleaks":
		glArch := arch
		if arch == "amd64" {
			glArch = "x64"
		}
		return fmt.Sprintf("https://github.com/gitleaks/gitleaks/releases/download/v%s/gitleaks_%s_linux_%s.tar.gz", version, version, glArch), nil
	case "kind":
		return fmt.Sprintf("https://github.com/kubernetes-sigs/kind/releases/download/v%s/kind-linux-%s", version, arch), nil
	default:
		return "", fmt.Errorf("versions: unknown tool: %s", tool)
	}
}
