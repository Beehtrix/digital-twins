package fidelity

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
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
	"github.com/jay-aye-see-kay/digital-twins/internal/scope"
)

// stubEffects is the test-only operation card 053's mechanism is shown with:
// requesting a review and taking the request back, which the twin doesn't
// implement (card 091 implemented the locks card 053 first used). Nothing
// depends on a review request but the reads, so the lab can leave it out
// without breaking another act.
var stubEffects = map[string][]eventlog.Type{ //nolint:gochecknoglobals // a test table, never changed
	"pulls/request-reviewers":          {prdomain.TypePRReviewRequested},
	"pulls/remove-requested-reviewers": {prdomain.TypePRReviewRequestRemoved},
}

var reviewersPath = regexp.MustCompile(`^/repos/([^/]+/[^/]+)/pulls/(\d+)/requested_reviewers$`)

// reviewStub stands in for the twin implementing the two: it answers them as
// a handler would, appending the event the lab tells for each reviewer
// through the control plane's append (the one append function), as the
// caller. On success it answers GitHub's status (201 for a request, 200 for
// a removal) with the pull request as the twin serves it, and the append's
// refusal otherwise.
func reviewStub(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		m := reviewersPath.FindStringSubmatch(r.URL.Path)
		if m == nil || (r.Method != http.MethodPost && r.Method != http.MethodDelete) {
			next.ServeHTTP(w, r)
			return
		}
		actor := strings.TrimPrefix(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "), "fake-token-")
		number, _ := strconv.Atoi(m[2])
		var in struct {
			Reviewers []string `json:"reviewers"`
		}
		_ = json.NewDecoder(r.Body).Decode(&in)
		status := http.StatusOK
		for _, login := range in.Reviewers {
			typ, payload := prdomain.TypePRReviewRequestRemoved, any(prdomain.PRReviewRequestRemoved{Repo: m[1], Number: number, Reviewer: login})
			if r.Method == http.MethodPost {
				status, typ, payload = http.StatusCreated, prdomain.TypePRReviewRequested, prdomain.PRReviewRequested{Repo: m[1], Number: number, Reviewer: login}
			}
			body, err := json.Marshal(map[string]any{"actor": actor, "type": typ, "payload": payload})
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			req := httptest.NewRequestWithContext(r.Context(), http.MethodPost, "/_twin/events", strings.NewReader(string(body)))
			rec := httptest.NewRecorder()
			next.ServeHTTP(rec, req)
			if rec.Code >= 300 {
				w.WriteHeader(rec.Code)
				_, _ = w.Write(rec.Body.Bytes())
				return
			}
		}
		get := httptest.NewRequestWithContext(r.Context(), http.MethodGet, "/repos/"+m[1]+"/pulls/"+m[2], nil)
		get.Header = r.Header.Clone()
		get.Host = r.Host
		rec := httptest.NewRecorder()
		next.ServeHTTP(rec, get)
		maps.Copy(w.Header(), rec.Header())
		w.WriteHeader(status)
		_, _ = w.Write(rec.Body.Bytes())
	})
}

// withEffects is WriteEffects, what the twin implements, and extra.
func withEffects(extra map[string][]eventlog.Type) map[string][]eventlog.Type {
	out := maps.Clone(WriteEffects)
	maps.Copy(out, extra)
	return out
}

// replayWith replays pr-bumps against a lab that leaves out what the twin
// implements and claims covers, with the twin wrapped by wrap (a stub's
// operations). As run's, only the writes pr-bumps sends claim their events
// (sent): updateIssue's issue_labeled mustn't take the lab's REST label acts.
func replayWith(claims map[string][]eventlog.Type, wrap func(http.Handler) http.Handler) ([]StepResult, error) {
	claims = withEffects(claims)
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
	sf, err := loadScope(root)
	if err != nil {
		return nil, err
	}
	seed, left := plan.Without(scPRBumps, claimed(sent(rec, claims, scope.NewMatcher(sf.ops))))
	world := World{
		Seed: seed, Tokens: personas(rec), JWTs: lab.JWTs(), Minted: lab.Minted(), Wrap: wrap, Feed: left,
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

// stubSteps are pr-bumps' review request (POST) and its removal (DELETE).
var stubSteps = []int{101, 109} //nolint:gochecknoglobals // a test table, never changed

// TestWriteMovesToReplay shows card 053's mechanism with a test-only stub for
// two operations: implementing one (its line in the effects table) moves its
// steps from the lab to the replay with no other change, and the reads see
// the same world. Telling it in both places, or in neither, fails loudly.
func TestWriteMovesToReplay(t *testing.T) {
	if testing.Short() {
		t.Skip("replays a recording four times")
	}
	// Not implemented: the lab tells the review requests, the twin answers 501, and the
	// 501 explains the step.
	base := mustReplay(t, nil, nil)
	for _, n := range stubSteps {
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

	// Implemented: the lab leaves the review requests out, the replay sends them, and
	// the twin answers as GitHub did, so the reads see the same world.
	moved := mustReplay(t, stubEffects, reviewStub)
	for _, n := range stubSteps {
		for _, d := range step(moved, n).Divergences {
			if d.Where == "status" || d.NotImplemented != "" {
				t.Errorf("step %d, implemented: %s", n, d)
			}
		}
	}
	if got := readDivergences(moved); !slices.Equal(got, want) {
		t.Errorf("reads after moving the review requests to the replay differ:\nonly before: %v\nonly after: %v", minus(want, got), minus(got, want))
	}

	// Both: the lab still tells the requests (the effects table says
	// nothing), and the replay sends them: the recorded act comes a second
	// after the step that made it, so the lab's act is the one refused
	// (already requested), and the replay fails naming the event.
	if _, err := replayWith(nil, reviewStub); !errors.Is(err, ErrReplay) || !strings.Contains(err.Error(), string(prdomain.TypePRReviewRequested)) {
		t.Errorf("a review request told and sent: %v; want the replay to fail naming %s", err, prdomain.TypePRReviewRequested)
	}

	// Neither: the table says the twin makes the requests, so the lab leaves
	// them out, and the twin answers "not implemented": the replay fails
	// naming the operation.
	if _, err := replayWith(stubEffects, nil); !errors.Is(err, ErrReplay) || !strings.Contains(err.Error(), "pulls/request-reviewers") {
		t.Errorf("a review request told nowhere: %v; want the replay to fail naming pulls/request-reviewers", err)
	}
}

// TestWriteEffects checks the table against what the twin implements: no line
// today, and a line for a write nothing implements, or a write without one,
// fails.
func TestWriteEffects(t *testing.T) {
	if err := CheckWriteEffects(root, WriteEffects); err != nil {
		t.Error(err)
	}
	err := CheckWriteEffects(root, stubEffects)
	if !errors.Is(err, ErrWriteEffects) || !strings.Contains(err.Error(), "pulls/request-reviewers lists events but isn't an implemented write operation") {
		t.Errorf("a line for an operation the twin doesn't implement: %v", err)
	}
}

// TestImplementedWriteAnswering501 fails the replay when the table says the
// twin implements a write that the server answers "not implemented".
func TestImplementedWriteAnswering501(t *testing.T) {
	if testing.Short() {
		t.Skip("replays recordings")
	}
	_, err := run(context.Background(), root, withEffects(stubEffects), nil)
	if !errors.Is(err, ErrReplay) || !strings.Contains(err.Error(), "pulls/request-reviewers") {
		t.Errorf("run = %v; want ErrReplay naming pulls/request-reviewers", err)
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
