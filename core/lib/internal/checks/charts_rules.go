package checks

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/config"
)

// chartKey reads a top-level key of a Chart.yaml file, with quotes removed.
func chartKey(path, key string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(data), "\n") {
		prefix := key + ":"
		if !strings.HasPrefix(line, prefix) {
			continue
		}
		value := strings.TrimSpace(strings.TrimPrefix(line, prefix))
		value = strings.Trim(value, `"`)
		value = strings.Trim(value, `'`)
		return strings.TrimSpace(value)
	}
	return ""
}

var chartsSemverRe = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+([-+][0-9A-Za-z.+-]*)?$`)

// chartsCheckChartYaml checks the Chart.yaml fields of a chart.
func chartsCheckChartYaml(dir, name string, report *ChartsReport) {
	chartPath := filepath.Join(dir, "Chart.yaml")
	if chartKey(chartPath, "name") != name {
		report.addFault(fmt.Sprintf("✖ charts/%s : Chart.yaml name must be %q", name, name))
	}
	if chartKey(chartPath, "type") != "application" {
		report.addFault(fmt.Sprintf("✖ charts/%s : Chart.yaml type must be application", name))
	}
	if !chartsSemverRe.MatchString(chartKey(chartPath, "version")) {
		report.addFault(fmt.Sprintf("✖ charts/%s : Chart.yaml version must be semver", name))
	}
	if chartKey(chartPath, "appVersion") == "" {
		report.addFault(fmt.Sprintf("✖ charts/%s : Chart.yaml appVersion must not be empty", name))
	}
	if chartKey(chartPath, "description") == "" {
		report.addFault(fmt.Sprintf("✖ charts/%s : Chart.yaml description must not be empty", name))
	}
}

// chartsCheckWrapper checks the wrapper family rules.
func chartsCheckWrapper(dir, name string, report *ChartsReport) {
	if _, err := os.Stat(filepath.Join(dir, "Chart.lock")); err != nil {
		report.addFault(fmt.Sprintf("✖ charts/%s : wrapper without Chart.lock (commit it)", name))
	}
	chartPath := filepath.Join(dir, "Chart.yaml")
	data, _ := os.ReadFile(chartPath)
	hasNonOCI := false
	for _, line := range strings.Split(string(data), "\n") {
		if !strings.Contains(line, "repository:") {
			continue
		}
		idx := strings.Index(line, "repository:")
		value := strings.TrimSpace(line[idx+len("repository:"):])
		value = strings.Trim(value, `"`)
		value = strings.Trim(value, `'`)
		if !strings.Contains(line, "oci://") {
			hasNonOCI = true
		}
	}
	if hasNonOCI {
		report.addWarning(fmt.Sprintf("⚠ charts/%s : a dependency repository is not oci:// (recommended)", name))
	}
}

// chartsCheckTemplates checks the service template rules.
func chartsCheckTemplates(dir, name string, report *ChartsReport) {
	templatesDir := filepath.Join(dir, "templates")
	entries, err := os.ReadDir(templatesDir)
	if err != nil {
		return
	}
	var files []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if strings.HasSuffix(entry.Name(), ".yaml") {
			files = append(files, filepath.Join(templatesDir, entry.Name()))
		}
	}
	sort.Strings(files)
	for _, file := range files {
		rel := "templates/" + filepath.Base(file)
		data, err := os.ReadFile(file)
		if err != nil {
			continue
		}
		text := string(data)
		// namespace check
		for _, line := range strings.Split(text, "\n") {
			if !strings.Contains(line, "namespace:") {
				continue
			}
			trimmed := strings.TrimSpace(line)
			if !strings.HasPrefix(trimmed, "namespace:") {
				// only top-level-ish lines? script greps any line with namespace:
				// keep parity: grep -E '^[[:space:]]*namespace:'
			}
			_ = trimmed
		}
		// Use regex grep parity:
		badNS := false
		for _, line := range strings.Split(text, "\n") {
			if !regexp.MustCompile(`^[[:space:]]*namespace:`).MatchString(line) {
				continue
			}
			if !strings.Contains(line, "Release.Namespace") {
				badNS = true
			}
		}
		if badNS {
			report.addFault(fmt.Sprintf("✖ charts/%s : %s: namespace must be {{ .Release.Namespace }}, not hard-coded", name, rel))
		}
		if regexp.MustCompile(`(?m)^kind:[[:space:]]*Secret`).MatchString(text) {
			report.addFault(fmt.Sprintf("✖ charts/%s : %s: no Secret in a chart (created apart)", name, rel))
		}
		if regexp.MustCompile(`(?m)^kind:[[:space:]]*Ingress`).MatchString(text) {
			report.addFault(fmt.Sprintf("✖ charts/%s : %s: no Ingress in a chart", name, rel))
		}
		if regexp.MustCompile(`type:[[:space:]]*LoadBalancer`).MatchString(text) {
			report.addFault(fmt.Sprintf("✖ charts/%s : %s: no LoadBalancer in a chart", name, rel))
		}
		if !regexp.MustCompile(`(?m)^kind:`).MatchString(text) {
			continue
		}
		for _, label := range []string{
			"app.kubernetes.io/name:",
			"app.kubernetes.io/part-of: devzone",
			"app.kubernetes.io/managed-by: devzone",
		} {
			if !strings.Contains(text, label) {
				report.addFault(fmt.Sprintf("✖ charts/%s : %s: label %s missing", name, rel, label))
			}
		}
	}
}

// chartsCheckValues checks the common keys of values.yaml.
func chartsCheckValues(dir, name string, report *ChartsReport) {
	if name == config.NamespaceWorkspace {
		return
	}
	valuesPath := filepath.Join(dir, "values.yaml")
	data, err := os.ReadFile(valuesPath)
	if err != nil {
		return
	}
	text := string(data)
	for _, key := range []string{"image", "size", "memory", "port", "claim", "resources"} {
		pattern := regexp.MustCompile(`(?m)^` + regexp.QuoteMeta(key) + `:`)
		if !pattern.MatchString(text) {
			report.addFault(fmt.Sprintf("✖ charts/%s : values.yaml lacks the common key %s", name, key))
		}
	}
}

// chartsCheckReferences checks that each chart folder named by the code exists.
func chartsCheckReferences(codeDirs []string, chartsDir string, report *ChartsReport) {
	re := regexp.MustCompile(`(?:core/)?charts/devzone-[a-z0-9-]+`)
	for _, dir := range codeDirs {
		info, err := os.Stat(dir)
		if err != nil || !info.IsDir() {
			continue
		}
		filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
			if err != nil || info.IsDir() {
				return nil
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return nil
			}
			for _, match := range re.FindAllString(string(data), -1) {
				name := strings.TrimPrefix(match, "core/charts/")
				name = strings.TrimPrefix(name, "charts/")
				if _, err := os.Stat(filepath.Join(chartsDir, name)); err != nil {
					report.addFault(fmt.Sprintf("✖ charts/%s : named in %s but the folder is absent", name, path))
				}
			}
			return nil
		})
	}
	_ = sort.Strings
}
