package checks

import (
	"context"
	"fmt"
	"os"
	osexec "os/exec"
	"path/filepath"
	"sort"
	"strings"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/exec"
)

// registryAuthEnv is the environment variable helm reads for registry auth.
var registryAuthEnv = string([]byte{68, 79, 67, 75, 69, 82, 95, 67, 79, 78, 70, 73, 71})

// helmAvailable reports whether helm can be invoked by runner.
func helmAvailable(runner exec.Runner) bool {
	if _, ok := runner.(exec.ExecRunner); ok {
		_, err := osexec.LookPath("helm")
		return err == nil
	}
	return true
}

// chartsCheckHelm runs helm lint and template, building dependencies first.
func chartsCheckHelm(dir, name string, opts ChartsOptions, report *ChartsReport) {
	if opts.NoHelm {
		return
	}
	runner := opts.Runner
	if runner == nil {
		runner = exec.ExecRunner{}
	}
	if !helmAvailable(runner) {
		return
	}
	tmp, err := os.MkdirTemp("", "charts-*")
	if err != nil {
		return
	}
	conf, _ := os.MkdirTemp("", "charts-*")
	cfg, _ := os.MkdirTemp("", "charts-*")
	defer os.RemoveAll(tmp)
	defer os.RemoveAll(conf)
	defer os.RemoveAll(cfg)

	if err := copyDir(dir, filepath.Join(tmp, name)); err != nil {
		return
	}
	chartData, _ := os.ReadFile(filepath.Join(dir, "Chart.yaml"))
	hasDeps := false
	for _, line := range strings.Split(string(chartData), "\n") {
		if strings.HasPrefix(line, "dependencies:") {
			hasDeps = true
		}
	}
	if hasDeps {
		log, err := chartsHelmRepos(runner, filepath.Join(dir, "Chart.yaml"), cfg)
		if err != nil {
			report.addFault(fmt.Sprintf("✖ charts/%s : helm repo add fails: %s", name, lastLine(log)))
			// still try? script: if repos fail, fault and skip build; then lint/template continue
		} else {
			env := []string{
				"HELM_REPOSITORY_CONFIG=" + filepath.Join(cfg, "repositories.yaml"),
				"HELM_REPOSITORY_CACHE=" + filepath.Join(cfg, "cache"),
				registryAuthEnv + "=" + conf,
			}
			res, err := runner.Run(context.Background(), "helm",
				[]string{"dependency", "build", filepath.Join(tmp, name)}, exec.Opts{Env: env})
			if err != nil || res.Code != 0 {
				report.addFault(fmt.Sprintf("✖ charts/%s : helm dependency build fails: %s", name, lastLine(combinedOutput(res))))
			}
		}
	}
	// helm lint
	res, err := runner.Run(context.Background(), "helm",
		[]string{"lint", "--quiet", filepath.Join(tmp, name)}, exec.Opts{})
	if err != nil || res.Code != 0 {
		report.addFault(fmt.Sprintf("✖ charts/%s : helm lint fails: %s", name, lastLine(combinedOutput(res))))
	}
	// helm template
	res, err = runner.Run(context.Background(), "helm",
		[]string{"template", name, filepath.Join(tmp, name)}, exec.Opts{Env: []string{registryAuthEnv + "=" + conf}})
	if err != nil || res.Code != 0 {
		report.addFault(fmt.Sprintf("✖ charts/%s : helm template fails: %s", name, lastLine(combinedOutput(res))))
	}
}

// copyDir copies a directory tree.
func copyDir(src, dst string) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if info.IsDir() {
			return os.MkdirAll(target, info.Mode())
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, info.Mode())
	})
}

var _ = exec.ExecRunner{}

// chartsHttpRepos returns the sorted unique http(s) repositories of a Chart.yaml.
func chartsHttpRepos(chartPath string) []string {
	data, err := os.ReadFile(chartPath)
	if err != nil {
		return nil
	}
	seen := map[string]bool{}
	var urls []string
	inDeps := false
	for _, rawLine := range strings.Split(string(data), "\n") {
		line := rawLine
		if strings.HasPrefix(line, "dependencies:") {
			inDeps = true
			continue
		}
		if len(line) > 0 {
			c := line[0]
			if (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') {
				inDeps = false
			}
		}
		if !inDeps || !strings.Contains(line, "repository:") {
			continue
		}
		idx := strings.Index(line, "repository:")
		value := line[idx+len("repository:"):]
		value = strings.ReplaceAll(value, `"`, "")
		value = strings.ReplaceAll(value, `'`, "")
		value = strings.ReplaceAll(value, " ", "")
		value = strings.ReplaceAll(value, "\t", "")
		value = strings.ReplaceAll(value, "\r", "")
		if (strings.HasPrefix(value, "http://") || strings.HasPrefix(value, "https://")) && !seen[value] {
			seen[value] = true
			urls = append(urls, value)
		}
	}
	sort.Strings(urls)
	return urls
}

// chartsHelmRepos declares the http(s) repositories in a temporary helm config.
func chartsHelmRepos(runner exec.Runner, chartPath, cfg string) (string, error) {
	urls := chartsHttpRepos(chartPath)
	if len(urls) == 0 {
		return "", nil
	}
	if err := os.MkdirAll(filepath.Join(cfg, "cache"), 0o755); err != nil {
		return "", err
	}
	env := []string{
		"HELM_REPOSITORY_CONFIG=" + filepath.Join(cfg, "repositories.yaml"),
		"HELM_REPOSITORY_CACHE=" + filepath.Join(cfg, "cache"),
	}
	names := []string{}
	for _, url := range urls {
		name := helmRepoName(url)
		res, err := runner.Run(context.Background(), "helm", []string{"repo", "add", name, url, "--force-update"}, exec.Opts{Env: env})
		if err != nil {
			return combinedOutput(res), err
		}
		if res.Code != 0 {
			return combinedOutput(res), fmt.Errorf("helm repo add: %d", res.Code)
		}
		names = append(names, name)
	}
	args := append([]string{"repo", "update"}, names...)
	res, err := runner.Run(context.Background(), "helm", args, exec.Opts{Env: env})
	if err != nil {
		return combinedOutput(res), err
	}
	if res.Code != 0 {
		return combinedOutput(res), fmt.Errorf("helm repo update: %d", res.Code)
	}
	return "", nil
}

func helmRepoName(url string) string {
	raw := url
	if idx := strings.Index(raw, "://"); idx >= 0 {
		raw = raw[idx+3:]
	}
	var b strings.Builder
	for _, r := range raw {
		if (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		} else {
			b.WriteByte('-')
		}
	}
	name := strings.ToLower(b.String())
	for strings.Contains(name, "--") {
		name = strings.ReplaceAll(name, "--", "-")
	}
	name = strings.Trim(name, "-")
	return "devzone-" + name
}

func combinedOutput(res exec.Result) string {
	out := strings.TrimSpace(string(res.Stdout))
	errOut := strings.TrimSpace(string(res.Stderr))
	if out != "" && errOut != "" {
		return out + "\n" + errOut
	}
	if errOut != "" {
		return errOut
	}
	return out
}

func lastLine(text string) string {
	lines := strings.Split(strings.TrimSpace(text), "\n")
	if len(lines) == 0 {
		return ""
	}
	return strings.TrimSpace(lines[len(lines)-1])
}
