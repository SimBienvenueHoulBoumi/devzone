package command

import "testing"

// TestGoParityVersion ports the bats case comparing "--version" between the
// bash entry point and the Go binary, and checks the Go status is zero.
func TestGoParityVersion(t *testing.T) {
	f := newParityFixture(t)
	f.parite("--version")
	requireCode(t, f.runGo("--version"), 0)
}

// TestGoParityVersionShort ports the bats case comparing "-v" between the bash
// entry point and the Go binary.
func TestGoParityVersionShort(t *testing.T) {
	f := newParityFixture(t)
	f.parite("-v")
}

// TestGoParityHelp ports the bats case comparing "help" between the bash entry
// point and the Go binary, and checks the Go status is zero.
func TestGoParityHelp(t *testing.T) {
	f := newParityFixture(t)
	f.parite("help")
	requireCode(t, f.runGo("help"), 0)
}

// TestGoParityHelpShort ports the bats case comparing "-h" between the bash
// entry point and the Go binary.
func TestGoParityHelpShort(t *testing.T) {
	f := newParityFixture(t)
	f.parite("-h")
}

// TestGoParityHelpLong ports the bats case comparing "--help" between the bash
// entry point and the Go binary.
func TestGoParityHelpLong(t *testing.T) {
	f := newParityFixture(t)
	f.parite("--help")
}

// TestGoParityNoArgument ports the bats case where no argument shows the help in
// both the bash entry point and the Go binary.
func TestGoParityNoArgument(t *testing.T) {
	f := newParityFixture(t)
	f.parite()
}

// TestGoParityHelpWithArgument ports the bats case where a word after help is
// ignored, with the same output and status in both programs.
func TestGoParityHelpWithArgument(t *testing.T) {
	f := newParityFixture(t)
	f.parite("help", "extra")
}

// TestGoParityRenamedOption ports the bats case where an option after
// --version is refused, with the same message and status in both programs.
func TestGoParityRenamedOption(t *testing.T) {
	f := newParityFixture(t)
	f.parite("--version", "--oui")
}
