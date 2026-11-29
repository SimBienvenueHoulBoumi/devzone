package versions

import (
	"context"
	"fmt"
	"strings"
)

// ToolsOutdated reports image tools whose upstream version is newer than the
// pinned version in imageDef. It checks tools in ImageTools order and stops at
// the first error, matching the shell script which fails without guessing.
func ToolsOutdated(ctx context.Context, up Upstream, imageDef string) ([]string, error) {
	lines := []string{}
	for _, tool := range ImageTools {
		pinned, err := ToolPinned(imageDef, tool)
		if err != nil {
			return nil, err
		}
		upstream, err := ToolLatest(ctx, up, tool)
		if err != nil {
			return nil, err
		}
		if !Newer(upstream, pinned) {
			continue
		}
		line := fmt.Sprintf("%s %s %s", tool, pinned, upstream)
		if MajorOf(upstream) != MajorOf(pinned) {
			line += " majeure"
		}
		lines = append(lines, line)
	}
	return lines, nil
}

// FormatToolsOutdated renders ToolsOutdated lines as the shell script does:
// one newline-terminated line per outdated tool, or an empty string when
// everything is current.
func FormatToolsOutdated(lines []string) string {
	var out strings.Builder
	for _, line := range lines {
		out.WriteString(line)
		out.WriteByte('\n')
	}
	return out.String()
}
