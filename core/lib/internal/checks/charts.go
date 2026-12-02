// Package checks holds the repository checks ported from the shell scripts.
package checks

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/exec"
)

// ChartsOptions carries the inputs of the charts convention check.
type ChartsOptions struct {
	Runner    exec.Runner
	Root      string
	ChartsDir string
	CodeDirs  any
	NoHelm    bool
}

// ChartsReport is the result of the charts convention check.
type ChartsReport struct {
	Charts   int
	Count    int
	N        int
	Total    int
	Faults   []string
	Warnings []string
	Lines    []string
}

var chartsFolderRe = regexp.MustCompile(`^devzone-[a-z0-9-]+$`)

// normalizeChartsOptions fills the defaults of an options value.
func normalizeChartsOptions(opts ChartsOptions) ChartsOptions {
	if opts.Runner == nil {
		opts.Runner = exec.ExecRunner{}
	}
	if opts.ChartsDir == "" {
		if opts.Root != "" {
			opts.ChartsDir = filepath.Join(opts.Root, "core", "charts")
		} else {
			opts.ChartsDir = "charts"
		}
	}
	var dirs []string
	switch v := opts.CodeDirs.(type) {
	case string:
		dirs = append(dirs, strings.Fields(v)...)
	case []string:
		dirs = append(dirs, v...)
	case []any:
		for _, item := range v {
			if s, ok := item.(string); ok {
				dirs = append(dirs, s)
			}
		}
	}
	if len(dirs) == 0 && opts.Root != "" {
		dirs = []string{
			filepath.Join(opts.Root, ".devcontainer"),
			filepath.Join(opts.Root, "core", "manage", "scripts"),
		}
	}
	opts.CodeDirs = dirs
	return opts
}

func (r *ChartsReport) addFault(msg string) {
	r.Faults = append(r.Faults, msg)
	r.Lines = append(r.Lines, msg)
}

func (r *ChartsReport) addWarning(msg string) {
	r.Warnings = append(r.Warnings, msg)
	r.Lines = append(r.Lines, msg)
}

func (r *ChartsReport) setCount(n int) {
	r.Charts = n
	r.Count = n
	r.N = n
	r.Total = n
}

// CheckCharts checks the convention of the charts under opts.
func CheckCharts(opts ChartsOptions) (ChartsReport, error) {
	opts = normalizeChartsOptions(opts)
	report := ChartsReport{}
	chartsDir := opts.ChartsDir

	info, err := os.Stat(chartsDir)
	if err != nil || !info.IsDir() {
		report.addFault(fmt.Sprintf("✖ charts : folder not found: %s", chartsDir))
		report.setCount(0)
		return report, nil
	}

	entries, err := os.ReadDir(chartsDir)
	if err != nil {
		return report, err
	}
	var dirs []string
	for _, entry := range entries {
		if entry.IsDir() {
			dirs = append(dirs, filepath.Join(chartsDir, entry.Name()))
		}
	}
	sort.Strings(dirs)
	for _, dir := range dirs {
		chartsCheckDir(dir, opts, &report)
	}
	codeDirs, _ := opts.CodeDirs.([]string)
	chartsCheckReferences(codeDirs, chartsDir, &report)

	if len(report.Faults) == 0 {
		report.Lines = append(report.Lines, fmt.Sprintf("✔ charts : %d charts conformes", report.Charts))
	}
	report.setCount(report.Charts)
	return report, nil
}

// RunCharts runs the charts check and returns its exit code. The first argument
// is either a repository root (string) or a ChartsOptions value.
func RunCharts(first any, out, errOut io.Writer) int {
	opts := ChartsOptions{}
	switch v := first.(type) {
	case string:
		opts.Root = v
	case ChartsOptions:
		opts = v
	}
	opts = normalizeChartsOptions(opts)
	report, err := CheckCharts(opts)
	if err != nil {
		if errOut != nil {
			fmt.Fprintln(errOut, err)
		}
		return 1
	}
	if out != nil {
		for _, line := range report.Lines {
			fmt.Fprintln(out, line)
		}
	}
	if len(report.Faults) > 0 {
		return 1
	}
	return 0
}

// chartsCheckDir checks one folder of charts/.
func chartsCheckDir(dir string, opts ChartsOptions, report *ChartsReport) {
	name := filepath.Base(dir)
	report.Charts++
	if !chartsFolderRe.MatchString(name) {
		report.addFault(fmt.Sprintf("✖ charts/%s : folder name must match devzone-[a-z0-9-]+", name))
	}
	chartPath := filepath.Join(dir, "Chart.yaml")
	if _, err := os.Stat(chartPath); err != nil {
		report.addFault(fmt.Sprintf("✖ charts/%s : Chart.yaml missing", name))
		return
	}
	valuesPath := filepath.Join(dir, "values.yaml")
	if _, err := os.Stat(valuesPath); err != nil {
		report.addFault(fmt.Sprintf("✖ charts/%s : values.yaml missing", name))
	}
	chartsCheckChartYaml(dir, name, report)
	hasDeps := chartsHasDependencies(chartPath)
	if hasDeps {
		chartsCheckWrapper(dir, name, report)
	} else {
		chartsCheckTemplates(dir, name, report)
		chartsCheckValues(dir, name, report)
	}
	chartsCheckHelm(dir, name, opts, report)
}

// chartsHasDependencies reports whether Chart.yaml declares dependencies.
func chartsHasDependencies(chartPath string) bool {
	data, err := os.ReadFile(chartPath)
	if err != nil {
		return false
	}
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, "dependencies:") {
			return true
		}
	}
	return false
}
