package main

import (
	"fmt"
	"io"
	"os"
	"strconv"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/versions"
)

// run reads the arguments, runs the plan and returns the process exit code.
func run(args []string, in io.Reader, out, errOut io.Writer, tc versions.TicketChecker) int {
	if len(args) == 0 || args[0] == "" {
		fmt.Fprintln(errOut, versions.UsageMessage)
		return 2
	}

	max := 3
	if len(args) > 1 {
		value, err := strconv.Atoi(args[1])
		if err != nil || value < 0 {
			fmt.Fprintf(errOut, "versions-tools-plan: invalid max: %s\n", args[1])
			return 2
		}
		max = value
	}

	if err := versions.Plan(in, out, errOut, args[0], max, tc); err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	}
	return 0
}

// main connects the process streams to run and exits with its return code.
func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr, versions.NewDefaultTicketChecker()))
}
