package command

import (
	"fmt"
	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/config"
	"io"
	"os"
	"path/filepath"
)

// listDevzoneFiles returns the state files of the folder that exist. src/
// is never in the list.
func listDevzoneFiles(root string) []string {
	var out []string
	for _, path := range []string{config.Log(root), config.State(root), config.Modules(root)} {
		if _, err := os.Stat(path); err == nil {
			out = append(out, path)
		}
	}
	return out
}

// removeStateFiles removes the given state files. It returns 1 when one could
// not be removed; the others are still removed.
func removeStateFiles(files []string, out, errOut io.Writer) int {
	status := 0
	for _, f := range files {
		if err := os.RemoveAll(f); err != nil {
			fmt.Fprintf(errOut, "✖ file %s: %v\n", filepath.Base(f), err)
			status = 1
			continue
		}
		fmt.Fprintf(out, "✔ file removed: %s\n", filepath.Base(f))
	}
	return status
}
