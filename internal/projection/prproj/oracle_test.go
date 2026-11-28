package prproj_test

import (
	"context"
	"database/sql"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog"
	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog/prdomain"
	"github.com/jay-aye-see-kay/digital-twins/internal/projection"
)

// The oracles recompute derived state with code other than the systems', and
// compare after every event, so that "incremental equals rebuilt" can't hide
// two copies of the same mistake.

func str(r *sql.Rows) (string, error) {
	var s string
	return s, r.Scan(&s) //nolint:wrapcheck // a test
}

func (w *twin) strings(query string, args ...any) []string {
	w.t.Helper()
	out, err := projection.QueryAll(context.Background(), w.db(), str, query, args...)
	if err != nil {
		w.t.Fatal(err)
	}
	return out
}

// TestDomainAgreesWithProjection compares the validation index with the
// tables after every event: the pull requests (state, branches, labels,
// people, commits, changed files, head), and every repository's branches and
// commits. The two hold git state separately, in the same git model, so this
// checks that what the domain believes and what is served can't drift.
func TestDomainAgreesWithProjection(t *testing.T) {
	t.Parallel()

	events, err := tellStory(time.Second).Events()
	if err != nil {
		t.Fatal(err)
	}
	checkDomainAgreement(t, events, []string{"acme/api", "acme/ops"})
}

func checkDomainAgreement(t *testing.T, events []eventlog.Event, repos []string) {
	t.Helper()
	w := newTwin(t)
	w.replay(events, func(i int, ev eventlog.Event) {
		for _, repo := range repos {
			w.checkRepo(i+1, ev, repo)
		}
	})
}

func (w *twin) checkRepo(step int, ev eventlog.Event, repo string) {
	w.t.Helper()
	g := w.pr.Git(repo)
	// Branches and the commits in the store.
	branches := g.Branches()
	wantBranches := make([]string, 0, len(branches))
	for _, b := range branches {
		tip, _ := g.Tip(b)
		wantBranches = append(wantBranches, b+"="+tip.SHA)
	}
	gotBranches := w.strings(`SELECT b.name || '=' || b.tip_sha FROM git_branches b JOIN repos r ON r.id = b.repo_id WHERE r.full_name_key = ? ORDER BY b.name`, repo)
	if !sameStrings(gotBranches, wantBranches) {
		w.t.Fatalf("step %d (%s): %s branches: projection %v, domain %v", step, ev.Type(), repo, gotBranches, wantBranches)
	}
	gotCommits := w.strings(`SELECT c.sha FROM git_commits c JOIN repos r ON r.id = c.repo_id WHERE r.full_name_key = ? ORDER BY c.sha`, repo)
	if want := g.Commits(); !sameStrings(gotCommits, want) {
		w.t.Fatalf("step %d (%s): %s commits: projection %v, domain %v", step, ev.Type(), repo, gotCommits, want)
	}
	for _, n := range w.pr.PullNumbers(repo) {
		w.checkPull(step, ev, repo, n)
	}
	// Both agree there are as many pull requests.
	if got := w.strings(`SELECT count(*) FROM pulls p JOIN repos r ON r.id = p.repo_id WHERE r.full_name_key = ?`, repo); got[0] != strconv.Itoa(len(w.pr.PullNumbers(repo))) {
		w.t.Fatalf("step %d (%s): %s has %s pull requests in the projection, %d in the domain", step, ev.Type(), repo, got[0], len(w.pr.PullNumbers(repo)))
	}
}

