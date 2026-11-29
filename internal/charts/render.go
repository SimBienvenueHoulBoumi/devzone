package charts

// The helm template output is a stream of YAML documents separated by a line
// `---`. The subset of YAML read here is regular: two-space indents for mappings,
// a `- ` marker for sequences, plain scalar values, no anchors and no flow JSON.
// Anything else is refused with a fatal error instead of being guessed.

import (
	"bytes"
	"os"
	osexec "os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// repoRoot returns the root of the module that holds the charts.
func repoRoot() string {
	dir, err := os.Getwd()
	if err != nil {
		return "."
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "."
		}
		dir = parent
	}
}

// warmChartFiles reads every regular file of the chart so the go test cache
// records them: the cache follows files opened by the test process, not those
// read by helm. Read errors are ignored because helm reports the real problem.
func warmChartFiles(chartDir string) {
	dir := chartDir
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(repoRoot(), dir)
	}
	_ = filepath.WalkDir(dir, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if entry.Type().IsRegular() {
			_, _ = os.ReadFile(path)
		}
		return nil
	})
}

// renderChart runs helm template for the given chart, release and namespace and
// returns the raw YAML output of the documents. The test skips when helm is not
// installed.
func renderChart(t *testing.T, chartDir, releaseName, namespace string, args ...string) string {
	t.Helper()
	if _, err := osexec.Command("helm", "version").Output(); err != nil {
		t.Skip("helm missing")
	}
	warmChartFiles(chartDir)
	cmdArgs := []string{"template", releaseName, chartDir, "--namespace", namespace}
	cmdArgs = append(cmdArgs, args...)
	cmd := osexec.Command("helm", cmdArgs...)
	cmd.Dir = repoRoot()
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("helm template failed: %v", err)
	}
	return out.String()
}

// Document is one YAML document of a helm template render, with its kind, its
// metadata name and its raw text.
type Document struct {
	Kind string
	Name string
	Text string
}

// Contains reports whether the text of the document contains the substring.
func (d *Document) Contains(sub string) bool {
	return strings.Contains(d.Text, sub)
}

// Line reports whether a line of the document starts with the given prefix.
func (d *Document) Line(prefix string) bool {
	for _, line := range strings.Split(d.Text, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), prefix) {
			return true
		}
	}
	return false
}

// Get resolves a path of nested mapping keys by indentation and returns the
// scalar value at the end of the path, or false when the path is not readable.
func (d *Document) Get(keys ...string) (string, bool) {
	lines := cleanLines(d.Text)
	start, base := 0, 0
	for i, key := range keys {
		end := blockEnd(lines, start, base)
		idx := findKey(lines, start, end, base, key)
		if idx < 0 {
			return "", false
		}
		entryKey, value, ok := cutKey(lines[idx])
		if !ok || entryKey != key {
			return "", false
		}
		if i == len(keys)-1 {
			if value == "" {
				return "", false
			}
			return value, true
		}
		if value != "" {
			return "", false
		}
		child := idx + 1
		if child >= len(lines) || indentOf(lines[child]) <= base {
			return "", false
		}
		base = indentOf(lines[child])
		start = child
	}
	return "", false
}

// Container returns the document of the container with the given name of the
// pod of the document, or nil when the container is absent.
func (d *Document) Container(name string) *Document {
	items, ok := d.sequence("spec", "template", "spec", "containers")
	if !ok {
		return nil
	}
	for _, item := range items {
		if item.Name == name {
			return item
		}
	}
	return nil
}

// Documents splits a multi-document YAML string into one Document per document.
func Documents(yamlOutput string) []*Document {
	var docs []*Document
	for _, part := range strings.Split(yamlOutput, "\n---") {
		text := strings.TrimSpace(part)
		if text == "" {
			continue
		}
		docs = append(docs, &Document{Kind: scalarValue(text, "kind"), Name: metadataName(text), Text: text})
	}
	return docs
}

// findKind returns the first document of the list with the given kind, or nil.
func findKind(docs []*Document, kind string) *Document {
	for _, d := range docs {
		if d.Kind == kind {
			return d
		}
	}
	return nil
}

// countDocuments returns the number of YAML documents of the output.
func countDocuments(yamlOutput string) int {
	return len(Documents(yamlOutput))
}

// countOccurrences returns the number of times the substring appears in text.
func countOccurrences(text, sub string) int {
	return strings.Count(text, sub)
}
