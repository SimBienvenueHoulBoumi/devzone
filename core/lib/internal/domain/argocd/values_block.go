package argocd

import "strings"

// ValuesBlock returns the content under the top-level key of a values file,
// dedented by one level, so that it can be the values of a chart on its own.
// It reports false when the key is absent.
func ValuesBlock(values, key string) (string, bool) {
	var out []string
	inside := false
	for _, line := range strings.Split(values, "\n") {
		if strings.HasPrefix(line, key+":") {
			inside = true
			continue
		}
		if inside && line != "" && !strings.HasPrefix(line, " ") && !strings.HasPrefix(line, "#") {
			break
		}
		if inside {
			out = append(out, strings.TrimPrefix(line, "  "))
		}
	}
	if !inside {
		return "", false
	}
	return strings.TrimRight(strings.Join(out, "\n"), "\n") + "\n", true
}
