package main

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"strconv"

	"github.com/SimBienvenueHoulBoumi/devzone/internal/versions"
)

func usage() {
	fmt.Fprintln(os.Stderr, "usage: devzone-versions-plan <author> [max]")
	os.Exit(2)
}

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	author := os.Args[1]
	max := 3
	if len(os.Args) >= 3 {
		var err error
		max, err = strconv.Atoi(os.Args[2])
		if err != nil || max < 0 {
			fmt.Fprintf(os.Stderr, "versions-tools-plan: invalid max: %s\n", os.Args[2])
			os.Exit(2)
		}
	}

	// Read from stdin (the output of `versions.sh --tools`)
	reader := bufio.NewReader(os.Stdin)
	var out bytes.Buffer

	err := versions.Plan(reader, &out, author, max, versions.NewDefaultTicketChecker())
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	outBytes := out.Bytes()
	// The Plan function may include a deferred message at the end.
	// Follow the shell script convention: print the deferred message to stderr.
	if bytes.Contains(outBytes, []byte("deferred")) {
		// Find the deferred line and separate it from the plan lines
		lines := bytes.Split(outBytes, []byte("\n"))
		var planLines [][]byte
		var deferredLine []byte
		for _, line := range lines {
			if bytes.Contains(line, []byte("deferred")) {
				deferredLine = line
			} else {
				planLines = append(planLines, line)
			}
		}
		// Rebuild stdout output without the deferred line
		out = *bytes.NewBuffer(bytes.Join(planLines, []byte("\n")))
		// Print deferred message to stderr
		if deferredLine != nil {
			fmt.Fprintln(os.Stderr, string(deferredLine))
		}
	}

	// Write plan lines to stdout
	os.Stdout.Write(out.Bytes())
	os.Exit(0)
}
