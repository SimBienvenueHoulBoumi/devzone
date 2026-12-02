package argocd

import (
	"fmt"
	"strings"
)

// repoAddress is a normalised Git repository address and the branch a browser
// address pointed at, when it had one.
type repoAddress struct {
	URL    string
	Branch string
}

// normalizeRepoAddress turns what a user pastes into the repository address the
// configuration keeps. A browser address (.../tree/<branch>/... or .../blob/...)
// gives the repository and its branch; an SSH address and an HTTPS address
// without the .git suffix are accepted as they are.
func normalizeRepoAddress(raw string) (repoAddress, error) {
	s := strings.TrimSpace(raw)
	if strings.ContainsAny(s, " \t\r\n") || s == "" {
		return repoAddress{}, fmt.Errorf("address expected: %q", raw)
	}
	if strings.HasPrefix(s, "git@") {
		if !strings.Contains(s, ":") {
			return repoAddress{}, fmt.Errorf("SSH address expected (git@<host>:<owner>/<name>.git): %s", raw)
		}
		return repoAddress{URL: strings.TrimSuffix(s, "/")}, nil
	}
	if !strings.HasPrefix(s, "https://") {
		return repoAddress{}, fmt.Errorf("HTTPS or SSH address expected: %s", raw)
	}
	rest := strings.TrimPrefix(s, "https://")
	parts := strings.Split(strings.TrimSuffix(rest, "/"), "/")
	if len(parts) < 3 || parts[0] == "" || parts[1] == "" || parts[2] == "" {
		return repoAddress{}, fmt.Errorf("repository address expected (https://<host>/<owner>/<name>): %s", raw)
	}
	host, owner, name := parts[0], parts[1], strings.TrimSuffix(parts[2], ".git")
	addr := repoAddress{URL: fmt.Sprintf("https://%s/%s/%s.git", host, owner, name)}
	if len(parts) >= 5 && (parts[3] == "tree" || parts[3] == "blob") {
		addr.Branch = parts[4]
	}
	return addr, nil
}
