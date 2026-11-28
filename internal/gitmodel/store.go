package gitmodel

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"
)

// Store is one repository's commits and branches. Reads and plans never
// change it; the caller records a plan with Add and SetBranch, so a domain's
// Check can plan a push without changing anything.
type Store struct {
	commits  map[string]*Commit
	branches map[string]string
	// anc memoises ancestors: a commit's parents never change, so its
	// ancestors don't, until a commit is added that one was waiting for.
	anc map[string]map[string]bool
}

// NewStore returns an empty store.
func NewStore() *Store {
	return &Store{commits: map[string]*Commit{}, branches: map[string]string{}, anc: map[string]map[string]bool{}}
}

// Add records a commit. Its parents must already be there.
func (s *Store) Add(c *Commit) {
	s.commits[c.SHA] = c
	clear(s.anc)
}

// SetBranch points a branch at a commit, creating it if need be.
func (s *Store) SetBranch(name, sha string) { s.branches[name] = sha }

// DeleteBranch removes a branch; its commits stay (as in git, until a gc).
func (s *Store) DeleteBranch(name string) { delete(s.branches, name) }

// Commit returns a commit by SHA.
func (s *Store) Commit(sha string) (*Commit, bool) {
	c, ok := s.commits[sha]
	return c, ok
}

// Tip returns the commit a branch points at.
func (s *Store) Tip(branch string) (*Commit, bool) {
	sha, ok := s.branches[branch]
	if !ok {
		return nil, false
	}
	c, ok := s.commits[sha]
	return c, ok
}

// Branches lists the branch names, sorted.
func (s *Store) Branches() []string { return slices.Sorted(maps.Keys(s.branches)) }

// Commits lists every commit's SHA, sorted.
func (s *Store) Commits() []string { return slices.Sorted(maps.Keys(s.commits)) }

// Empty reports whether the store has no branches.
func (s *Store) Empty() bool { return len(s.branches) == 0 }

// PlanPush plans pushing commits to a branch and returns them, oldest first,
// without recording them. The first commit's parent is where the branch is:
//
//   - an existing branch is fast-forwarded, and from must be empty;
//   - an existing branch with force is reset onto the tip of from, which
//     replaces whatever it held (a force push, as after a rebase);
//   - a new branch starts at the tip of from;
//   - a new branch in a repository with no branches, and no from, starts
//     with a commit that has no parent.
func (s *Store) PlanPush(branch, from string, force bool, specs []CommitSpec) ([]*Commit, error) {
	parent, err := s.pushParent(branch, from, force)
	if err != nil {
		return nil, err
	}
	var parents []string
	var files map[string]string
	if parent != nil { // nil: the first commit of a repository with no history
		parents, files = []string{parent.SHA}, parent.Files
	}
	out := make([]*Commit, 0, len(specs))
	for i, spec := range specs {
		c, err := newCommit(parents, files, spec)
		if err != nil {
			return nil, fmt.Errorf("commit %d: %w", i+1, err)
		}
		out = append(out, c)
		parents, files = []string{c.SHA}, c.Files
	}
	return out, nil
}

// pushParent is the commit a push builds on. It is nil, with no error, only
// for the first push to a repository with no branches, which has no parent.
func (s *Store) pushParent(branch, from string, force bool) (*Commit, error) {
	_, exists := s.branches[branch]
	switch {
	case exists && !force && from != "":
		return nil, fmt.Errorf("%w: %q exists, so a push to it fast-forwards and takes no from (use force to reset it)", ErrBranch, branch)
	case exists && !force:
		tip, _ := s.Tip(branch)
		return tip, nil
	case exists && from == "":
		return nil, fmt.Errorf("%w: a forced push to %q needs a from branch to reset onto", ErrBranch, branch)
	case !exists && force:
		return nil, fmt.Errorf("%w: %q doesn't exist, so there is nothing to force", ErrBranch, branch)
	case from != "":
		tip, ok := s.Tip(from)
		if !ok {
			return nil, fmt.Errorf("%w: branch %q to start from doesn't exist", ErrBranch, from)
		}
		return tip, nil
	case s.Empty():
		return nil, nil //nolint:nilnil // the first push of an empty repository has no parent commit, and that is not an error
	}
	return nil, fmt.Errorf("%w: new branch %q needs a from branch to start at", ErrBranch, branch)
}

// ancestors is the set of SHAs reachable from sha through parents, sha
// included.
//
// The result is shared: callers must not change it.
func (s *Store) ancestors(sha string) map[string]bool {
	if m, ok := s.anc[sha]; ok {
		return m
	}
	m := s.walk(sha)
	s.anc[sha] = m
	return m
}

