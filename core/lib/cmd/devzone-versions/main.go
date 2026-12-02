package main

import (
	"fmt"
	"io"
	"os"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/versions"
)

// run reads the arguments, runs the versions command and returns its code.
func run(args []string, out, errOut io.Writer, opts versions.Options) int {
	opts.Out = out
	opts.ErrOut = errOut
	return versions.Run(opts, args)
}

// defaultOptions discovers the pinned files from the repository around the
// caller and injects the production sources. Discovery replaces the script's
// relative paths, so no path depends on a fixed folder of the pod.
func defaultOptions() (versions.Options, bool) {
	cwd, err := os.Getwd()
	if err != nil {
		return versions.Options{}, false
	}
	config, ok := versions.DiscoverConfig(cwd)
	if !ok {
		return versions.Options{}, false
	}
	return versions.Options{
		VersionsEnv: config.VersionsEnv,
		Devzone:     config.Devzone,
		ImageDef:    config.ImageDef,
		Npm:         versions.NpmExec{},
		Upstream:    versions.HTTPUpstream{},
		Hasher:      versions.HTTPHasher{},
		Ticket:      versions.NewDefaultTicketChecker(),
	}, true
}

// main connects the process streams to run and exits with its return code.
func main() {
	opts, ok := defaultOptions()
	if !ok {
		fmt.Fprintln(os.Stderr, "versions: pinned files not found")
		os.Exit(1)
	}
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr, opts))
}
