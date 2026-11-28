package gitmodel_test

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jay-aye-see-kay/digital-twins/internal/gitmodel"
	"github.com/jay-aye-see-kay/digital-twins/internal/rng"
)

// The real git binary is the oracle for what this package claims to be git:
// object IDs, line counts, patches and merge bases. The tests skip if git is
// not installed, so building the twin needs only Go.

type gitRepo struct {
	t   *testing.T
	dir string
}

func newGitRepo(t *testing.T) *gitRepo {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	g := &gitRepo{t: t, dir: t.TempDir()}
	g.run(nil, "init", "--quiet")
	return g
}

// run runs git in the repository with an environment that reads no
// configuration, and returns its output.
func (g *gitRepo) run(extraEnv []string, args ...string) string {
	g.t.Helper()
	cmd := exec.CommandContext(context.Background(), "git", args...) //nolint:gosec // G204: a test running git with arguments it chose
	cmd.Dir = g.dir
	cmd.Env = append([]string{"PATH=" + os.Getenv("PATH"), "HOME=" + g.dir, "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_SYSTEM=/dev/null", "GIT_CONFIG_NOSYSTEM=1"}, extraEnv...)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		g.t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, errb.String())
	}
	return out.String()
}

func gitDate(t time.Time) string {
	_, off := t.Zone()
	sign := "+"
	if off < 0 {
		sign, off = "-", -off
	}
	return strconv.FormatInt(t.Unix(), 10) + " " + sign + twoDigits(off/3600) + twoDigits(off%3600/60)
}

func twoDigits(n int) string {
	if n < 10 {
		return "0" + strconv.Itoa(n)
	}
	return strconv.Itoa(n)
}

// commit makes a real commit for c on parents (real SHAs), by checking out
// its tree into the worktree, and returns git's SHA for it.
func (g *gitRepo) commit(c *gitmodel.Commit, parents []string) string {
	g.t.Helper()
	g.run(nil, "read-tree", "--empty")
	if err := os.RemoveAll(g.dir + "/w"); err != nil {
		g.t.Fatal(err)
	}
	for path, content := range c.Files {
		full := filepath.Join(g.dir, "w", path)
		if err := os.MkdirAll(filepath.Dir(full), 0o750); err != nil {
			g.t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o600); err != nil {
			g.t.Fatal(err)
		}
	}
	if len(c.Files) > 0 {
		g.run(nil, "--work-tree=w", "add", "-A", "--force", ".")
	}
	tree := strings.TrimSpace(g.run(nil, "write-tree"))
	if tree != c.Tree {
		g.t.Errorf("tree of %s: git %s, twin %s", c.Message, tree, c.Tree)
	}
	env := []string{
		"GIT_AUTHOR_NAME=" + c.Author.Name, "GIT_AUTHOR_EMAIL=" + c.Author.Email, "GIT_AUTHOR_DATE=" + gitDate(c.Author.When),
		"GIT_COMMITTER_NAME=" + c.Committer.Name, "GIT_COMMITTER_EMAIL=" + c.Committer.Email, "GIT_COMMITTER_DATE=" + gitDate(c.Committer.When),
	}
	args := make([]string, 0, 4+2*len(parents))
	args = append(args, "commit-tree", tree, "-m", c.Message)
	for _, p := range parents {
		args = append(args, "-p", p)
	}
	return strings.TrimSpace(g.run(env, args...))
}

func TestObjectIDsMatchGit(t *testing.T) {
	g := newGitRepo(t)
	zone := time.FixedZone("", 5*3600+1800)
	west := time.FixedZone("", -8*3600)
	s := gitmodel.NewStore()
	first := record(t, s, "main", "", false, gitmodel.CommitSpec{
		Message: "first\n\nwith a body", Author: sig("Alice", time.Date(2019, 3, 4, 5, 6, 7, 0, zone)), Committer: sig("Bob", time.Date(2020, 1, 2, 3, 4, 5, 0, west)),
		Changes: []gitmodel.Change{
			{Path: "a.txt", Content: "one\n"}, {Path: "a/b.txt", Content: "in a dir\n"}, {Path: "a-b", Content: "dash\n"},
			{Path: "a.b/c", Content: "dot dir\n"}, {Path: "z", Content: ""}, {Path: "deep/er/still/f", Content: "x"},
		},
	})
	second := record(t, s, "main", "", false, spec("Carol", day(3), "second", "a.txt", "changed\n"))
	merge := gitmodel.MergeSpec{Method: gitmodel.MergeCommit, Base: second[0].SHA, Head: first[0].SHA, Number: 1, Title: "t", HeadLabel: "x/y", Merger: sig("Dan", day(4))}
	mc, err := s.PlanMerge(merge)
	if err != nil {
		t.Fatal(err)
	}

	gitFirst := g.commit(first[0], nil)
	gitSecond := g.commit(second[0], []string{gitFirst})
	for name, pair := range map[string][2]string{"first": {gitFirst, first[0].SHA}, "second": {gitSecond, second[0].SHA}} {
		if pair[0] != pair[1] {
			t.Errorf("%s commit: git %s, twin %s", name, pair[0], pair[1])
		}
	}
	// A commit with two parents.
	if got := g.commit(mc[0], []string{gitSecond, gitFirst}); got != mc[0].SHA {
		t.Errorf("merge commit: git %s, twin %s", got, mc[0].SHA)
	}
	root := gitmodel.RootCommit("api", "The public API", sig("alice", day(1)))
	if got := g.commit(root, nil); got != root.SHA {
		t.Errorf("root commit: git %s, twin %s", got, root.SHA)
	}
}

