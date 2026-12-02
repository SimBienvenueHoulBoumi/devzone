package podcmd

import "os"

// devzoneBatsGHScript is the fake gh of devzone.bats: absent, connected without
// the workflow scope, or fully connected according to GH_ETAT.
const devzoneBatsGHScript = `#!/usr/bin/env bash
case "${GH_ETAT:-absent}" in
    absent) echo "You are not logged into any GitHub hosts." >&2; exit 1 ;;
    without) echo "  - Token scopes: 'gist', 'read:org', 'repo'" ;;
    with) echo "  - Token scopes: 'gist', 'read:org', 'repo', 'workflow'" ;;
esac
`

// devzoneBatsExecutable reports whether path is an executable file, as the bats
// "command -v" and "-x" checks did.
func devzoneBatsExecutable(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().Perm()&0o111 != 0
}
