package versions

import (
	"context"
	"fmt"
)

// runListOutdated prints one line per pinned package behind its latest version.
func runListOutdated(opts Options) int {
	lines, err := Outdated(context.Background(), opts.Npm, opts.VersionsEnv, opts.Devzone)
	if err != nil {
		fmt.Fprintln(opts.ErrOut, err)
		return 1
	}
	for _, line := range lines {
		fmt.Fprintln(opts.Out, line)
	}
	return 0
}

// runInstalledOutdated prints one line per pinned package installed behind its
// pin.
func runInstalledOutdated(opts Options) int {
	lines, err := OutdatedInstalled(context.Background(), opts.Npm, opts.VersionsEnv, opts.Devzone)
	if err != nil {
		fmt.Fprintln(opts.ErrOut, err)
		return 1
	}
	for _, line := range lines {
		fmt.Fprintln(opts.Out, line)
	}
	return 0
}

// runToolsOutdated prints one line per image tool behind its upstream release.
func runToolsOutdated(opts Options) int {
	lines, err := ToolsOutdated(context.Background(), opts.Upstream, opts.ImageDef)
	if err != nil {
		fmt.Fprintln(opts.ErrOut, err)
		return 1
	}
	fmt.Fprint(opts.Out, FormatToolsOutdated(lines))
	return 0
}

// runApply dispatches the package and the image tool rewrite of --apply.
func runApply(opts Options, args []string) int {
	rest := args[1:]
	if len(rest) > 0 && ToolKnown(rest[0]) {
		if len(rest) > 3 {
			return usage(opts)
		}
		version := ""
		option := ""
		if len(rest) > 1 {
			version = rest[1]
		}
		if len(rest) > 2 {
			option = rest[2]
		}
		return applyTool(opts, rest[0], version, option)
	}
	if len(rest) != 2 {
		return usage(opts)
	}
	return applyPackage(opts, rest[0], rest[1])
}

// applyTool rewrites the pinned version of an image tool and returns the exit
// code of the process. The version guard runs before the option guard, as in
// the script, so an invalid version wins over an unknown option.
func applyTool(opts Options, tool, version, option string) int {
	if !validVersion(version) {
		return invalidVersion(opts, version)
	}
	if option != "" && option != "--major" {
		fmt.Fprintln(opts.ErrOut, ApplyToolUsage)
		return 2
	}
	if err := ApplyTool(context.Background(), opts.Upstream, opts.Hasher, opts.ImageDef, tool, version, option == "--major"); err != nil {
		fmt.Fprintln(opts.ErrOut, err)
		return 1
	}
	return 0
}

// applyPackage rewrites the pinned version of a package and returns the exit
// code of the process.
func applyPackage(opts Options, pkg, version string) int {
	if !validVersion(version) {
		return invalidVersion(opts, version)
	}
	file := opts.Devzone
	if pkg == "repowarden" {
		file = opts.VersionsEnv
	}
	if err := ApplyPinned(file, pkg, version); err != nil {
		fmt.Fprintln(opts.ErrOut, err)
		return 1
	}
	return 0
}

// invalidVersion prints the version refusal and returns the failure code.
func invalidVersion(opts Options, version string) int {
	name := version
	if name == "" {
		name = "(none)"
	}
	fmt.Fprintf(opts.ErrOut, "versions: invalid version: %s\n", name)
	return 1
}

// runExistingTicket prints the ticket of the author for a package, if any.
func runExistingTicket(opts Options, args []string) int {
	rest := args[1:]
	if len(rest) != 2 {
		return usage(opts)
	}
	ticket, found := opts.Ticket.CheckExistingTicket(rest[0], rest[1])
	if !found || ticket == "" {
		return 0
	}
	fmt.Fprintf(opts.Out, "%s\n", ticket)
	return 0
}
