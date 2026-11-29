package versions

import (
	"strings"
	"testing"
)

// commandTicketChecker is an in-memory ticket source that reproduces the two
// filters of versions.sh --existing-ticket: the title prefix and the author.
// It keeps every case offline and independent of the gh process.
type commandTicketChecker struct {
	lines []string
}

// CheckExistingTicket returns the first open ticket of author whose title
// starts with the package name, in the "number\ttitle" form printed by the
// command.
func (c *commandTicketChecker) CheckExistingTicket(pkg, author string) (string, bool) {
	for _, line := range c.lines {
		parts := strings.SplitN(line, "\t", 3)
		if len(parts) != 3 || parts[2] != author {
			continue
		}
		if !strings.HasPrefix(parts[1], pkg+" ") {
			continue
		}
		return parts[0] + "\t" + parts[1], true
	}
	return "", false
}

// TestRunExistingTicketAlias checks that --ticket-existant prints the same
// ticket line as --existing-ticket for the same injected source.
func TestRunExistingTicketAlias(t *testing.T) {
	author := "app/repowarden-devzone"
	checker := &commandTicketChecker{lines: []string{"42\trepowarden 9.9.9 in container\t" + author}}
	out, errOut, code := runCommand(Options{Ticket: checker}, "--existing-ticket", "repowarden", author)
	aliasOut, aliasErr, aliasCode := runCommand(Options{Ticket: checker}, "--ticket-existant", "repowarden", author)
	assertCommandResult(t, out, errOut, code, "42\trepowarden 9.9.9 in container\n", "", 0)
	assertCommandResult(t, aliasOut, aliasErr, aliasCode, out, errOut, code)
}

// TestRunExistingTicketOtherAuthorIgnored checks that a ticket with the wanted
// title opened by another author does not block or feed the command.
func TestRunExistingTicketOtherAuthorIgnored(t *testing.T) {
	checker := &commandTicketChecker{lines: []string{"43\trepowarden 9.9.9 in container\tintruder"}}
	out, errOut, code := runCommand(Options{Ticket: checker},
		"--existing-ticket", "repowarden", "app/repowarden-devzone")
	assertCommandResult(t, out, errOut, code, "", "", 0)
}

// TestRunExistingTicketBotAuthorIgnored checks that the App bot form of the
// author is not accepted as the App author itself.
func TestRunExistingTicketBotAuthorIgnored(t *testing.T) {
	checker := &commandTicketChecker{lines: []string{
		"45\trepowarden 9.9.9 in container\trepowarden-devzone[bot]",
	}}
	out, errOut, code := runCommand(Options{Ticket: checker},
		"--existing-ticket", "repowarden", "app/repowarden-devzone")
	assertCommandResult(t, out, errOut, code, "", "", 0)
}

// TestRunExistingTicketOtherPackageIgnored checks that a title about another
// package is ignored even when its author is the expected one.
func TestRunExistingTicketOtherPackageIgnored(t *testing.T) {
	author := "app/repowarden-devzone"
	checker := &commandTicketChecker{lines: []string{"44\topencode-ai 9.9.9 in container\t" + author}}
	out, errOut, code := runCommand(Options{Ticket: checker}, "--existing-ticket", "repowarden", author)
	assertCommandResult(t, out, errOut, code, "", "", 0)
}

// TestRunExistingTicketExistingTicket checks that the open ticket of the App
// is reported with its number and title, ready to be updated by the workflow.
func TestRunExistingTicketExistingTicket(t *testing.T) {
	author := "app/repowarden-devzone"
	checker := &commandTicketChecker{lines: []string{
		"42\trepowarden 9.9.9 in container\t" + author,
	}}
	out, errOut, code := runCommand(Options{Ticket: checker}, "--existing-ticket", "repowarden", author)
	assertCommandResult(t, out, errOut, code, "42\trepowarden 9.9.9 in container\n", "", 0)
}
