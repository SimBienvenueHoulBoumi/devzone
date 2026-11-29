package versions

import "testing"

// TestNewer follows the cases of the versions and tools bats files, then the
// boundary forms accepted by the shell comparison: equality, numeric order on
// one component, suffixes, empty inputs and components it cannot compare.
func TestNewer(t *testing.T) {
	cases := []struct {
		name string
		a    string
		b    string
		want bool
	}{
		{"bats repowarden equal", "4.12.0", "4.12.0", false},
		{"bats repowarden outdated", "4.13.0", "4.12.0", true},
		{"bats repowarden older", "4.11.0", "4.12.0", false},
		{"bats installed downgrade", "4.9.2", "4.12.0", false},
		{"bats scoped AI outdated", "2.2.0", "2.1.286", true},
		{"bats unscoped AI outdated", "1.19.0", "1.18.34", true},
		{"bats Go minor", "1.28.0", "1.27.4", true},
		{"bats k9s minor", "0.52.0", "0.51.0", true},
		{"bats actionlint major", "2.0.0", "1.7.12", true},
		{"bats kind minor", "0.34.0", "0.33.0", true},
		{"nine against nine", "1.9.0", "1.9.0", false},
		{"ten against nine", "1.10.0", "1.9.0", true},
		{"nine against ten", "1.9.0", "1.10.0", false},
		{"two against three components", "1.2", "1.2.0", false},
		{"leading v first", "v1.20", "1.19", false},
		{"leading v second", "1.19", "v1.20", true},
		{"release candidate suffix", "1.2.3-rc1", "1.2.3", false},
		{"build metadata suffix with a dot", "1.2.3+build.4", "1.2.3", true},
		{"suffix on a component", "1.2rc1", "1.2", false},
		{"suffix then newer patch", "1.2.3rc1", "1.2.2", true},
		{"empty left", "", "0.0.1", false},
		{"empty right", "0.0.1", "", true},
		{"both empty", "", "", false},
		{"non-numeric left", "abc", "0.0", false},
		{"non-numeric right", "1.0", "abc", true},
		{"fourth component", "1.2.3.4", "1.2.3", true},
		{"fifth component ignored", "1.2.3.4.5", "1.2.3.4", false},
		{"empty middle component", "1..2", "1.0.2", false},
		{"leading dot", ".1", "0.1", false},
		{"leading zeros", "01.2", "1.2", false},
		{"fourth component ten", "1.2.3.10", "1.2.3.9", true},
		{"missing patch equal", "1.2.0", "1.2", false},
		{"missing patch older", "1.2.1", "1.2", true},
		{"major ten", "2.0.0", "10.0.0", false},
		{"out of range left", "999999999999999999999.0", "1.0", false},
		{"out of range right", "1.0", "999999999999999999999.0", false},
		{"out of range then lower patch", "999999999999999999999.1", "1.2", false},
		{"out of range then higher patch", "999999999999999999999.3", "1.2", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Newer(tc.a, tc.b); got != tc.want {
				t.Errorf("Newer(%q, %q) = %v, want %v", tc.a, tc.b, got, tc.want)
			}
		})
	}
}

// TestHighest checks the first-wins tie rule of the shell loop, its skipping
// of blank lines and the versions seen in the go.dev index.
func TestHighest(t *testing.T) {
	cases := []struct {
		name string
		list []string
		want string
	}{
		{"no entry", nil, ""},
		{"blank entries", []string{"", ""}, ""},
		{"ascending", []string{"1.0", "1.2", "1.10"}, "1.10"},
		{"nine after ten", []string{"1.10", "1.9"}, "1.10"},
		{"non-numeric first", []string{"abc", "1.0"}, "1.0"},
		{"equal components", []string{"1.2", "1.2.0"}, "1.2"},
		{"four components", []string{"1.2.3.4", "1.2.3.5"}, "1.2.3.5"},
		{"ten beats nine", []string{"1.9.0", "1.10.0"}, "1.10.0"},
		{"plain number beats v prefix", []string{"v1.20", "1.19"}, "1.19"},
		{"suffix wins a tie", []string{"1.28rc1", "1.28.0"}, "1.28rc1"},
		{"go index versions", []string{"1.27.4", "1.28.0", "1.28rc1"}, "1.28.0"},
		{"blank between entries", []string{"1.27.4", "", "1.28.0"}, "1.28.0"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Highest(tc.list); got != tc.want {
				t.Errorf("Highest(%q) = %q, want %q", tc.list, got, tc.want)
			}
		})
	}
}

// TestMajorOf checks the first numeric component extracted by major_of, its
// single v prefix and the echo option handling of the shell implementation.
func TestMajorOf(t *testing.T) {
	cases := []struct {
		version string
		want    string
	}{
		{"v1.27.4", "1"},
		{"1.27", "1"},
		{"v2", "2"},
		{"", ""},
		{"vv3.1", "v3"},
		{"go1.28", "go1"},
		{"v.1", ""},
		{"0.51.0", "0"},
		{"v1.2.3-rc1", "1"},
		{"-n.1", ""},
		{"-ne.1", ""},
		{"-nfoo.1", "-nfoo"},
	}
	for _, tc := range cases {
		t.Run(tc.version, func(t *testing.T) {
			if got := MajorOf(tc.version); got != tc.want {
				t.Errorf("MajorOf(%q) = %q, want %q", tc.version, got, tc.want)
			}
		})
	}
}
