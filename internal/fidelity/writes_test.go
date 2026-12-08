package fidelity

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog"
	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog/prdomain"
	"github.com/jay-aye-see-kay/digital-twins/internal/fidelity/lab"
)

// lockEffects is the test-only operation card 053's mechanism is shown with:
// locking and unlocking a conversation. Nothing depends on a lock, so the lab
// can leave it out without breaking another act.
var lockEffects = map[string][]eventlog.Type{ //nolint:gochecknoglobals // a test table, never changed
	"issues/lock":   {prdomain.TypeIssueLocked},
	"issues/unlock": {prdomain.TypeIssueUnlocked},
}

var lockPath = regexp.MustCompile(`^/repos/([^/]+/[^/]+)/issues/(\d+)/lock$`)

// lockStub stands in for the twin implementing issues/lock and issues/unlock:
// it answers the two as a handler would, appending the event the lab tells,
// through the control plane's append (the one append function), as the
// caller. It answers 204 on success and the append's refusal otherwise.
func lockStub(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		m := lockPath.FindStringSubmatch(r.URL.Path)
		if m == nil || (r.Method != http.MethodPut && r.Method != http.MethodDelete) {
			next.ServeHTTP(w, r)
			return
		}
		actor := strings.TrimPrefix(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "), "fake-token-")
		number, _ := strconv.Atoi(m[2])
		var in struct {
			Reason prdomain.LockReason `json:"lock_reason"`
		}
		_ = json.NewDecoder(r.Body).Decode(&in)
		typ, payload := prdomain.TypeIssueUnlocked, any(prdomain.IssueUnlocked{Repo: m[1], Number: number})
		if r.Method == http.MethodPut {
			typ, payload = prdomain.TypeIssueLocked, prdomain.IssueLocked{Repo: m[1], Number: number, Reason: in.Reason}
		}
		body, err := json.Marshal(map[string]any{"actor": actor, "type": typ, "payload": payload})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		req := httptest.NewRequestWithContext(r.Context(), http.MethodPost, "/_twin/events", strings.NewReader(string(body)))
		rec := httptest.NewRecorder()
		next.ServeHTTP(rec, req)
		if rec.Code < 300 {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		w.WriteHeader(rec.Code)
		_, _ = w.Write(rec.Body.Bytes())
	})
}

// replayWith replays pr-bumps against a lab that leaves out what claims
// covers, with the twin wrapped by wrap (a stub's operations).
func replayWith(claims map[string][]eventlog.Type, wrap func(http.Handler) http.Handler) ([]StepResult, error) {
	plan, err := lab.NewPlan()
	if err != nil {
		return nil, fmt.Errorf("plan: %w", err)
	}
	f, err := os.Open(Scenario{Name: scPRBumps}.RecordingPath(root))
	if err != nil {
		return nil, fmt.Errorf("recording: %w", err)
	}
	defer func() { _ = f.Close() }()
	rec, err := ReadRecording(f)
	if err != nil {
		return nil, err
	}
	rec.Header.Recording = scPRBumps
	seed, left := plan.Without(scPRBumps, claimed(claims))
	world := World{
		Seed: seed, Tokens: lab.Personas(), Wrap: wrap, Feed: left,
		Implements: func(op string) bool { _, ok := claims[op]; return ok },
	}
	return Replay(context.Background(), rec, world, Area)
}