func (w *twin) checkPull(step int, ev eventlog.Event, repo string, number int) {
	w.t.Helper()
	want, ok := w.pr.Pull(repo, number)
	if !ok {
		w.t.Fatalf("step %d: domain has no %s#%d", step, repo, number)
	}
	const where = ` FROM pulls p JOIN repos r ON r.id = p.repo_id WHERE r.full_name_key = ? AND p.number = ?`
	value := func(col string) string {
		got := w.strings(`SELECT `+col+where, repo, number)
		if len(got) != 1 {
			w.t.Fatalf("step %d: %s#%d is not in the projection", step, repo, number)
		}
		return got[0]
	}
	// list is a list of one facet of the pull request, in the order given.
	list := func(from, col, order string) string {
		return strings.Join(w.strings(`SELECT `+col+` FROM `+from+` JOIN pulls p ON p.id = x.pull_id JOIN repos r ON r.id = p.repo_id
			WHERE r.full_name_key = ? AND p.number = ? ORDER BY `+order, repo, number), ",")
	}
	flag := func(b bool) string { return strconv.Itoa(map[bool]int{true: 1, false: 0}[b]) }
	for _, f := range []struct{ what, got, want string }{
		{"state", value(`p.state`), string(want.State)},
		{"draft", value(`p.is_draft`), flag(want.Draft)},
		{"locked", value(`p.locked`), flag(want.Locked)},
		{"branches", value(`p.base_branch || '<-' || p.head_branch`), want.Base + "<-" + want.Head},
		{"author", value(`(SELECT login FROM actors WHERE id = p.author_id)`), want.Author},
		{"head", value(`COALESCE(p.head_sha, '')`), want.HeadSHA},
		{"milestone", value(`COALESCE((SELECT m.number FROM milestones m WHERE m.id = p.milestone_id), 0)`), strconv.Itoa(want.Milestone)},
		{"labels", list(`pull_labels x JOIN labels l ON l.id = x.label_id`, `l.name_key`, `l.name_key`), strings.Join(want.Labels, ",")},
		{"assignees", list(`pull_assignees x JOIN actors a ON a.id = x.user_id`, `lower(a.login)`, `lower(a.login)`), strings.Join(want.Assignees, ",")},
		{"review requests", list(`pull_review_requests x JOIN actors a ON a.id = x.user_id`, `lower(a.login)`, `lower(a.login)`), strings.Join(want.Requested, ",")},
		{"commits", list(`pull_commits x`, `x.sha`, `x.pos`), strings.Join(want.Commits, ",")},
		{"files", list(`pull_files x`, `x.path`, `x.path`), strings.Join(want.Files, ",")},
	} {
		if f.got != f.want {
			w.t.Fatalf("step %d (%s): %s#%d %s: projection %q, domain %q", step, ev.Type(), repo, number, f.what, f.got, f.want)
		}
	}
}

// sameStrings compares two lists, treating nil as empty.
func sameStrings(a, b []string) bool { return slices.Equal(nonNil(a), nonNil(b)) }

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

// TestCountsAreWhatTheRowsSay recomputes every count a pull request carries
// from the rows, in Go, after every event.
func TestCountsAreWhatTheRowsSay(t *testing.T) {
	t.Parallel()

	events, err := tellStory(time.Second).Events()
	if err != nil {
		t.Fatal(err)
	}
	checkCounts(t, events)
}

func checkCounts(t *testing.T, events []eventlog.Event) {
	t.Helper()
	w := newTwin(t)
	w.replay(events, func(i int, ev eventlog.Event) {
		ctx := context.Background()
		pulls, err := projection.QueryAll(ctx, w.db(), str, `SELECT id || '|' || comment_count || '|' || review_comment_count || '|' || review_count || '|' ||
			commit_count || '|' || changed_files || '|' || additions || '|' || deletions FROM pulls ORDER BY id`)
		if err != nil {
			t.Fatal(err)
		}
		for _, row := range pulls {
			f := strings.Split(row, "|")
			count := func(q string) string { return w.strings(q, f[0])[0] }
			want := []string{
				f[0],
				count(`SELECT count(*) FROM issue_comments WHERE pull_id = ?`),
				count(`SELECT count(*) FROM review_comments WHERE pull_id = ?`),
				count(`SELECT count(*) FROM reviews WHERE pull_id = ?`),
				count(`SELECT count(*) FROM pull_commits WHERE pull_id = ?`),
				count(`SELECT count(*) FROM pull_files WHERE pull_id = ?`),
				count(`SELECT COALESCE(sum(additions), 0) FROM pull_files WHERE pull_id = ?`),
				count(`SELECT COALESCE(sum(deletions), 0) FROM pull_files WHERE pull_id = ?`),
			}
			if got := strings.Join(want, "|"); got != row {
				t.Fatalf("event %d (%s): pull %s counts %s, recomputed %s", i+1, ev.Type(), f[0], row, got)
			}
		}
		// open_issues, the repository column the counts system writes, is the
		// number of open pull requests.
		bad := w.strings(`SELECT r.full_name_key FROM repos r WHERE r.open_issues != (SELECT count(*) FROM pulls p WHERE p.repo_id = r.id AND p.state = 'open')`)
		if len(bad) != 0 {
			t.Fatalf("event %d (%s): open_issues is wrong for %v", i+1, ev.Type(), bad)
		}
	})
}