// maxLines is the longest file the random cases make.
const maxLines = 30

// randomFile is some lines drawn from a small vocabulary, so edits collide.
func randomFile(r *rng.Source) string {
	var b strings.Builder
	for range r.IntN(maxLines + 1) {
		b.WriteString([]string{"alpha", "beta", "gamma", "delta", "", "eps"}[r.IntN(6)] + "\n")
	}
	if r.IntN(5) == 0 {
		b.WriteString("no newline")
	}
	return b.String()
}

func TestLineCountsMatchGit(t *testing.T) {
	g := newGitRepo(t)
	r := rng.New(20260101)
	for i := range 30 {
		oldFiles, newFiles := map[string]string{}, map[string]string{}
		for _, p := range []string{"a", "b/c", "d.go", "e"} {
			switch r.IntN(4) {
			case 0: // only in old
				oldFiles[p] = randomFile(r)
			case 1: // only in new
				newFiles[p] = randomFile(r)
			default:
				oldFiles[p] = randomFile(r)
				newFiles[p] = randomFile(r)
			}
		}
		at := day(1)
		oc := &gitmodel.Commit{Files: oldFiles, Tree: gitmodel.TreeSHA(oldFiles), Author: sig("a", at), Committer: sig("a", at), Message: "old"}
		nc := &gitmodel.Commit{Files: newFiles, Tree: gitmodel.TreeSHA(newFiles), Author: sig("a", at), Committer: sig("a", at), Message: "new"}
		oldSHA := g.commit(oc, nil)
		newSHA := g.commit(nc, nil)
		want := map[string][2]int{}
		for line := range strings.SplitSeq(strings.TrimSpace(g.run(nil, "diff", "--numstat", "--no-renames", "--diff-algorithm=minimal", oldSHA, newSHA)), "\n") {
			f := strings.Fields(line)
			if len(f) == 3 {
				add, _ := strconv.Atoi(f[0])
				del, _ := strconv.Atoi(f[1])
				want[f[2]] = [2]int{add, del}
			}
		}
		got := map[string][2]int{}
		for _, d := range gitmodel.DiffTrees(oldFiles, newFiles) {
			got[d.Path] = [2]int{d.Additions, d.Deletions}
		}
		if len(got) != len(want) {
			t.Fatalf("case %d: files differ: twin %v, git %v", i, got, want)
		}
		for p, w := range want {
			if got[p] != w {
				t.Fatalf("case %d: %s: twin +%d -%d, git +%d -%d\nold:\n%q\nnew:\n%q", i, p, got[p][0], got[p][1], w[0], w[1], oldFiles[p], newFiles[p])
			}
		}
	}
}

// stripHeadings removes what git adds after a hunk header's closing @@ (the
// enclosing function), which the twin doesn't, and git's file headers.
func stripHeadings(diff string) string {
	var out []string
	started := false
	for line := range strings.SplitSeq(strings.TrimRight(diff, "\n"), "\n") {
		if strings.HasPrefix(line, "@@") {
			started = true
			if i := strings.Index(line[2:], "@@"); i >= 0 {
				line = line[:i+4]
			}
		}
		if started {
			out = append(out, line)
		}
	}
	return strings.Join(out, "\n")
}

