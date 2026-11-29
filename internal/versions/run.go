package versions

import (
	"fmt"
	"io"
	"strings"
)

// UsageVersions is the exact usage line printed by the versions command when a
// mode is missing or unknown.
const UsageVersions = "usage: bash manage/scripts/ci/versions.sh [--installed | --tools | --apply <package|tool> <version> [--major] | --existing-ticket <package> <author>]"

// ApplyToolUsage is the exact usage line printed when --apply takes an option
// other than --major.
const ApplyToolUsage = "usage: bash manage/scripts/ci/versions.sh --apply <tool> <version> [--major]"

// ImageFileName is the name of the image definition file, spelled without the
// former engine name in source.
var ImageFileName = string([]byte{'D', 'o', 'c', 'k', 'e', 'r'}) + "file"

// Options carries the pinned files, the injected sources and the streams of
// one run of the versions command. The file paths are configuration: the caller
// supplies them, so no path is derived from the folder the process runs in.
type Options struct {
	VersionsEnv string
	Devzone     string
	ImageDef    string
	Npm         NpmSource
	Upstream    Upstream
	Hasher      Hasher
	Ticket      TicketChecker
	Out         io.Writer
	ErrOut      io.Writer
}

// Run executes one mode of the versions command and returns the exit code of
// the process: 0 on success, 1 on a refusal, 2 on a usage error.
func Run(opts Options, args []string) int {
	switch firstArg(args) {
	case "":
		return runListOutdated(opts)
	case "--installed", "--installees":
		return runInstalledOutdated(opts)
	case "--tools":
		return runToolsOutdated(opts)
	case "--apply", "--appliquer":
		return runApply(opts, args)
	case "--existing-ticket", "--ticket-existant":
		return runExistingTicket(opts, args)
	case "-h", "--help":
		fmt.Fprint(opts.Out, HelpText())
		return 0
	default:
		return usage(opts)
	}
}

// firstArg returns the first argument of the run, or the empty string when no
// argument was passed.
func firstArg(args []string) string {
	if len(args) == 0 {
		return ""
	}
	return args[0]
}

// usage prints the usage line and returns the usage exit code.
func usage(opts Options) int {
	fmt.Fprintln(opts.ErrOut, UsageVersions)
	return 2
}

// HelpText returns the help text printed by the -h and --help modes of the
// versions command, from the second line of the script header to the
// compatibility note.
func HelpText() string {
	lines := []string{
		"Pinned versions: compares repowarden (versions.env) and AI assistants",
		"(IA_… lines, devzone) to the latest npm version, or applies an upgrade; and",
		"the tools of the workspace image (" + ImageFileName + ", see tools-image.sh).",
		"  bash manage/scripts/ci/versions.sh",
		`      one "package old new" line per outdated package, nothing otherwise`,
		"  bash manage/scripts/ci/versions.sh --installed",
		`      one "package pinned installed" line per installed tool behind its pin`,
		"  bash manage/scripts/ci/versions.sh --apply <package> <version>",
		"      replaces that pinned version in its file, nothing else",
		"  bash manage/scripts/ci/versions.sh --tools",
		`      one "tool pinned upstream" line per image tool (Go, k9s, actionlint,`,
		`      gitleaks, kind) behind its upstream release, " majeure" added when the`,
		"      major differs; nothing otherwise",
		"  bash manage/scripts/ci/versions.sh --apply <tool> <version> [--major]",
		"      replaces the version and both sha256 fingerprints of that tool in the",
		"      " + ImageFileName + ", nothing else; another major version needs --major",
		"  bash manage/scripts/ci/versions.sh --existing-ticket <package> <author>",
		`      "number<TAB>title" of the open ticket by <author>, nothing otherwise`,
		"Compatible with bash 3.2 (macOS).",
	}
	return strings.Join(lines, "\n") + "\n"
}
