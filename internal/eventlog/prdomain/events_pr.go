package prdomain

import (
	"fmt"
	"time"

	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog"
	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog/orgdomain"
	"github.com/jay-aye-see-kay/digital-twins/internal/gitmodel"
)

// Event types for a pull request's own life.
const (
	TypePROpened               eventlog.Type = "pr_opened"
	TypePREdited               eventlog.Type = "pr_edited"
	TypePRClosed               eventlog.Type = "pr_closed"
	TypePRReopened             eventlog.Type = "pr_reopened"
	TypePRMerged               eventlog.Type = "pr_merged"
	TypePRReadyForReview       eventlog.Type = "pr_ready_for_review"
	TypePRConvertedToDraft     eventlog.Type = "pr_converted_to_draft"
	TypePRLabeled              eventlog.Type = "pr_labeled"
	TypePRUnlabeled            eventlog.Type = "pr_unlabeled"
	TypePRMilestoned           eventlog.Type = "pr_milestoned"
	TypePRDemilestoned         eventlog.Type = "pr_demilestoned"
	TypePRAssigned             eventlog.Type = "pr_assigned"
	TypePRUnassigned           eventlog.Type = "pr_unassigned"
	TypePRReviewRequested      eventlog.Type = "pr_review_requested"
	TypePRReviewRequestRemoved eventlog.Type = "pr_review_request_removed"
	TypePRLocked               eventlog.Type = "pr_locked"
	TypePRUnlocked             eventlog.Type = "pr_unlocked"
	TypeHeadRefDeleted         eventlog.Type = "head_ref_deleted"
	TypeMergeabilityCalculated eventlog.Type = "mergeability_calculated"
)

// PROpened is someone opening a pull request from a branch of the repository
// into another. It needs read on the repository and, for a head in the
// repository itself, write (docs/domain-pull-requests.md; a head in a fork is
// not modelled yet). The head must have commits the base doesn't, as GitHub
// refuses a pull request with "No commits between" the branches, and no open
// pull request may already join the two. The number is the repository's next.
type PROpened struct {
	Repo  string `json:"repo"`
	Title string `json:"title"`
	Body  string `json:"body,omitempty"`
	Base  string `json:"base"`
	Head  string `json:"head"`
	Draft bool   `json:"draft,omitempty"`
}

// EventType implements eventlog.Payload.
func (PROpened) EventType() eventlog.Type { return TypePROpened }

func (p PROpened) check(d *Domain, ev eventlog.Event) error {
	a, err := d.repoAccess(ev, p.Repo, orgdomain.Write) // believed: write, because the head is in the repository
	if err != nil {
		return err
	}
	if p.Title == "" {
		return fmt.Errorf("%w: a pull request needs a title", eventlog.ErrInvalid)
	}
	if err := validBranch(p.Base); err != nil {
		return err
	}
	if err := validBranch(p.Head); err != nil {
		return err
	}
	if p.Base == p.Head {
		return fmt.Errorf("%w: the head and the base are both %q", eventlog.ErrInvalid, p.Base)
	}
	g := d.git(a.rs)
	base, ok := g.Tip(p.Base)
	if !ok {
		return fmt.Errorf("%w: base branch %q in %s", eventlog.ErrReference, p.Base, p.Repo)
	}
	head, ok := g.Tip(p.Head)
	if !ok {
		return fmt.Errorf("%w: head branch %q in %s", eventlog.ErrReference, p.Head, p.Repo)
	}
	if mb, _ := g.MergeBase(base.SHA, head.SHA); len(g.Between(mb, head.SHA)) == 0 {
		return fmt.Errorf("%w: no commits between %s and %s", eventlog.ErrInvalid, p.Base, p.Head)
	}
	return a.rs.checkNoOpenPull(p.Base, p.Head, 0)
}

// checkNoOpenPull refuses a second open pull request from head into base.
// except is a pull request to ignore (the one being reopened or edited).
func (rs *repoState) checkNoOpenPull(base, head string, except int) error {
	for n, pr := range rs.prs {
		if n != except && pr.state == Open && pr.base == base && pr.head == head {
			return fmt.Errorf("%w: pull request #%d from %s into %s is open", eventlog.ErrExists, n, head, base)
		}
	}
	return nil
}

func (p PROpened) apply(d *Domain, ev eventlog.Event) {
	rs := d.state(p.Repo)
	rs.prs[rs.nextNumber] = &pull{
		number: rs.nextNumber, author: ev.Actor, state: Open, draft: p.Draft, title: p.Title, body: p.Body, base: p.Base, head: p.Head,
		labels: map[string]bool{}, assignees: map[string]bool{}, requested: map[string]bool{},
		issueCmts: map[int64]*issueComment{}, reviews: map[int64]*review{}, reviewCmts: map[int64]*reviewComment{},
		threads: map[int64]*thread{}, reactions: map[reactionKey]bool{},
	}
	rs.nextNumber++
}

