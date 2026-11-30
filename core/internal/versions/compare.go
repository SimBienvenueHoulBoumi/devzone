// Package versions ports the pinned-version helpers of the CI scripts to Go.
// It performs no network access and starts no external command.
package versions

import (
	"strconv"
	"strings"
)

// comparedComponents is the number of numeric components the shell comparison
// looks at; later components never take part in the decision.
const comparedComponents = 4

// Newer reports whether a is strictly newer than b, using the same numeric
// prefix comparison as the CI scripts. A leading v or a suffix on a component
// leaves no leading digits, or truncates them, exactly as the shell did.
func Newer(a, b string) bool {
	left := strings.Split(a, ".")
	right := strings.Split(b, ".")
	for i := 0; i < comparedComponents; i++ {
		x, xOK := component(left, i)
		y, yOK := component(right, i)
		if !xOK || !yOK {
			continue
		}
		if x > y {
			return true
		}
		if x < y {
			return false
		}
	}
	return false
}

// component returns the leading decimal digits of one part of a version. A
// missing or non-numeric part reads as zero, and a number outside the signed
// integer range is not comparable, as in the shell integer test.
func component(parts []string, index int) (int64, bool) {
	if index >= len(parts) {
		return 0, true
	}
	digits := leadingDigits(parts[index])
	if digits == "" {
		return 0, true
	}
	value, err := strconv.ParseInt(digits, 10, 64)
	return value, err == nil
}

// leadingDigits returns the longest prefix made only of ASCII digits.
func leadingDigits(part string) string {
	for i := 0; i < len(part); i++ {
		if part[i] < '0' || part[i] > '9' {
			return part[:i]
		}
	}
	return part
}

// Highest returns the first version of list that no later entry beats, or an
// empty string when the list has no non-empty entry. This keeps the tie rule
// of the shell loop, which only replaces its best on a strictly newer value.
func Highest(list []string) string {
	best := ""
	for _, version := range list {
		if version == "" {
			continue
		}
		if best == "" || Newer(version, best) {
			best = version
		}
	}
	return best
}

// MajorOf returns the major version of v: one leading v is removed, then
// everything from the first dot onwards. Bash echo consumes option-like
// arguments, so the same leading options are removed from the result.
func MajorOf(v string) string {
	major := strings.TrimPrefix(v, "v")
	if dot := strings.IndexByte(major, '.'); dot >= 0 {
		major = major[:dot]
	}
	return echoArgument(major)
}

// echoArgument mirrors the option handling of bash echo for a single word;
// words mixing options and text are printed unchanged by echo.
func echoArgument(word string) string {
	if !strings.HasPrefix(word, "-") || len(word) == 1 {
		return word
	}
	for i := 1; i < len(word); i++ {
		switch word[i] {
		case 'n', 'e', 'E':
		default:
			return word
		}
	}
	return ""
}