func mustReplay(t *testing.T, claims map[string][]eventlog.Type, wrap func(http.Handler) http.Handler) []StepResult {
	t.Helper()
	out, err := replayWith(claims, wrap)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// readDivergences is where the twin differs from GitHub on the read steps:
// the state the lab and the twin's writes made, as the reads see it.
func readDivergences(results []StepResult) []string {
	var out []string
	for _, r := range results {
		if r.Step.Kind != KindRead {
			continue
		}
		for _, d := range r.Divergences {
			out = append(out, fmt.Sprintf("%d %s %s", r.Step.N, d.Where, d.Kind))
		}
	}
	return out
}

func step(results []StepResult, n int) StepResult {
	for _, r := range results {
		if r.Step.N == n {
			return r
		}
	}
	return StepResult{}
}

// lockSteps are pr-bumps' lock (PUT) and unlock (DELETE).
var lockSteps = []int{133, 141} //nolint:gochecknoglobals // a test table, never changed

// TestWriteMovesToReplay shows card 053's mechanism with a test-only stub for
// two operations: implementing one (its line in the effects table) moves its
// steps from the lab to the replay with no other change, and the reads see
// the same world. Telling it in both places, or in neither, fails loudly.
func TestWriteMovesToReplay(t *testing.T) {
	if testing.Short() {
		t.Skip("replays a recording four times")
	}
	// Not implemented: the lab tells the locks, the twin answers 501, and the
	// 501 explains the step.
	base := mustReplay(t, nil, nil)
	for _, n := range lockSteps {
		r := step(base, n)
		if r.Step.Kind != KindWrite || len(r.Divergences) == 0 {
			t.Fatalf("step %d: kind %q, %d divergences; want a write the twin diverges on", n, r.Step.Kind, len(r.Divergences))
		}
		for _, d := range r.Divergences {
			if d.NotImplemented == "" {
				t.Errorf("step %d: %s is not explained by a 501", n, d)
			}
		}
	}
	want := readDivergences(base)

	// Implemented: the lab leaves the locks out, the replay sends them, and
	// the twin answers as GitHub did, so the reads see the same world.
	moved := mustReplay(t, lockEffects, lockStub)
	for _, n := range lockSteps {
		for _, d := range step(moved, n).Divergences {
			if d.Where == "status" || d.NotImplemented != "" {
				t.Errorf("step %d, implemented: %s", n, d)
			}
		}
	}
	if got := readDivergences(moved); !slices.Equal(got, want) {
		t.Errorf("reads after moving the locks to the replay differ:\nonly before: %v\nonly after: %v", minus(want, got), minus(got, want))
	}

	// Both: the lab still tells the locks (the effects table says nothing),
	// and the replay sends them: the twin refuses the second lock, so the
	// step diverges on its status, and nothing explains that.
	both := mustReplay(t, nil, lockStub)
	if r := step(both, 133); !slices.ContainsFunc(r.Divergences, func(d Divergence) bool { return d.Where == "status" && d.NotImplemented == "" }) {
		t.Errorf("a lock told and sent: step 133 has %v; want an unexplained status divergence (the twin's refusal)", r.Divergences)
	}

	// Neither: the table says the twin makes the locks, so the lab leaves
	// them out, and the twin answers "not implemented": the replay fails
	// naming the operation.
	if _, err := replayWith(lockEffects, nil); !errors.Is(err, ErrReplay) || !strings.Contains(err.Error(), "issues/lock") {
		t.Errorf("a lock told nowhere: %v; want the replay to fail naming issues/lock", err)
	}
}

// TestWriteEffects checks the table against what the twin implements: no line
// today, and a line for a write nothing implements, or a write without one,
// fails.
func TestWriteEffects(t *testing.T) {
	if err := CheckWriteEffects(root, WriteEffects); err != nil {
		t.Error(err)
	}
	err := CheckWriteEffects(root, lockEffects)
	if !errors.Is(err, ErrWriteEffects) || !strings.Contains(err.Error(), "issues/lock lists events but isn't an implemented write operation") {
		t.Errorf("a line for an operation the twin doesn't implement: %v", err)
	}
}

// TestImplementedWriteAnswering501 fails the replay when the table says the
// twin implements a write that the server answers "not implemented".
func TestImplementedWriteAnswering501(t *testing.T) {
	if testing.Short() {
		t.Skip("replays recordings")
	}
	_, err := run(context.Background(), root, lockEffects, nil)
	if !errors.Is(err, ErrReplay) || !strings.Contains(err.Error(), "issues/lock") {
		t.Errorf("run = %v; want ErrReplay naming issues/lock", err)
	}
}

// minus is the entries of a that b doesn't have (a multiset difference).
func minus(a, b []string) []string {
	count := map[string]int{}
	for _, x := range b {
		count[x]++
	}
	var out []string
	for _, x := range a {
		if count[x] > 0 {
			count[x]--
			continue
		}
		out = append(out, x)
	}
	return out
}

// Every chapter of the lab but the setup is named for its scenario, because
// that is how a claim reaches it: the replay of a scenario leaves out the acts
// of the chapter of its name.
func TestChaptersAreScenarios(t *testing.T) {
	names := map[string]bool{}
	for _, s := range Scenarios() {
		names[s.Name] = true
	}
	for _, c := range lab.Chapters() {
		if c != lab.Setup && !names[c] {
			t.Errorf("lab chapter %q names no scenario", c)
		}
	}
}
