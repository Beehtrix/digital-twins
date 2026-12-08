package fidelity

import (
	"slices"
	"strings"
	"testing"

	"github.com/jay-aye-see-kay/digital-twins/internal/scope"
)

func TestCoverageSplitsRecordedPlannedAndMissing(t *testing.T) {
	t.Parallel()
	ops := []scope.Op{
		{ID: "orgs/get", Method: "GET", Path: "/orgs/{org}", Milestone: 1, Status: scope.In},
		{ID: "orgs/update", Method: "PATCH", Path: "/orgs/{org}", Milestone: 1, Status: scope.In},
		{ID: "users/follow", Method: "PUT", Path: "/user/following/{username}", Milestone: 1, Status: scope.In},
		{ID: "pulls/get", Method: "GET", Path: "/repos/{owner}/{repo}/pulls/{pull_number}", Milestone: 2, Status: scope.In},
	}
	recorded := []Call{
		{"GET", "/orgs/ghtwin-lab", "2022-11-28"}, {"GET", "/orgs/ghtwin-lab?x=1", "2026-03-10"},
		{"PATCH", "/orgs/ghtwin-lab", "2022-11-28"},
	}
	planned := []Call{{"PATCH", "/orgs/ghtwin-lab", "2026-03-10"}, {"PUT", "/user/following/ghtwin-bravo", "2022-11-28"}}
	c := coverageOf(ops, 1, recorded, planned)
	if len(c.Ops) != 3 {
		t.Fatalf("milestone 1's ops: %+v", c.Ops)
	}
	gaps := c.Gaps()
	if len(gaps) != 1 || gaps[0].ID != "users/follow" || !slices.Equal(gaps[0].Missing(), []string{"2026-03-10"}) {
		t.Errorf("gaps: %+v", gaps)
	}
	var out strings.Builder
	c.WriteText(&out)
	for _, want := range []string{
		"3 REST operations in scope, 2 not recorded in both versions",
		"orgs/update", "2026-03-10 planned", "2022-11-28 planned, 2026-03-10 MISSING",
		"1 with a version neither recorded nor planned",
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("no %q in\n%s", want, out.String())
		}
	}
	if strings.Contains(out.String(), "orgs/get ") {
		t.Errorf("a recorded op is listed:\n%s", out.String())
	}
}

func TestCaptureCallsTakeAnyOrigin(t *testing.T) {
	t.Parallel()
	c := &Capture{Files: []CaptureFile{
		{Kind: "note"},
		{Kind: "exchange", Request: CaptureRequest{Method: "GET", URL: "https://api.github.com/orgs/o?per_page=1"}},
		{Kind: "exchange", Request: CaptureRequest{Method: "PUT", URL: "http://<client ip>:8090/user/starred/o/r",
			Headers: [][2]string{{"x-github-api-version", "2026-03-10"}}}},
		{Kind: "exchange", Request: CaptureRequest{Method: "POST", URL: "http://<client ip>:8090/graphql"}},
	}}
	want := []Call{{"GET", "/orgs/o?per_page=1", "2022-11-28"}, {"PUT", "/user/starred/o/r", "2026-03-10"}}
	if got := CaptureCalls(c); !slices.Equal(got, want) {
		t.Errorf("calls: %+v, want %+v", got, want)
	}
}
