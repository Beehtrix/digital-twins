package fidelity

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// A Declared divergence is a known way the twin differs from GitHub, with the
// root cause it shares with others and the reason it's accepted for now. A
// divergence one explains still counts against the fidelity score; it just
// isn't a failure. A declaration that explains nothing is stale, and fails
// the replay test, so the list can't outlive what it describes.
type Declared struct {
	Cause  string // the root cause, which groups divergences in the report
	Reason string // why it's accepted, and where it's tracked

	// What it matches. Empty means any. Where and NotImplemented are globs
	// where * is any run of characters.
	Scenario       string
	Steps          []int
	FromStep       int // the first step it applies to, when a cause starts mid-scenario
	Where          string
	Kind           string
	NotImplemented string
}

func (d Declared) matches(v Divergence) bool {
	if d.Scenario != "" && d.Scenario != v.Scenario {
		return false
	}
	if len(d.Steps) > 0 && !slices.Contains(d.Steps, v.Step) {
		return false
	}
	if v.Step < d.FromStep {
		return false
	}
	if d.Kind != "" && d.Kind != v.Kind {
		return false
	}
	if d.Where != "" && !glob(d.Where, v.Where) {
		return false
	}
	if d.NotImplemented != "" && (v.NotImplemented == "" || !glob(d.NotImplemented, v.NotImplemented)) {
		return false
	}
	return true
}

func (d Declared) String() string {
	var parts []string
	for _, kv := range [][2]string{
		{"scenario", d.Scenario}, {"where", d.Where}, {"kind", d.Kind}, {"not implemented", d.NotImplemented},
	} {
		if kv[1] != "" {
			parts = append(parts, kv[0]+"="+kv[1])
		}
	}
	if len(d.Steps) > 0 {
		parts = append(parts, fmt.Sprintf("steps=%v", d.Steps))
	}
	if d.FromStep > 0 {
		parts = append(parts, fmt.Sprintf("from step %d", d.FromStep))
	}
	return d.Cause + " (" + strings.Join(parts, " ") + ")"
}

// glob matches s against a pattern where * is any run of characters and
// everything else is literal.
func glob(pattern, s string) bool {
	parts := strings.Split(pattern, "*")
	for i := range parts {
		parts[i] = regexp.QuoteMeta(parts[i])
	}
	return regexp.MustCompile("^" + strings.Join(parts, ".*") + "$").MatchString(s)
}

// explain fills Cause and Reason from the first declaration that matches each
// divergence, and returns which declarations matched any.
func explain(divs []Divergence, decls []Declared) []bool {
	used := make([]bool, len(decls))
	for i := range divs {
		for j, d := range decls {
			if d.matches(divs[i]) {
				divs[i].Cause, divs[i].Reason = d.Cause, d.Reason
				used[j] = true
				break
			}
		}
	}
	return used
}