func (s *Store) walk(sha string) map[string]bool {
	seen := map[string]bool{}
	stack := []string{sha}
	for len(stack) > 0 {
		cur := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if seen[cur] {
			continue
		}
		seen[cur] = true
		if c, ok := s.commits[cur]; ok {
			stack = append(stack, c.Parents...)
		}
	}
	return seen
}

// IsAncestor reports whether a is reachable from b (a commit is its own
// ancestor).
func (s *Store) IsAncestor(a, b string) bool { return s.ancestors(b)[a] }

// MergeBase is the best common ancestor of two commits: a common ancestor
// that isn't an ancestor of another. If there are several (a criss-cross
// merge), the latest by committer date, then the smallest SHA (believed: git's
// choice among them is not settled). The second result is false if the
// histories share nothing.
func (s *Store) MergeBase(a, b string) (string, bool) {
	inA, inB := s.ancestors(a), s.ancestors(b)
	var common []string
	for sha := range inA {
		if inB[sha] {
			common = append(common, sha)
		}
	}
	if len(common) == 0 {
		return "", false
	}
	dominated := map[string]bool{}
	for _, c := range common {
		for sha := range s.ancestors(c) {
			if sha != c {
				dominated[sha] = true
			}
		}
	}
	var best []string
	for _, c := range common {
		if !dominated[c] {
			best = append(best, c)
		}
	}
	slices.SortFunc(best, func(x, y string) int {
		if c := s.when(y).Compare(s.when(x)); c != 0 {
			return c
		}
		return strings.Compare(x, y)
	})
	return best[0], true
}

func (s *Store) when(sha string) time.Time {
	if c, ok := s.commits[sha]; ok {
		return c.Committer.When
	}
	return time.Time{}
}

// Between lists the commits reachable from head and not from base, oldest
// first: parents before children, and among the commits that could come next,
// the earliest committer date, then the smallest SHA (believed: GitHub orders
// a PR's commits by topology and then date, docs/domain-pull-requests.md).
func (s *Store) Between(base, head string) []string {
	exclude := s.ancestors(base)
	in := map[string]bool{}
	for sha := range s.ancestors(head) {
		if !exclude[sha] {
			in[sha] = true
		}
	}
	var out []string
	emitted := map[string]bool{}
	for len(out) < len(in) {
		var ready []string
		for sha := range in {
			if emitted[sha] {
				continue
			}
			c := s.commits[sha]
			ok := true
			if c != nil {
				for _, p := range c.Parents {
					if in[p] && !emitted[p] {
						ok = false
					}
				}
			}
			if ok {
				ready = append(ready, sha)
			}
		}
		slices.SortFunc(ready, func(x, y string) int {
			if c := s.when(x).Compare(s.when(y)); c != 0 {
				return c
			}
			return strings.Compare(x, y)
		})
		out = append(out, ready[0])
		emitted[ready[0]] = true
	}
	return out
}

// MergeMethod is how a pull request is merged.
type MergeMethod string

// Merge methods, as REST's merge_method.
const (
	MergeCommit MergeMethod = "merge"
	Squash      MergeMethod = "squash"
	Rebase      MergeMethod = "rebase"
)

// Valid reports whether m is one of the three.
func (m MergeMethod) Valid() bool { return m == MergeCommit || m == Squash || m == Rebase }

// MergeSpec is what a merge needs to know.
type MergeSpec struct {
	Method MergeMethod
	// Base and Head are the tips of the two branches.
	Base, Head string
	// Number, Title and Body are the pull request's, and HeadLabel is
	// "owner/branch" for a merge commit's message.
	Number    int
	Title     string
	Body      string
	HeadLabel string
	// Author is the pull request's author, who authors a squashed commit.
	Author Identity
	// Merger is who merged it and when: the committer of everything made.
	Merger Signature
}