// PREdited is the author, or someone with write, changing a pull request's
// title, body or base branch. Only set fields change.
type PREdited struct {
	Repo   string  `json:"repo"`
	Number int     `json:"number"`
	Title  *string `json:"title,omitempty"`
	Body   *string `json:"body,omitempty"`
	Base   *string `json:"base,omitempty"`
}

// EventType implements eventlog.Payload.
func (PREdited) EventType() eventlog.Type { return TypePREdited }

func (p PREdited) check(d *Domain, ev eventlog.Event) error {
	a, pr, err := d.pullAccess(ev, p.Repo, p.Number, orgdomain.Read)
	if err != nil {
		return err
	}
	if err := a.authorOrWrite(pr, ev, "edit it"); err != nil {
		return err
	}
	if p.Title == nil && p.Body == nil && p.Base == nil {
		return fmt.Errorf("%w: changes nothing", eventlog.ErrInvalid)
	}
	if p.Title != nil && *p.Title == "" {
		return fmt.Errorf("%w: a pull request needs a title", eventlog.ErrInvalid)
	}
	if p.Base != nil {
		return d.checkNewBase(a, pr, p)
	}
	return nil
}

// checkNewBase checks a change of base branch.
func (d *Domain) checkNewBase(a access, pr *pull, p PREdited) error {
	if pr.state == Merged {
		return fmt.Errorf("%w: #%d is merged, so its base can't change", eventlog.ErrNotAllowed, p.Number)
	}
	if err := validBranch(*p.Base); err != nil {
		return err
	}
	if *p.Base == pr.head {
		return fmt.Errorf("%w: the base can't be the head %q", eventlog.ErrInvalid, pr.head)
	}
	if _, ok := d.git(a.rs).Tip(*p.Base); !ok {
		return fmt.Errorf("%w: base branch %q in %s", eventlog.ErrReference, *p.Base, p.Repo)
	}
	if pr.state == Open {
		return a.rs.checkNoOpenPull(*p.Base, pr.head, p.Number)
	}
	return nil
}

func (p PREdited) apply(d *Domain, _ eventlog.Event) {
	pr := d.state(p.Repo).prs[p.Number]
	if p.Title != nil {
		pr.title = *p.Title
	}
	if p.Body != nil {
		pr.body = *p.Body
	}
	if p.Base != nil {
		pr.base = *p.Base
		// A closed pull request keeps the commits it was closed with.
	}
}

// PRClosed is the author, or someone with write, closing a pull request
// without merging it. The pull request is frozen at the commits it spans.
type PRClosed struct {
	Repo   string `json:"repo"`
	Number int    `json:"number"`
}

// EventType implements eventlog.Payload.
func (PRClosed) EventType() eventlog.Type { return TypePRClosed }

func (p PRClosed) check(d *Domain, ev eventlog.Event) error {
	a, pr, err := d.pullAccess(ev, p.Repo, p.Number, orgdomain.Read)
	if err != nil {
		return err
	}
	if err := a.authorOrWrite(pr, ev, "close it"); err != nil {
		return err
	}
	if pr.state != Open {
		return fmt.Errorf("%w: #%d is already %s", eventlog.ErrInvalid, p.Number, pr.state)
	}
	return nil
}

func (p PRClosed) apply(d *Domain, _ eventlog.Event) {
	rs := d.state(p.Repo)
	pr := rs.prs[p.Number]
	d.freeze(rs, pr)
	pr.state = Closed
}

// PRReopened is the author, or someone with write, reopening a closed pull
// request. A merged one can't be reopened, nor one whose head branch is gone
// (believed: GitHub's rules, from its UI), nor one that duplicates an open pull
// request.
type PRReopened struct {
	Repo   string `json:"repo"`
	Number int    `json:"number"`
}

// EventType implements eventlog.Payload.
func (PRReopened) EventType() eventlog.Type { return TypePRReopened }

func (p PRReopened) check(d *Domain, ev eventlog.Event) error {
	a, pr, err := d.pullAccess(ev, p.Repo, p.Number, orgdomain.Read)
	if err != nil {
		return err
	}
	if err := a.authorOrWrite(pr, ev, "reopen it"); err != nil {
		return err
	}
	switch {
	case pr.state == Merged:
		return fmt.Errorf("%w: #%d is merged and can't be reopened", eventlog.ErrNotAllowed, p.Number)
	case pr.state == Open:
		return fmt.Errorf("%w: #%d is already open", eventlog.ErrInvalid, p.Number)
	case pr.headDeleted:
		return fmt.Errorf("%w: #%d's head branch %q was deleted", eventlog.ErrNotAllowed, p.Number, pr.head)
	}
	if _, ok := d.git(a.rs).Tip(pr.head); !ok {
		return fmt.Errorf("%w: head branch %q in %s", eventlog.ErrReference, pr.head, p.Repo)
	}
	return a.rs.checkNoOpenPull(pr.base, pr.head, p.Number)
}

