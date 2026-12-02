package versions

import "testing"

// TestToolRepo returns the GitHub repository for tools published on GitHub and
// an empty repository for Go, which is published on go.dev.
func TestToolRepo(t *testing.T) {
	cases := []struct {
		tool string
		want string
	}{
		{"go", ""},
		{"k9s", "derailed/k9s"},
		{"actionlint", "rhysd/actionlint"},
		{"gitleaks", "gitleaks/gitleaks"},
		{"kind", "kubernetes-sigs/kind"},
	}
	for _, tc := range cases {
		got, err := ToolRepo(tc.tool)
		if err != nil || got != tc.want {
			t.Errorf("ToolRepo(%q) = %q, %v, want %q", tc.tool, got, err, tc.want)
		}
	}
	if _, err := ToolRepo("unknown"); err == nil {
		t.Error("ToolRepo accepted an unknown tool")
	}
}

// TestToolArchiveURL covers every image tool and supported architecture, including
// the gitleaks amd64 x64 naming and kind's bare binary URL.
func TestToolArchiveURL(t *testing.T) {
	cases := []struct {
		tool    string
		version string
		arch    string
		want    string
	}{
		{"go", "1.27.4", "arm64", "https://go.dev/dl/go1.27.4.linux-arm64.tar.gz"},
		{"go", "1.27.4", "amd64", "https://go.dev/dl/go1.27.4.linux-amd64.tar.gz"},
		{"k9s", "0.51.0", "arm64", "https://github.com/derailed/k9s/releases/download/v0.51.0/k9s_Linux_arm64.tar.gz"},
		{"k9s", "0.51.0", "amd64", "https://github.com/derailed/k9s/releases/download/v0.51.0/k9s_Linux_amd64.tar.gz"},
		{"actionlint", "1.7.12", "arm64", "https://github.com/rhysd/actionlint/releases/download/v1.7.12/actionlint_1.7.12_linux_arm64.tar.gz"},
		{"actionlint", "1.7.12", "amd64", "https://github.com/rhysd/actionlint/releases/download/v1.7.12/actionlint_1.7.12_linux_amd64.tar.gz"},
		{"gitleaks", "8.30.1", "arm64", "https://github.com/gitleaks/gitleaks/releases/download/v8.30.1/gitleaks_8.30.1_linux_arm64.tar.gz"},
		{"gitleaks", "8.30.1", "amd64", "https://github.com/gitleaks/gitleaks/releases/download/v8.30.1/gitleaks_8.30.1_linux_x64.tar.gz"},
		{"kind", "0.33.0", "arm64", "https://github.com/kubernetes-sigs/kind/releases/download/v0.33.0/kind-linux-arm64"},
		{"kind", "0.33.0", "amd64", "https://github.com/kubernetes-sigs/kind/releases/download/v0.33.0/kind-linux-amd64"},
	}
	for _, tc := range cases {
		got, err := ToolArchiveURL(tc.tool, tc.version, tc.arch)
		if err != nil || got != tc.want {
			t.Errorf("ToolArchiveURL(%q, %q, %q) = %q, %v, want %q", tc.tool, tc.version, tc.arch, got, err, tc.want)
		}
	}
	if _, err := ToolArchiveURL("unknown", "1.0.0", "amd64"); err == nil {
		t.Error("ToolArchiveURL accepted an unknown tool")
	}
	if _, err := ToolArchiveURL("go", "1.27.4", "386"); err == nil {
		t.Error("ToolArchiveURL accepted an unsupported architecture")
	}
}
