// Package gitmodel is the small piece of git the pull request domain needs:
// commits with real SHAs, the trees they hold, branches, ancestry, merge
// bases, line diffs and merges. It is pure and knows nothing about GitHub.
//
// The twin keeps commits as data (docs/domain-pull-requests.md "Commits on a
// PR") until the git cards write real repositories (AGENTS.md "Git"). It
// hashes them the way git does, so a SHA the twin reports is the one a clone
// will show, and a test checks that against the real git binary. Dates come
// from the caller, never the clock: a commit pushed today can be years old.
//
// The pull request domain's validation index and the projection both use a
// Store, so there is one implementation of what a push, a merge base or a
// merge is.
package gitmodel

import (
	"crypto/sha1" //nolint:gosec // G505: git object IDs are SHA-1; this is not a security use
	"encoding/hex"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Sentinel errors.
var (
	// ErrIdentity means a name or email can't be written into a commit.
	ErrIdentity = errors.New("invalid git identity")
	// ErrChange means a file change is invalid: a bad path, the same path
	// twice, or a delete of a file the commit's parent doesn't have.
	ErrChange = errors.New("invalid file change")
	// ErrBranch means a branch operation can't be done: a missing branch, a
	// new branch with nothing to start from, a push that isn't a fast-forward
	// and wasn't forced.
	ErrBranch = errors.New("invalid branch operation")
	// ErrCommit means a commit isn't in the store.
	ErrCommit = errors.New("unknown commit")
)

// Identity is a git name and email.
type Identity struct {
	Name  string
	Email string
}

// Valid reports whether the identity can be written into a commit: git
// refuses an empty name and strips angle brackets and newlines, so the twin
// refuses them rather than hash something else.
func (i Identity) Valid() error {
	for _, s := range []string{i.Name, i.Email} {
		if s == "" || strings.ContainsAny(s, "<>\n\x00") {
			return fmt.Errorf("%w: %q <%q>", ErrIdentity, i.Name, i.Email)
		}
	}
	return nil
}

// NoReplyEmail is the address GitHub gives an account that keeps its email
// private: "<id>+<login>@users.noreply.github.com" (docs/test-org.md).
func NoReplyEmail(accountID int64, login string) string {
	return strconv.FormatInt(accountID, 10) + "+" + login + "@users.noreply.github.com"
}

// Signature is an identity at a moment. When keeps its zone, which is part
// of the commit's hash.
type Signature struct {
	Identity
	When time.Time
}

func (s Signature) line() string {
	_, offset := s.When.Zone()
	sign := '+'
	if offset < 0 {
		sign, offset = '-', -offset
	}
	return fmt.Sprintf("%s <%s> %d %c%02d%02d", s.Name, s.Email, s.When.Unix(), sign, offset/3600, offset%3600/60)
}

// Commit is a git commit with the whole tree it points at. Files is path to
// content for every file in the tree; it is shared and must not be changed.
type Commit struct {
	SHA       string
	Tree      string
	Parents   []string
	Author    Signature
	Committer Signature
	// Message has no trailing newline.
	Message string
	Files   map[string]string
}

// Change is a file written or deleted by a commit, relative to its first
// parent's tree.
type Change struct {
	Path    string
	Content string
	Delete  bool
}

// CommitSpec is what a push says about one commit: its message, who and when,
// and the files it changes. Its parents come from where it is pushed.
type CommitSpec struct {
	Message   string
	Author    Signature
	Committer Signature
	Changes   []Change
}

// ValidPath reports whether p is a path git can store: relative, no empty,
// "." or ".." segments, no NUL.
func ValidPath(p string) bool {
	if p == "" || strings.ContainsRune(p, 0) || strings.HasPrefix(p, "/") || strings.HasSuffix(p, "/") {
		return false
	}
	for seg := range strings.SplitSeq(p, "/") {
		if seg == "" || seg == "." || seg == ".." || seg == ".git" {
			return false
		}
	}
	return true
}

// newCommit builds a commit on parents (the first parent's tree is
// parentFiles) with the changes applied, and hashes it.
func newCommit(parents []string, parentFiles map[string]string, spec CommitSpec) (*Commit, error) {
	if err := spec.Author.Valid(); err != nil {
		return nil, err
	}
	if err := spec.Committer.Valid(); err != nil {
		return nil, err
	}
	files := make(map[string]string, len(parentFiles)+len(spec.Changes))
	maps.Copy(files, parentFiles)
	touched := map[string]bool{}
	for _, ch := range spec.Changes {
		if !ValidPath(ch.Path) {
			return nil, fmt.Errorf("%w: path %q", ErrChange, ch.Path)
		}
		if touched[ch.Path] {
			return nil, fmt.Errorf("%w: %q changed twice in one commit", ErrChange, ch.Path)
		}
		touched[ch.Path] = true
		if ch.Delete {
			if _, ok := files[ch.Path]; !ok {
				return nil, fmt.Errorf("%w: %q is deleted but the commit's parent has no such file", ErrChange, ch.Path)
			}
			delete(files, ch.Path)
			continue
		}
		files[ch.Path] = ch.Content
	}
	return finish(parents, files, spec.Author, spec.Committer, spec.Message), nil
}

// finish hashes a commit whose tree is already computed.
func finish(parents []string, files map[string]string, author, committer Signature, message string) *Commit {
	c := &Commit{
		Tree: TreeSHA(files), Parents: append([]string(nil), parents...),
		Author: author, Committer: committer, Message: strings.TrimRight(message, "\n"), Files: files,
	}
	c.SHA = c.hash()
	return c
}

func (c *Commit) hash() string {
	var b strings.Builder
	b.WriteString("tree " + c.Tree + "\n")
	for _, p := range c.Parents {
		b.WriteString("parent " + p + "\n")
	}
	b.WriteString("author " + c.Author.line() + "\n")
	b.WriteString("committer " + c.Committer.line() + "\n\n")
	b.WriteString(c.Message + "\n")
	return objectSHA("commit", []byte(b.String()))
}

// RootCommit is the initial commit GitHub makes when a repository is created
// with a README: one file, README.md, "# name" and the description if there
// is one (believed: GitHub's wording), with no parent, authored and committed
// by the creator when it was created.
func RootCommit(name, description string, who Signature) *Commit {
	readme := "# " + name + "\n"
	if description != "" {
		readme += "\n" + description + "\n"
	}
	return finish(nil, map[string]string{"README.md": readme}, who, who, "Initial commit")
}

func objectSHA(kind string, body []byte) string {
	h := sha1.New() //nolint:gosec // G401: git object IDs are SHA-1
	h.Write([]byte(kind + " " + strconv.Itoa(len(body)) + "\x00"))
	h.Write(body)
	return hex.EncodeToString(h.Sum(nil))
}

// BlobSHA is the git object ID of a file's content.
func BlobSHA(content string) string { return objectSHA("blob", []byte(content)) }

// TreeSHA is the git object ID of the root tree holding files (path to
// content), with directories as nested trees. The empty tree is git's.
func TreeSHA(files map[string]string) string {
	return treeSHA(files, "")
}

// treeSHA hashes the tree for the paths under prefix (which ends in "/" or is
// empty).
func treeSHA(files map[string]string, prefix string) string {
	type entry struct {
		name string
		dir  bool
		sha  string
	}
	var entries []entry
	dirs := map[string]bool{}
	for p, content := range files {
		rest, ok := strings.CutPrefix(p, prefix)
		if !ok {
			continue
		}
		if dir, _, isDir := strings.Cut(rest, "/"); isDir {
			if !dirs[dir] {
				dirs[dir] = true
				entries = append(entries, entry{name: dir, dir: true, sha: treeSHA(files, prefix+dir+"/")})
			}
			continue
		}
		entries = append(entries, entry{name: rest, sha: BlobSHA(content)})
	}
	key := func(e entry) string {
		if e.dir {
			return e.name + "/" // git sorts a directory as if its name ended in a slash
		}
		return e.name
	}
	slices.SortFunc(entries, func(a, b entry) int { return strings.Compare(key(a), key(b)) })
	var body []byte
	for _, e := range entries {
		mode := "100644"
		if e.dir {
			mode = "40000"
		}
		raw, err := hex.DecodeString(e.sha)
		if err != nil {
			panic(err) // e.sha came from hex.EncodeToString
		}
		body = append(body, mode+" "+e.name+"\x00"...)
		body = append(body, raw...)
	}
	return objectSHA("tree", body)
}
