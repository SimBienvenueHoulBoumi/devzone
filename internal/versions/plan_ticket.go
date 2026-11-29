package versions

import (
	"os/exec"
	"strings"
)

// defaultTicketChecker asks gh for the open tickets of the given author and tool.
// It reproduces the filtering performed by versions.sh --existing-ticket.
type defaultTicketChecker struct{}

// NewDefaultTicketChecker returns a TicketChecker that queries gh.
func NewDefaultTicketChecker() TicketChecker {
	return &defaultTicketChecker{}
}

// CheckExistingTicket returns "number\ttitle" of the first open ticket by author
// whose title starts with "tool ", or ("", false) when none is found.
func (d *defaultTicketChecker) CheckExistingTicket(tool, author string) (string, bool) {
	cmd := exec.Command("gh", "issue", "list", "--state", "open", "--limit", "200",
		"--json", "number,title,author",
		"--jq", `.[] | "\(.number)\t\(.title)\t\(.author.login)"`)
	out, err := cmd.Output()
	if err != nil {
		return "", false
	}
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimRight(line, "\r")
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "\t", 3)
		if len(parts) < 3 {
			continue
		}
		number, title, ticketAuthor := parts[0], parts[1], parts[2]
		if ticketAuthor != author {
			continue
		}
		if !strings.HasPrefix(title, tool+" ") {
			continue
		}
		return number + "\t" + title, true
	}
	return "", false
}
