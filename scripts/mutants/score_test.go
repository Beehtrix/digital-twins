package main

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/jay-aye-see-kay/digital-twins/internal/github/agreement/cellfile"
)

// fixture is made-up outcomes: a change test of two steps. After step 1
// check runs alice's cell and skips bob's, whose read traces held (the canary
// picks it at no seed but 2); a later variant is verify's alone.
func fixture() (*baseline, []mutant, map[string]outcome) {
	const test = "TestAgreementUnderChange"
	b := &baseline{shipped: 1, seeds: []uint64{1, 2, 3}}
	at := func(step int, viewer string, verify bool) cell {
		c := cell{p: place{test: test, step: step, entity: "repo", viewer: viewer, verify: verify}}
		c.key = cellfile.CellKey(c.p.test, c.p.step, c.p.entity, c.p.viewer, "acme/api")
		return c
	}
	skipped := func(c cell) cell {
		c.skip = true
		return c
	}
	missed := func(c cell) cell {
		c.missed = true
		return c
	}
	bob := skipped(at(1, "bob", true))
	bob.key = canaryAt(func(subject string) string { return cellfile.CellKey(test, 1, "repo", "bob", subject) }, 2)
	ms := []mutant{
		{id: "base", class: classREST},
		{id: "alice-step-1", class: classREST},
		{id: "bob-step-1", class: classREST},
		{id: "alice-missed", class: classREST},
		{id: "a-later-variant", class: classAdversarial},
		{id: "a-step-check", class: classGraphQL},
		{id: "a-gap-killed", class: classREST, gap: "a gap"},
		{id: "a-gap", class: classProjShared, gap: "a gap"},
		{id: "nothing-kills-it", class: classREST},
	}
	outs := map[string]outcome{
		baselineID:        {},
		"base":            {failed: []cell{{p: place{test: "TestBaseWorldAgrees", entity: "repo", viewer: "bob", verify: true}}}},
		"alice-step-1":    {failed: []cell{at(1, "alice", true)}},
		"bob-step-1":      {failed: []cell{bob}},
		"alice-missed":    {failed: []cell{missed(at(1, "alice", true))}},
		"a-later-variant": {failed: []cell{at(2, "bob", false)}},
		"a-step-check":    {alwaysOn: []string{test + "/what_each_change_shows/a_step"}},
		"a-gap-killed":    {failed: []cell{at(1, "owner", true)}},
	}
	return b, ms, outs
}

// canaryAt is the key of the first subject the canary picks at seed only
// of 1 to 3.
func canaryAt(key func(subject string) string, only uint64) string {
	for i := 0; ; i++ {
		k := key(fmt.Sprintf("acme/repo-%d", i))
		if !slices.ContainsFunc([]uint64{1, 2, 3}, func(s uint64) bool { return cellfile.Canary(s, k) != (s == only) }) {
			return k
		}
	}
}

// TestGate: which tiers kill each mutant, and the gate's three rules.
func TestGate(t *testing.T) {
	t.Parallel()
	rep := score(fixture())
	want := map[string][4]any{ // exhaustive, verify, check at seed 1, seeds of 3 check kills at
		"base":             {true, true, true, 3},
		"alice-step-1":     {true, true, true, 3},
		"bob-step-1":       {true, true, false, 1},
		"alice-missed":     {true, true, false, 0},
		"a-later-variant":  {true, false, false, 0},
		"a-step-check":     {true, true, true, 3},
		"a-gap-killed":     {true, true, true, 3},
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
	for _, id := range []string{"bob-step-1", "alice-missed", "a-gap-killed", "nothing-kills-it"} {
		if !strings.Contains(fails, id+":") {
			t.Errorf("the gate doesn't fail on %s:\n%s", id, fails)
		}
	}
	if n := len(rep.gate()); n != 4 {
		t.Errorf("the gate fails %d times, want 4:\n%s", n, fails)
	}
	if text := rep.String(); !strings.Contains(text, "Killed of 8 realistic: exhaustive 6, verify 6, check at seed 1 4, check over 3 seeds 4.3 expected") {
		t.Errorf("scores:\n%s", text)
	}
}

// TestGateNeedsAPassingBaseline: scores are meaningless if the unmutated
// twin fails.
func TestGateNeedsAPassingBaseline(t *testing.T) {
	t.Parallel()
	b, ms, outs := fixture()
	outs[baselineID] = outcome{alwaysOn: []string{"TestRateLimitAgrees"}}
	rep := score(b, ms, outs)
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
