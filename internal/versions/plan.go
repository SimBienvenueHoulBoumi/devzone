package versions

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

// UsageMessage is the exact usage line printed by the shell plan.
const UsageMessage = "usage: versions.sh --tools | bash versions-tools-plan.sh <author> [max]"

// ToolInfo represents one line of input from `versions.sh --tools`:
//
//	tool pinned upstream rest
//
// where rest is empty or "majeure".
type ToolInfo struct {
	Tool     string
	Pinned   string
	Upstream string
	Rest     string
}

// PlanLine represents one output line from the plan,
// tab-separated: kind, tool, pinned, upstream, title, notes, ticket.
type PlanLine struct {
	Kind     string
	Tool     string
	Pinned   string
	Upstream string
	Title    string
	Notes    string
	Ticket   string
}

// PlanOptions configures the plan behavior.
type PlanOptions struct {
	Author   string
	Max      int
	Ticker   TicketChecker
	ToolName string // for error messages
}

// TicketChecker knows whether the App already has an open ticket for a given tool
// and author. Tests inject a fake implementation; the production default calls
// gh through defaultTicketChecker.
type TicketChecker interface {
	CheckExistingTicket(tool, author string) (string, bool)
}

// Plan runs the plan of the image tools to bump, reproducing the behaviour of
// manage/scripts/ci/versions-tools-plan.sh. It reads tool descriptions from r,
// writes one TAB-separated line per tool to out as soon as it is known, and
// writes the deferred message to errOut after the loop. Streaming the lines
// keeps earlier output when a later line fails, as in the shell script.
func Plan(r io.Reader, out, errOut io.Writer, author string, max int, tc TicketChecker) error {
	if author == "" {
		return errors.New(UsageMessage)
	}
	if max < 0 {
		return fmt.Errorf("versions-tools-plan: invalid max: %d", max)
	}
	if tc == nil {
		tc = NewDefaultTicketChecker()
	}

	count := 0
	deferred := ""

	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := scanner.Text()
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}

		tool := fields[0]
		pinned := ""
		if len(fields) > 1 {
			pinned = fields[1]
		}
		upstream := ""
		if len(fields) > 2 {
			upstream = fields[2]
		}
		rest := ""
		if len(fields) > 3 {
			rest = strings.Join(fields[3:], " ")
		}

		if upstream == "" {
			return fmt.Errorf("versions-tools-plan: invalid line: %s %s", tool, pinned)
		}

		var kind string
		switch rest {
		case "":
			kind = "plan"
		case "majeure":
			kind = "majeure"
		default:
			return fmt.Errorf("versions-tools-plan: invalid line: %s %s %s %s", tool, pinned, upstream, rest)
		}

		if !ToolKnown(tool) {
			return fmt.Errorf("versions-tools-plan: unknown tool: %s", tool)
		}

		title := fmt.Sprintf("%s %s → %s in the image", tool, pinned, upstream)
		notes := notesOf(tool, upstream)

		if kind == "majeure" {
			emitPlanLine(out, "majeure", tool, pinned, upstream, title, notes)
			continue
		}

		existing, found := tc.CheckExistingTicket(tool, author)
		if found && existing != "" {
			var existingTitle string
			parts := strings.SplitN(existing, "\t", 3)
			if len(parts) >= 2 {
				existingTitle = parts[1]
			}
			if existingTitle != title {
				ticketNum := existing
				if idx := strings.Index(existing, "\t"); idx >= 0 {
					ticketNum = existing[:idx]
				}
				emitPlanLine(out, "existant", tool, pinned, upstream, title, notes, ticketNum)
			}
			continue
		}

		if count >= max {
			deferred += " " + tool
			continue
		}
		count++
		emitPlanLine(out, "plan", tool, pinned, upstream, title, notes)
	}

	if err := scanner.Err(); err != nil {
		return err
	}

	if deferred != "" {
		fmt.Fprintf(errOut, "versions-tools-plan: deferred to the next run (at most %d per run):%s\n", max, deferred)
	}

	return nil
}

// PlanFromStdin is a convenience that reads from os.Stdin, uses os.Stdout for
// plan output, and delegates to Plan with the given author and max.
func PlanFromStdin(author string, max int, tc TicketChecker) error {
	return Plan(os.Stdin, os.Stdout, os.Stderr, author, max, tc)
}

// notesOf returns the release-notes URL for the given tool and upstream version.
func notesOf(tool, upstream string) string {
	switch tool {
	case "go":
		return fmt.Sprintf("https://go.dev/doc/devel/release#go%s", upstream)
	case "k9s":
		return fmt.Sprintf("https://github.com/derailed/k9s/releases/tag/v%s", upstream)
	case "actionlint":
		return fmt.Sprintf("https://github.com/rhysd/actionlint/releases/tag/v%s", upstream)
	case "gitleaks":
		return fmt.Sprintf("https://github.com/gitleaks/gitleaks/releases/tag/v%s", upstream)
	case "kind":
		return fmt.Sprintf("https://github.com/kubernetes-sigs/kind/releases/tag/v%s", upstream)
	}
	return ""
}

// emitPlanLine writes a TAB-separated plan line.
func emitPlanLine(w io.Writer, kind, tool, pinned, upstream, title, notes string, ticket ...string) {
	tkt := "-"
	if len(ticket) > 0 && ticket[0] != "" {
		tkt = ticket[0]
	}
	fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\t%s\n", kind, tool, pinned, upstream, title, notes, tkt)
}

// splitPlanLine emulates bash 'read -r tool pinned upstream rest' splitting.
func splitPlanLine(line string) []string {
	line = strings.TrimSpace(line)
	if line == "" {
		return nil
	}
	words := strings.Fields(line)
	if len(words) < 3 {
		return words
	}
	result := make([]string, 0, 4)
	result = append(result, words[0], words[1], words[2])
	if len(words) > 3 {
		result = append(result, strings.Join(words[3:], " "))
	}
	return result
}