// PlanMerge plans merging head into base and returns the commits it makes,
// oldest first; the last is the new tip of base. The result's tree is base's
// with head's changes since the merge base applied, head winning where both
// changed the same file: the twin detects no conflicts (a seeded
// mergeability event stands in, docs/domain-pull-requests.md "Mergeability").
//
//   - merge makes one commit with parents base and head;
//   - squash makes one commit on base, authored by the PR's author, titled
//     "title (#n)" (believed: GitHub's default for the squash title);
//   - rebase replays each of the PR's commits on base, keeping its author and
//     message, committed by the merger now.
func (s *Store) PlanMerge(spec MergeSpec) ([]*Commit, error) {
	if !spec.Method.Valid() {
		return nil, fmt.Errorf("%w: merge method %q", ErrBranch, spec.Method)
	}
	base, ok := s.commits[spec.Base]
	if !ok {
		return nil, fmt.Errorf("%w: base %s", ErrCommit, spec.Base)
	}
	head, ok := s.commits[spec.Head]
	if !ok {
		return nil, fmt.Errorf("%w: head %s", ErrCommit, spec.Head)
	}
	if err := spec.Merger.Valid(); err != nil {
		return nil, err
	}
	switch spec.Method {
	case Rebase:
		return s.planRebase(spec, base)
	case Squash:
		files := s.mergedFiles(base, head)
		author := Signature{Identity: spec.Author, When: spec.Merger.When}
		msg := fmt.Sprintf("%s (#%d)", spec.Title, spec.Number)
		if spec.Body != "" {
			msg += "\n\n" + spec.Body
		}
		return []*Commit{finish([]string{base.SHA}, files, author, spec.Merger, msg)}, nil
	case MergeCommit:
		files := s.mergedFiles(base, head)
		msg := fmt.Sprintf("Merge pull request #%d from %s", spec.Number, spec.HeadLabel)
		if spec.Title != "" {
			msg += "\n\n" + spec.Title
		}
		return []*Commit{finish([]string{base.SHA, head.SHA}, files, spec.Merger, spec.Merger, msg)}, nil
	}
	return nil, fmt.Errorf("%w: merge method %q", ErrBranch, spec.Method)
}

// mergedFiles is base's tree with head's changes since their merge base.
func (s *Store) mergedFiles(base, head *Commit) map[string]string {
	var from map[string]string
	if mb, ok := s.MergeBase(base.SHA, head.SHA); ok {
		from = s.commits[mb].Files
	}
	return applyDiffs(base.Files, DiffTrees(from, head.Files), head.Files)
}

// applyDiffs applies the files in diffs to files, taking each one's content
// from target (a deleted file is absent from it).
func applyDiffs(files map[string]string, diffs []FileDiff, target map[string]string) map[string]string {
	out := maps.Clone(files)
	if out == nil {
		out = map[string]string{}
	}
	for _, d := range diffs {
		if content, ok := target[d.Path]; ok {
			out[d.Path] = content
		} else {
			delete(out, d.Path)
		}
	}
	return out
}

func (s *Store) planRebase(spec MergeSpec, base *Commit) ([]*Commit, error) {
	between := s.Between(spec.Base, spec.Head)
	out := make([]*Commit, 0, len(between))
	tip := base
	for _, sha := range between {
		c := s.commits[sha]
		var parentFiles map[string]string
		if len(c.Parents) > 0 {
			if p, ok := s.commits[c.Parents[0]]; ok {
				parentFiles = p.Files
			}
		}
		files := applyDiffs(tip.Files, DiffTrees(parentFiles, c.Files), c.Files)
		next := finish([]string{tip.SHA}, files, c.Author, spec.Merger, c.Message)
		out = append(out, next)
		tip = next
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("%w: nothing to rebase", ErrBranch)
	}
	return out, nil
}

// PullRange is the two commits a pull request spans: its head and the merge
// base of the head with the base branch. A closed pull request, or one whose
// head branch was deleted, is frozen at the commits it had (frozenHead, and
// frozenMergeBase if it was closed), which are empty while the pull request
// follows its branches. ok is false if a branch it needs is missing. The
// merge base is empty if the histories share nothing.
func (s *Store) PullRange(baseBranch, headBranch, frozenHead, frozenMergeBase string) (head, mergeBase string, ok bool) {
	head = frozenHead
	if head == "" {
		tip, found := s.Tip(headBranch)
		if !found {
			return "", "", false
		}
		head = tip.SHA
	}
	if frozenMergeBase != "" {
		return head, frozenMergeBase, true
	}
	base, found := s.Tip(baseBranch)
	if !found {
		return "", "", false
	}
	mergeBase, _ = s.MergeBase(base.SHA, head)
	return head, mergeBase, true
}

// DiffRange is the changes from the merge base to head: a pull request's
// changed files. An empty merge base is an empty tree.
func (s *Store) DiffRange(mergeBase, head string) []FileDiff {
	var oldFiles map[string]string
	if c, ok := s.commits[mergeBase]; ok {
		oldFiles = c.Files
	}
	h, ok := s.commits[head]
	if !ok {
		return nil
	}
	return DiffTrees(oldFiles, h.Files)
}