func (p PRReopened) apply(d *Domain, _ eventlog.Event) {
	pr := d.state(p.Repo).prs[p.Number]
	pr.state = Open
	pr.frozenHead, pr.frozenMergeBase = "", ""
}

// PRMerged is someone with write merging a pull request, by merge commit,
// squash or rebase. The twin makes the merge in git: base moves to the commit
// (or commits) it makes, whose tree is base's with the pull request's changes
// applied (gitmodel.Store.PlanMerge), and the merge commit's SHA is the new
// tip. It refuses a draft and one marked conflicting by a
// mergeability_calculated event. believed: it does not refuse a pull request
// whose review rule is unmet, which GitHub does for a non-admin on a protected
// branch; card 014 decides, with reviewDecision.
type PRMerged struct {
	Repo   string               `json:"repo"`
	Number int                  `json:"number"`
	Method gitmodel.MergeMethod `json:"method"`
}

// EventType implements eventlog.Payload.
func (PRMerged) EventType() eventlog.Type { return TypePRMerged }

func (p PRMerged) check(d *Domain, ev eventlog.Event) error {
	a, pr, err := d.pullAccess(ev, p.Repo, p.Number, orgdomain.Write)
	if err != nil {
		return err
	}
	if !p.Method.Valid() {
		return fmt.Errorf("%w: merge method %q (want merge, squash or rebase)", eventlog.ErrInvalid, p.Method)
	}
	switch {
	case pr.state != Open:
		return fmt.Errorf("%w: #%d is %s, not open", eventlog.ErrNotAllowed, p.Number, pr.state)
	case pr.draft:
		return fmt.Errorf("%w: #%d is a draft", eventlog.ErrNotAllowed, p.Number)
	case pr.conflict:
		return fmt.Errorf("%w: #%d has conflicts", eventlog.ErrNotAllowed, p.Number)
	}
	_, err = d.planMerge(a.rs, pr, p.Method, ev)
	return err
}

// planMerge plans the commits a merge makes, for check and apply alike.
func (d *Domain) planMerge(rs *repoState, pr *pull, method gitmodel.MergeMethod, ev eventlog.Event) ([]*gitmodel.Commit, error) {
	g := d.git(rs)
	base, ok := g.Tip(pr.base)
	if !ok {
		return nil, fmt.Errorf("%w: base branch %q in %s", eventlog.ErrReference, pr.base, rs.fullName)
	}
	head, _, ok := d.span(rs, pr)
	if !ok {
		return nil, fmt.Errorf("%w: head branch %q in %s", eventlog.ErrReference, pr.head, rs.fullName)
	}
	merger, ok := d.org.AccountID(ev.Actor)
	if !ok {
		return nil, fmt.Errorf("%w: %q has no account to merge as", eventlog.ErrNotAllowed, ev.Actor)
	}
	author, _ := d.org.AccountID(pr.author)
	owner, _, _ := orgdomain.SplitRepo(rs.fullName)
	return PlanMerge(g, MergeInput{
		Method: method, Base: base.SHA, Head: head, Number: pr.number, Title: pr.title, Body: pr.body,
		HeadLabel: owner + "/" + pr.head,
		Author:    ActorIdentity(pr.author, author), Merger: ActorIdentity(ev.Actor, merger), At: ev.At,
	})
}

// MergeInput is everything a merge needs beyond the repository's commits. The
// domain builds it from its index and the projection from its tables, and both
// call PlanMerge, so a merge makes the same commits in each.
type MergeInput struct {
	Method     gitmodel.MergeMethod
	Base, Head string // tips
	Number     int
	Title      string
	Body       string
	HeadLabel  string // "owner/branch"
	Author     gitmodel.Identity
	Merger     gitmodel.Identity
	At         time.Time
}

// PlanMerge plans merging a pull request: the commits it makes, oldest first,
// the last being base's new tip. See gitmodel.Store.PlanMerge for what each
// method makes.
func PlanMerge(g *gitmodel.Store, in MergeInput) ([]*gitmodel.Commit, error) {
	commits, err := g.PlanMerge(gitmodel.MergeSpec{
		Method: in.Method, Base: in.Base, Head: in.Head, Number: in.Number, Title: in.Title, Body: in.Body,
		HeadLabel: in.HeadLabel, Author: in.Author, Merger: gitmodel.Signature{Identity: in.Merger, When: in.At},
	})
	if err != nil {
		return nil, fmt.Errorf("%w: %w", eventlog.ErrInvalid, err)
	}
	return commits, nil
}

func (p PRMerged) apply(d *Domain, ev eventlog.Event) {
	rs := d.state(p.Repo)
	pr := rs.prs[p.Number]
	commits, err := d.planMerge(rs, pr, p.Method, ev)
	if err != nil {
		return // Check passed, so this does not happen
	}
	d.freeze(rs, pr) // the commits the pull request spans, before the merge moves the base
	g := d.git(rs)
	for _, c := range commits {
		g.Add(c)
	}
	g.SetBranch(pr.base, commits[len(commits)-1].SHA)
	pr.state = Merged
}
