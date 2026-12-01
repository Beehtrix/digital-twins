package fidelity

import (
	"path/filepath"
	"strings"
)

// A Scenario is one capture in captures/ and whether it's replayed. One not
// replayed says why, so the report can list it rather than drop it.
type Scenario struct {
	Name    string // short, as the capture scripts name it: "reads", "ties"
	Capture string // the capture's directory under captures/
	Skip    string // why it isn't replayed; empty if it is
}

// Names of the replayed scenarios.
const (
	scReads          = "reads"
	scTies           = "ties"
	scPRBumps        = "pr-bumps"
	scReviewDecision = "review-decision"
	scEdges          = "edges"
	scDiffs          = "diffs"
	scDiffLines      = "diff-lines"
	scLimits         = "limits"
	scIssues         = "issues"
	scScopes         = "scopes"
)

// Scenarios lists every capture, in the order the report shows them.
func Scenarios() []Scenario {
	return []Scenario{
		{Name: scReads, Capture: "20261129T034940Z-reads"},
		{Name: scTies, Capture: "20261129T040123Z-ties"},
		{Name: scPRBumps, Capture: "20261129T034738Z-pr-bumps"},
		{Name: scReviewDecision, Capture: "20261129T035127Z-review-decision"},
		{Name: scEdges, Capture: "20261129T135213Z-edges"},
		{Name: scDiffs, Capture: "20261201T082010Z-diffs"},
		{Name: scDiffLines, Capture: "20261201T082222Z-diff-lines"},
		{Name: scLimits, Capture: "20261201T083900Z-limits"},
		{Name: scIssues, Capture: "20261201T093815Z-issues"},
		{Name: scScopes, Capture: "20261201T131250Z-scopes"},
		{Name: "bump-timing", Capture: "20261129T035539Z-bump-timing",
			Skip: "out of scope: it measures how late GitHub's delayed updatedAt bumps land, which the twin doesn't model (backlog: delayed-updatedat-bumps); its causes are in the lab story"},
		{Name: "page-cap", Capture: "20261129T125854Z-page-cap",
			Skip: "reads cli/cli's tags, which aren't in the lab world or the twin's domains; the page-size cap it shows is replayed by edges"},
	}
}

// CaptureDir is the scenario's capture directory under root.
func (s Scenario) CaptureDir(root string) string { return filepath.Join(root, "captures", s.Capture) }

// RecordingPath is where the scenario's recording lives under root.
func (s Scenario) RecordingPath(root string) string {
	return filepath.Join(root, "recordings", s.Name+".jsonl")
}

// API is "GraphQL" or "REST": which API a step reads.
func API(s Step) string {
	if strings.HasPrefix(s.Request.Path, "/graphql") {
		return "GraphQL"
	}
	return "REST"
}

// Area is a step's area in the report: its API and the capture script's note
// for the cause it follows ("REST · title edited"). A "reads: …" note drops
// its prefix.
func Area(s Step) string {
	cause := strings.TrimPrefix(s.Cause, "reads: ")
	if cause == "" {
		cause = "(no note)"
	}
	return API(s) + " · " + cause
}