func TestPatchesMatchGit(t *testing.T) {
	g := newGitRepo(t)
	numbered := func(n int) string {
		var b strings.Builder
		for i := 1; i <= n; i++ {
			b.WriteString("line " + strconv.Itoa(i) + "\n")
		}
		return b.String()
	}
	replace := func(content string, edits map[string]string) string {
		for from, to := range edits {
			content = strings.Replace(content, from+"\n", to, 1)
		}
		return content
	}
	base := numbered(40)
	cases := map[string][2]string{
		"one change":                       {base, replace(base, map[string]string{"line 20": "changed\n"})},
		"two close changes (one hunk)":     {base, replace(base, map[string]string{"line 20": "changed\n", "line 26": "again\n"})},
		"two far changes (two hunks)":      {base, replace(base, map[string]string{"line 5": "changed\n", "line 35": "again\n"})},
		"a change at the start":            {base, replace(base, map[string]string{"line 1": "first\n"})},
		"a change at the end":              {base, replace(base, map[string]string{"line 40": "last\n"})},
		"a deletion":                       {base, replace(base, map[string]string{"line 10": ""})},
		"an insertion":                     {base, replace(base, map[string]string{"line 10": "line 10\nnew\n"})},
		"gap of six lines (one hunk)":      {base, replace(base, map[string]string{"line 10": "x\n", "line 17": "y\n"})},
		"gap of seven lines (two hunks)":   {base, replace(base, map[string]string{"line 10": "x\n", "line 18": "y\n"})},
		"no newline at the end":            {"a\nb\nc\n", "a\nb\nc"},
		"added file with no final newline": {"", "only"},
		"short file":                       {"a\n", "b\n"},
	}
	for name, c := range cases {
		at := day(1)
		mk := func(content string) string {
			files := map[string]string{}
			if content != "" || name == "added file with no final newline" {
				files["f"] = content
			}
			return g.commit(&gitmodel.Commit{Files: files, Tree: gitmodel.TreeSHA(files), Author: sig("a", at), Committer: sig("a", at), Message: "m"}, nil)
		}
		oldSHA, newSHA := mk(c[0]), mk(c[1])
		want := stripHeadings(g.run(nil, "diff", "--no-renames", "--diff-algorithm=minimal", "-U3", oldSHA, newSHA, "--", "f"))
		var got string
		oldFiles, newFiles := map[string]string{"f": c[0]}, map[string]string{"f": c[1]}
		if c[0] == "" {
			oldFiles = nil
		}
		for _, d := range gitmodel.DiffTrees(oldFiles, newFiles) {
			got = d.Patch()
		}
		if got != want {
			t.Errorf("%s:\ntwin:\n%s\ngit:\n%s", name, got, want)
		}
	}
}

func TestMergeBaseMatchesGit(t *testing.T) {
	g := newGitRepo(t)
	s := gitmodel.NewStore()
	gitOf := map[string]string{}
	push := func(branch, from string, sp gitmodel.CommitSpec) *gitmodel.Commit {
		c := record(t, s, branch, from, false, sp)[0]
		parents := make([]string, 0, len(c.Parents))
		for _, p := range c.Parents {
			parents = append(parents, gitOf[p])
		}
		gitOf[c.SHA] = g.commit(c, parents)
		return c
	}
	a := push("main", "", spec("a", day(1), "root", "f", "1\n"))
	b := push("topic", "main", spec("a", day(2), "t1", "g", "1\n"))
	c := push("main", "", spec("a", day(3), "m1", "h", "1\n"))
	d := push("topic", "", spec("a", day(4), "t2", "i", "1\n"))
	e := push("other", "topic", spec("a", day(5), "o1", "j", "1\n"))
	for _, pair := range [][2]*gitmodel.Commit{{c, d}, {a, d}, {d, e}, {b, e}, {c, e}, {c, c}} {
		want := strings.TrimSpace(g.run(nil, "merge-base", gitOf[pair[0].SHA], gitOf[pair[1].SHA]))
		got, ok := s.MergeBase(pair[0].SHA, pair[1].SHA)
		if !ok || gitOf[got] != want {
			t.Errorf("merge base of %s and %s: twin %s, git %s", pair[0].Message, pair[1].Message, gitOf[got], want)
		}
	}
	// And the commits between, against git's own list, oldest first.
	want := strings.Fields(g.run(nil, "rev-list", "--reverse", "--topo-order", gitOf[c.SHA]+".."+gitOf[e.SHA]))
	between := s.Between(c.SHA, e.SHA)
	got := make([]string, 0, len(between))
	for _, sha := range between {
		got = append(got, gitOf[sha])
	}
	if !slices.Equal(got, want) {
		t.Errorf("between: twin %v, git %v", got, want)
	}
}
