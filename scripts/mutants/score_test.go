package main

import (
	"slices"
	"strings"
	"testing"
)

// fixture is made-up outcomes: a change test of two steps, whose -short
// sample is the owner and alice after step 1 and the owner and bob after
// step 2 at the shipped seed 1, and the owner alone at seed 2.
func fixture() (*baseline, []mutant, map[string]outcome) {
	const test = "TestAgreementUnderChange"
	b := &baseline{
		shipped: 1, seeds: []uint64{1, 2},
		requests: map[place]int{},
		samples: map[sampleKey][][]string{
			{test, "repo", 1}: {{"owner", "alice"}, {"owner", "bob"}},
			{test, "repo", 2}: {{"owner"}, {"owner"}},
		},
	}
	at := func(step int, viewer string, verify bool) map[place]bool {
		return map[place]bool{{test: test, step: step, entity: "repo", viewer: viewer, verify: verify}: true}
	}
	ms := []mutant{
		{id: "base", class: classREST},
		{id: "alice-step-1", class: classREST},
		{id: "bob-step-1", class: classREST},
		{id: "a-later-variant", class: classAdversarial},
		{id: "a-step-check", class: classGraphQL},
		{id: "a-gap-killed", class: classREST, gap: "a gap"},
		{id: "a-gap", class: classProjShared, gap: "a gap"},
		{id: "nothing-kills-it", class: classREST},
	}
	outs := map[string]outcome{
		baselineID:        {},
		"base":            {failed: map[place]bool{{test: "TestBaseWorldAgrees", entity: "repo", viewer: "bob", verify: true}: true}},
		"alice-step-1":    {failed: at(1, "alice", true)},
		"bob-step-1":      {failed: at(1, "bob", true)},
		"a-later-variant": {failed: at(2, "bob", false)},
		"a-step-check":    {alwaysOn: []string{test + "/what_each_change_shows/a_step"}},
		"a-gap-killed":    {failed: at(1, "owner", true)},
	}
	return b, ms, outs
}

// TestGate: which tiers kill each mutant, and the gate's three rules.
func TestGate(t *testing.T) {
	t.Parallel()
	rep, err := score(fixture())
	if err != nil {
		t.Fatal(err)
	}
	want := map[string][4]any{ // exhaustive, verify, check at seed 1, seeds of 2 check kills at
		"base":             {true, true, true, 2},
		"alice-step-1":     {true, true, true, 1},
		"bob-step-1":       {true, true, false, 0},
		"a-later-variant":  {true, false, false, 0},
		"a-step-check":     {true, true, true, 2},
		"a-gap-killed":     {true, true, true, 2},
		"a-gap":            {false, false, false, 0},
		"nothing-kills-it": {false, false, false, 0},
	}
	for _, r := range rep.rows {
		got := [4]any{r.exhaustive, r.verify, r.check, r.checkKills}
		if got != want[r.m.id] {
			t.Errorf("%s: exhaustive, verify, check, check's seeds are %v, want %v", r.m.id, got, want[r.m.id])
		}
	}
	fails := strings.Join(rep.gate(), "\n")
	for _, id := range []string{"bob-step-1", "a-gap-killed", "nothing-kills-it"} {
		if !strings.Contains(fails, id+":") {
			t.Errorf("the gate doesn't fail on %s:\n%s", id, fails)
		}
	}
	if n := len(rep.gate()); n != 3 {
		t.Errorf("the gate fails %d times, want 3:\n%s", n, fails)
	}
	if text := rep.String(); !strings.Contains(text, "Killed of 7 realistic: exhaustive 5, verify 5, check at seed 1 4, check over 2 seeds 3.5 expected") {
		t.Errorf("scores:\n%s", text)
	}
}

// TestGateNeedsAPassingBaseline: scores are meaningless if the unmutated
// twin fails.
func TestGateNeedsAPassingBaseline(t *testing.T) {
	t.Parallel()
	b, ms, outs := fixture()
	outs[baselineID] = outcome{alwaysOn: []string{"TestRateLimitAgrees"}}
	rep, err := score(b, ms, outs)
	if err != nil {
		t.Fatal(err)
	}
	if fails := rep.gate(); len(fails) == 0 || !strings.Contains(fails[0], "unmutated twin") {
		t.Errorf("the gate passes a failing baseline: %v", fails)
	}
}

// TestFailuresOutsideCells: of go test's failures, the leaves that aren't a
// cell, and whether it crashed.
func TestFailuresOutsideCells(t *testing.T) {
	t.Parallel()
	out := `--- FAIL: TestBaseWorldAgrees (1.00s)
    --- FAIL: TestBaseWorldAgrees/repository (0.50s)
        --- FAIL: TestBaseWorldAgrees/repository/cell#07 (0.00s)
            runner_test.go:300: repository as owner ...
        --- FAIL: TestBaseWorldAgrees/repository/verdict (0.00s)
--- FAIL: TestAgreementUnderChange (2.00s)
    --- FAIL: TestAgreementUnderChange/what_each_change_shows (0.00s)
        --- FAIL: TestAgreementUnderChange/what_each_change_shows/a_repository_is_archived (0.00s)
    --- FAIL: TestAgreementUnderChange/repository (0.00s)
        --- FAIL: TestAgreementUnderChange/repository/a_repository_is_archived (0.00s)
            --- FAIL: TestAgreementUnderChange/repository/a_repository_is_archived/cell (0.00s)
FAIL
`
	got, crashed, err := failuresOutsideCells(strings.NewReader(out))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"TestAgreementUnderChange/what_each_change_shows/a_repository_is_archived", "TestBaseWorldAgrees/repository/verdict"}
	if !slices.Equal(got, want) || crashed {
		t.Errorf("got %v (crashed %v), want %v", got, crashed, want)
	}
	if _, crashed, _ := failuresOutsideCells(strings.NewReader("panic: boom\n")); !crashed {
		t.Error("a panic isn't a crash")
	}
}
