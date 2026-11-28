package orgproj_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog"
	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog/orgdomain"
	"github.com/jay-aye-see-kay/digital-twins/internal/projection"
	"github.com/jay-aye-see-kay/digital-twins/internal/projection/orgproj"
)

// fiveRepos adds acme/r1..r5, all in the same second when step is 0.
func fiveRepos(w *world) {
	for i := 1; i <= 5; i++ {
		vis := orgdomain.Public
		if i%2 == 0 {
			vis = orgdomain.Private
		}
		w.do("alice", orgdomain.RepoCreated{Owner: "acme", Name: fmt.Sprintf("r%d", i), Visibility: vis})
	}
}

func names(page orgproj.RepoPage) []string {
	out := make([]string, 0, len(page.Repos))
	for _, r := range page.Repos {
		out = append(out, r.Name)
	}
	return out
}

// pageAll reads every page and returns the names in order.
func pageAll(t *testing.T, rd *orgproj.Reader, v orgproj.Viewer, q orgproj.RepoQuery) []string {
	t.Helper()
	var all []string
	for range 50 {
		page, err := rd.OrgRepos(context.Background(), v, "acme", q)
		if err != nil {
			t.Fatal(err)
		}
		all = append(all, names(page)...)
		if !page.HasNext {
			return all
		}
		q.After = page.EndCursor
	}
	t.Fatal("pagination did not end")
	return nil
}

func TestOrgReposKeysetPagination(t *testing.T) {
	t.Parallel()

	// Step 0 puts every repository in one second, so the ID tie-break decides.
	w := newWorld(t, 0).base()
	fiveRepos(w)
	rd := orgproj.NewReader(w.proj)
	ctx := context.Background()

	asc := orgproj.RepoQuery{Sort: orgproj.SortCreated, First: 2}
	if got, want := pageAll(t, rd, "alice", asc), []string{"api", "web", "r1", "r2", "r3", "r4", "r5"}; !slices.Equal(got, want) {
		t.Errorf("created asc, one second: %v, want %v", got, want)
	}
	desc := orgproj.RepoQuery{Sort: orgproj.SortCreated, Descending: true, First: 3}
	if got, want := pageAll(t, rd, "alice", desc), []string{"r5", "r4", "r3", "r2", "r1", "web", "api"}; !slices.Equal(got, want) {
		t.Errorf("created desc: %v, want %v", got, want)
	}
	byName := orgproj.RepoQuery{Sort: orgproj.SortFullName, First: 100}
	if got, want := pageAll(t, rd, "alice", byName), []string{"api", "r1", "r2", "r3", "r4", "r5", "web"}; !slices.Equal(got, want) {
		t.Errorf("full name: %v, want %v", got, want)
	}
	// Nothing was pushed, so the pushed sort falls back to the ID tie-break.
	pushed := orgproj.RepoQuery{Sort: orgproj.SortPushed, Descending: true, First: 4}
	if got, want := pageAll(t, rd, "alice", pushed), []string{"r5", "r4", "r3", "r2", "r1", "web", "api"}; !slices.Equal(got, want) {
		t.Errorf("pushed desc: %v, want %v", got, want)
	}

	// Viewers see their own subset, with correct page edges.
	if got, want := pageAll(t, rd, "carol", orgproj.RepoQuery{Sort: orgproj.SortCreated, First: 2}), []string{"web", "r1", "r3", "r5"}; !slices.Equal(got, want) {
		t.Errorf("carol sees %v, want %v", got, want)
	}
	if got := pageAll(t, rd, "", orgproj.RepoQuery{Sort: orgproj.SortCreated, First: 1}); len(got) != 4 {
		t.Errorf("anonymous sees %v, want the four public repositories", got)
	}
	page, err := rd.OrgRepos(ctx, "alice", "ACME", orgproj.RepoQuery{Sort: orgproj.SortCreated, First: 7})
	if err != nil || page.HasNext || len(page.Repos) != 7 {
		t.Errorf("exactly one full page: %v, hasNext %v, %d repos", err, page.HasNext, len(page.Repos))
	}
	page, err = rd.OrgRepos(ctx, "alice", "nobody", orgproj.RepoQuery{Sort: orgproj.SortCreated, First: 7})
	if err != nil || page.HasNext || len(page.Repos) != 0 || page.EndCursor != "" {
		t.Errorf("unknown owner: %v %+v", err, page)
	}
}

func TestOrgReposSortsByTimestamps(t *testing.T) {
	t.Parallel()

	w := newWorld(t, time.Second).base()
	fiveRepos(w)
	// Touching r2 makes it the most recently updated.
	w.do("alice", orgdomain.RepoSettingsChanged{Repo: "acme/r2", Description: new("touched")})
	w.do("alice", orgdomain.RepoSettingsChanged{Repo: "acme/api", Description: new("touched")})
	rd := orgproj.NewReader(w.proj)
	got := pageAll(t, rd, "alice", orgproj.RepoQuery{Sort: orgproj.SortUpdated, Descending: true, First: 3})
	if want := []string{"api", "r2", "r5", "r4", "r3", "r1", "web"}; !slices.Equal(got, want) {
		t.Errorf("updated desc: %v, want %v", got, want)
	}
}