// TestUpdatedAtFollowsTheDoc replays the log with a second implementation of
// the bump table, written from docs/domain-pull-requests.md "updatedAt" and
// not from bump.go, and compares every pull request's updated_at after every
// event, with the clock still (ties) and stepping.
func TestUpdatedAtFollowsTheDoc(t *testing.T) {
	t.Parallel()

	for _, step := range []time.Duration{0, time.Second} {
		events, err := tellStory(step).Events()
		if err != nil {
			t.Fatal(err)
		}
		checkUpdatedAt(t, events)
	}
}

func checkUpdatedAt(t *testing.T, events []eventlog.Event) {
	t.Helper()
	o := &bumpOracle{updated: map[string]string{}, opened: map[string]int{}, head: map[string]string{}, open: map[string]bool{}}
	w := newTwin(t)
	w.replay(events, func(i int, ev eventlog.Event) {
		o.apply(ev)
		got := w.strings(`SELECT r.full_name_key || '#' || p.number || '=' || p.updated_at FROM pulls p JOIN repos r ON r.id = p.repo_id ORDER BY 1`)
		want := make([]string, 0, len(o.updated))
		for k, v := range o.updated {
			want = append(want, k+"="+v)
		}
		slices.Sort(want)
		if !slices.Equal(got, want) {
			t.Fatalf("event %d (%s): updated_at\n got %v\nwant %v", i+1, ev.Type(), got, want)
		}
	})
}

type bumpOracle struct {
	updated map[string]string // "repo#n" to the time
	opened  map[string]int    // pull requests opened per repo
	head    map[string]string // "repo#n" to its head branch
	open    map[string]bool
}

func (o *bumpOracle) apply(ev eventlog.Event) {
	at := projection.FormatTime(ev.At)
	key := func(repo string, n int) string { return fmt.Sprintf("%s#%d", strings.ToLower(repo), n) }
	pullOf := func() string {
		repo, n := ev.Payload.(prdomain.PullEvent).Pull() //nolint:forcetypeassert // only called for cases that are pull events
		return key(repo, n)
	}
	switch p := ev.Payload.(type) {
	case prdomain.PROpened:
		repo := strings.ToLower(p.Repo)
		o.opened[repo]++
		k := key(repo, o.opened[repo])
		o.updated[k], o.head[k], o.open[k] = at, p.Head, true
	case prdomain.CommitsPushed:
		for k, head := range o.head {
			if strings.HasPrefix(k, strings.ToLower(p.Repo)+"#") && head == p.Branch && o.open[k] {
				o.updated[k] = at
			}
		}
	case prdomain.PRClosed, prdomain.PRMerged:
		k := pullOf()
		o.updated[k], o.open[k] = at, false
	case prdomain.PRReopened:
		k := pullOf()
		o.updated[k], o.open[k] = at, true
	case prdomain.PREdited, prdomain.PRReadyForReview, prdomain.PRConvertedToDraft,
		prdomain.PRLabeled, prdomain.PRUnlabeled, prdomain.PRMilestoned, prdomain.PRDemilestoned,
		prdomain.PRAssigned, prdomain.PRUnassigned, prdomain.PRReviewRequested, prdomain.PRReviewRequestRemoved,
		prdomain.PRLocked, prdomain.PRUnlocked, prdomain.HeadRefDeleted,
		prdomain.IssueCommentPosted, prdomain.IssueCommentEdited, prdomain.IssueCommentDeleted,
		prdomain.ReviewSubmitted, prdomain.ReviewDismissed, prdomain.ReviewThreadResolved, prdomain.ReviewThreadUnresolved,
		prdomain.ReviewCommentEdited, prdomain.ReviewCommentDeleted:
		o.updated[pullOf()] = at
	}
	// Reactions, labels, milestones, review rules and mergeability bump nothing.
}
