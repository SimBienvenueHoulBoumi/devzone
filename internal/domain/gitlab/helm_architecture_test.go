package gitlab

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strings"
	"testing"
)

// helmRunnerExceptions lists the only production functions outside uninstall.go
// that may still reach the program. Both exist for the uninstallation alone.
var helmRunnerExceptions = map[string]string{
	"helmAdmin":           "the administrator helper is called only by uninstall.go",
	"runnerAncienRetirer": "the old runner release is removed only by uninstall.go",
}

// TestNoHelmRunnerCallsOutsideUninstall forbids any new direct install path:
// production files other than uninstall.go must not launch the program.
func TestNoHelmRunnerCallsOutsideUninstall(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") ||
			strings.HasSuffix(name, "_test.go") || name == "uninstall.go" {
			continue
		}
		file, err := parser.ParseFile(token.NewFileSet(), name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			if reason, excepted := helmRunnerExceptions[fn.Name.Name]; excepted {
				t.Logf("%s allowed: %s", fn.Name.Name, reason)
				continue
			}
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok || !isHelmRunnerCall(call) {
					return true
				}
				t.Errorf("%s: direct install call in %s", name, fn.Name.Name)
				return false
			})
		}
	}
}

// applicationApplyExceptions is intentionally empty: no production file may
// combine a service Application with a direct apply of that Application.
var applicationApplyExceptions = map[string]string{}

// TestApplicationNotAppliedDirectly forbids a direct apply in any production
// file that declares a service Application. Argo CD must apply the file that
// the GitOps repository holds, so the apply word cannot appear beside it.
func TestApplicationNotAppliedDirectly(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		reason, excepted := applicationApplyExceptions[name]
		if excepted {
			t.Logf("%s allowed: %s", name, reason)
			continue
		}
		data, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(data), "kind: Application") && strings.Contains(string(data), `"apply"`) {
			t.Errorf("%s declares an Application and applies it directly", name)
		}
	}
}

// isHelmRunnerCall reports whether a call launches the program through the
// Runner or through the administrator helper kept for the uninstallation.
func isHelmRunnerCall(call *ast.CallExpr) bool {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	if sel.Sel.Name == "helmAdmin" {
		return true
	}
	if sel.Sel.Name != "Run" {
		return false
	}
	for _, arg := range call.Args {
		if lit, ok := arg.(*ast.BasicLit); ok && lit.Value == `"helm"` {
			return true
		}
	}
	return false
}