// TestPaginationUnderChange exercises the keyset property: a repository
// created after the first page appears on a later page, one made private
// disappears, and none is duplicated or skipped otherwise.
func TestPaginationUnderChange(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	w := newWorld(t, time.Second).base()
	fiveRepos(w)
	rd := orgproj.NewReader(w.proj)
	q := orgproj.RepoQuery{Sort: orgproj.SortCreated, First: 3}
	first, err := rd.OrgRepos(ctx, "carol", "acme", q) // sees web, r1, r3, r5
	if err != nil {
		t.Fatal(err)
	}
	if got, want := names(first), []string{"web", "r1", "r3"}; !slices.Equal(got, want) || !first.HasNext {
		t.Fatalf("first page %v, hasNext %v", got, first.HasNext)
	}
	w.do("alice", orgdomain.RepoCreated{Owner: "acme", Name: "late", Visibility: orgdomain.Public})
	w.do("alice", orgdomain.RepoVisibilityChanged{Repo: "acme/r5", Visibility: orgdomain.Private})
	w.do("alice", orgdomain.RepoVisibilityChanged{Repo: "acme/r1", Visibility: orgdomain.Private}) // already read: no gap, no repeat
	q.After = first.EndCursor
	second, err := rd.OrgRepos(ctx, "carol", "acme", q)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := names(second), []string{"late"}; !slices.Equal(got, want) || second.HasNext {
		t.Errorf("second page %v, hasNext %v; want just the new repository", got, second.HasNext)
	}
}

func TestOrgReposRejectsBadInput(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	rd := orgproj.NewReader(newWorld(t, time.Second).base().proj)
	for _, c := range []struct {
		name string
		q    orgproj.RepoQuery
		want error
	}{
		{"no page size", orgproj.RepoQuery{Sort: orgproj.SortCreated}, orgproj.ErrPageSize},
		{"bad sort", orgproj.RepoQuery{Sort: "stars", First: 1}, orgproj.ErrSort},
		{"bad cursor", orgproj.RepoQuery{Sort: orgproj.SortCreated, First: 1, After: "!!"}, projection.ErrCursor},
	} {
		if _, err := rd.OrgRepos(ctx, "alice", "acme", c.q); !errors.Is(err, c.want) {
			t.Errorf("%s: %v, want %v", c.name, err, c.want)
		}
	}
}

func TestCursorRoundTrips(t *testing.T) {
	t.Parallel()

	c := projection.Cursor{Key: "2026-01-01T00:00:00Z", ID: 42}
	got, err := projection.DecodeCursor(c.Encode())
	if err != nil || got != c {
		t.Errorf("round trip: %+v, %v", got, err)
	}
	empty := projection.Cursor{Key: "", ID: 7}
	if got, err := projection.DecodeCursor(empty.Encode()); err != nil || got != empty {
		t.Errorf("empty key: %+v, %v", got, err)
	}
	for _, bad := range []string{"", "!!", "bm9jb2xvbg", "YTpi"} {
		if _, err := projection.DecodeCursor(bad); !errors.Is(err, projection.ErrCursor) {
			t.Errorf("DecodeCursor(%q): %v, want ErrCursor", bad, err)
		}
	}
}

// TestReadsSeeOnlyWhatIsVisible shows that "reads see only what is visible at
// now" follows from the schedule: a future-dated event isn't admitted, so it
// isn't applied, until the clock reaches it.
func TestReadsSeeOnlyWhatIsVisible(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	w := newWorld(t, time.Second).base()
	rd := orgproj.NewReader(w.proj)
	due := w.clock.Now().Add(time.Hour)
	if _, err := w.log.Append(eventlog.Draft{Actor: "alice", At: due, Payload: orgdomain.RepoCreated{Owner: "acme", Name: "future", Visibility: orgdomain.Public}}); err != nil {
		t.Fatal(err)
	}
	if _, err := rd.Repo(ctx, "alice", "acme/future"); !errors.Is(err, orgproj.ErrNotFound) {
		t.Fatalf("a scheduled repository is visible: %v", err)
	}
	// A live write in the meantime is visible at once.
	w.do("alice", orgdomain.RepoCreated{Owner: "acme", Name: "now", Visibility: orgdomain.Public})
	if _, err := rd.Repo(ctx, "alice", "acme/now"); err != nil {
		t.Fatal(err)
	}
	applied := w.proj.Applied()
	if _, err := w.log.AdvanceClock(59 * time.Minute); err != nil {
		t.Fatal(err)
	}
	if _, err := rd.Repo(ctx, "alice", "acme/future"); !errors.Is(err, orgproj.ErrNotFound) || w.proj.Applied() != applied {
		t.Fatalf("visible a minute early: %v", err)
	}
	if _, err := w.log.AdvanceClock(time.Minute); err != nil {
		t.Fatal(err)
	}
	repo, err := rd.Repo(ctx, "alice", "acme/future")
	if err != nil {
		t.Fatalf("not visible once due: %v", err)
	}
	if !repo.CreatedAt.Equal(due) || repo.ID != applied+1 {
		t.Errorf("the repository is stamped %s with ID %d, want %s and %d", repo.CreatedAt, repo.ID, due, applied+1)
	}
	if got, want := w.dump(), w.rebuilt(); got != want {
		t.Error("incremental and rebuilt differ after a scheduled event was released")
	}
}

// TestDroppedScheduledEventLeavesNoTrace: an event refused when due never
// reaches the projection.
func TestDroppedScheduledEventLeavesNoTrace(t *testing.T) {
	t.Parallel()

	w := newWorld(t, time.Second).base()
	due := w.clock.Now().Add(time.Hour)
	if _, err := w.log.Append(eventlog.Draft{Actor: "alice", At: due, Payload: orgdomain.RepoCreated{Owner: "acme", Name: "future", Visibility: orgdomain.Public}}); err != nil {
		t.Fatal(err)
	}
	w.do("alice", orgdomain.RepoCreated{Owner: "acme", Name: "future", Visibility: orgdomain.Private}) // takes the name
	before := w.dump()
	dropped, err := w.log.AdvanceClock(2 * time.Hour)
	if err != nil || len(dropped) != 1 {
		t.Fatalf("dropped %v, err %v", dropped, err)
	}
	if w.dump() != before {
		t.Error("a dropped event changed the projection")
	}
}
