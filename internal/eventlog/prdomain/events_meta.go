package prdomain

import (
	"fmt"

	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog"
	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog/orgdomain"
)

// PRReadyForReview is the author, or someone with write, marking a draft pull
// request ready.
type PRReadyForReview struct {
	Repo   string `json:"repo"`
	Number int    `json:"number"`
}

// EventType implements eventlog.Payload.
func (PRReadyForReview) EventType() eventlog.Type { return TypePRReadyForReview }

func (p PRReadyForReview) check(d *Domain, ev eventlog.Event) error {
	a, pr, err := d.pullAccess(ev, p.Repo, p.Number, orgdomain.Read)
	if err != nil {
		return err
	}
	if err := a.authorOrWrite(pr.issue, ev, "mark it ready"); err != nil {
		return err
	}
	if !pr.draft {
		return fmt.Errorf("%w: #%d is not a draft", eventlog.ErrInvalid, p.Number)
	}
	return nil
}

func (p PRReadyForReview) apply(d *Domain, _ eventlog.Event) {
	d.state(p.Repo).prs[p.Number].draft = false
}

// PRConvertedToDraft is the author, or someone with write, converting a pull
// request back to a draft. A merged pull request can't be.
type PRConvertedToDraft struct {
	Repo   string `json:"repo"`
	Number int    `json:"number"`
}

// EventType implements eventlog.Payload.
func (PRConvertedToDraft) EventType() eventlog.Type { return TypePRConvertedToDraft }

func (p PRConvertedToDraft) check(d *Domain, ev eventlog.Event) error {
	a, pr, err := d.pullAccess(ev, p.Repo, p.Number, orgdomain.Read)
	if err != nil {
		return err
	}
	if err := a.authorOrWrite(pr.issue, ev, "convert it to a draft"); err != nil {
		return err
	}
	switch {
	case pr.draft:
		return fmt.Errorf("%w: #%d is already a draft", eventlog.ErrInvalid, p.Number)
	case pr.state == Merged:
		return fmt.Errorf("%w: #%d is merged", eventlog.ErrNotAllowed, p.Number)
	}
	return nil
}

func (p PRConvertedToDraft) apply(d *Domain, _ eventlog.Event) {
	d.state(p.Repo).prs[p.Number].draft = true
}

// checkPerson requires login to be a user who can see the repository, which
// is who can be assigned or asked to review (believed: GitHub's rule is read
// on a public repository and collaborator on a private one; the twin uses
// read on both, as an organisation member with the base permission can be
// assigned).
func (d *Domain) checkPerson(login, repo string) error {
	if !d.org.ActorExists(login) || login == orgdomain.HarnessActor || d.org.IsBot(login) {
		return fmt.Errorf("%w: user %q", eventlog.ErrReference, login)
	}
	if !d.org.CanRead(login, repo) {
		return fmt.Errorf("%w: %q can't see %s", eventlog.ErrNotAllowed, login, repo)
	}
	return nil
}

// PRReviewRequested is someone with write asking a user to review (users
// only: teams are not modelled). The author can't be asked to review their own
// pull request.
type PRReviewRequested struct {
	Repo     string `json:"repo"`
	Number   int    `json:"number"`
	Reviewer string `json:"reviewer"`
}

// EventType implements eventlog.Payload.
func (PRReviewRequested) EventType() eventlog.Type { return TypePRReviewRequested }

func (p PRReviewRequested) check(d *Domain, ev eventlog.Event) error {
	_, pr, err := d.pullAccess(ev, p.Repo, p.Number, orgdomain.Write)
	if err != nil {
		return err
	}
	if err := d.checkPerson(p.Reviewer, p.Repo); err != nil {
		return err
	}
	if pr.isAuthor(p.Reviewer) {
		return fmt.Errorf("%w: %q wrote #%d", eventlog.ErrInvalid, p.Reviewer, p.Number)
	}
	if pr.requested[fold(p.Reviewer)] {
		return fmt.Errorf("%w: %q is already asked to review #%d", eventlog.ErrExists, p.Reviewer, p.Number)
	}
	return nil
}

func (p PRReviewRequested) apply(d *Domain, _ eventlog.Event) {
	d.state(p.Repo).prs[p.Number].requested[fold(p.Reviewer)] = true
}

// PRReviewRequestRemoved is someone with write withdrawing a review request.
type PRReviewRequestRemoved struct {
	Repo     string `json:"repo"`
	Number   int    `json:"number"`
	Reviewer string `json:"reviewer"`
}

// EventType implements eventlog.Payload.
func (PRReviewRequestRemoved) EventType() eventlog.Type { return TypePRReviewRequestRemoved }

func (p PRReviewRequestRemoved) check(d *Domain, ev eventlog.Event) error {
	_, pr, err := d.pullAccess(ev, p.Repo, p.Number, orgdomain.Write)
	if err != nil {
		return err
	}
	if !pr.requested[fold(p.Reviewer)] {
		return fmt.Errorf("%w: %q is not asked to review #%d", eventlog.ErrReference, p.Reviewer, p.Number)
	}
	return nil
}

func (p PRReviewRequestRemoved) apply(d *Domain, _ eventlog.Event) {
	delete(d.state(p.Repo).prs[p.Number].requested, fold(p.Reviewer))
}

// HeadRefDeleted is someone with write deleting a pull request's head branch,
// as the "delete branch" button does after a merge. The pull request keeps
// the head commit. It is not a core field but a timeline event that bumps
// updatedAt (observed), so it is a cause. Every other open pull request from
// the same branch is frozen too, as it would lose its head: in this
// repository and, when it is a fork, upstream in its network (believed:
// GitHub's upstream pull request shows its head deleted). Deleting a head
// branch in a fork (which needs write on the fork) through the upstream pull
// request is not modelled, so it is refused.
type HeadRefDeleted struct {
	Repo   string `json:"repo"`
	Number int    `json:"number"`
}

// EventType implements eventlog.Payload.
func (HeadRefDeleted) EventType() eventlog.Type { return TypeHeadRefDeleted }

func (p HeadRefDeleted) check(d *Domain, ev eventlog.Event) error {
	a, pr, err := d.pullAccess(ev, p.Repo, p.Number, orgdomain.Write)
	if err != nil {
		return err
	}
	if pr.cross() {
		return fmt.Errorf("%w: #%d's head is in the fork %s; deleting it is not modelled", eventlog.ErrInvalid, p.Number, pr.headRepo)
	}
	if _, ok := d.git(a.rs).Tip(pr.head); !ok {
		return fmt.Errorf("%w: head branch %q of #%d is already gone", eventlog.ErrInvalid, pr.head, p.Number)
	}
	if pr.head == a.info.DefaultBranch {
		return fmt.Errorf("%w: %q is the default branch", eventlog.ErrNotAllowed, pr.head)
	}
	return nil
}

func (p HeadRefDeleted) apply(d *Domain, _ eventlog.Event) {
	rs := d.state(p.Repo)
	pr := rs.prs[p.Number]
	// Every pull request from the branch, here or upstream of this fork, as
	// the projection does.
	for base, other := range d.branchPulls(p.Repo, pr.head) {
		if other.headDeleted {
			continue
		}
		if other.state == Open {
			d.freezeHead(base, other)
		}
		other.headDeleted = true
	}
	d.git(rs).DeleteBranch(pr.head)
}

// freezeHead pins an open pull request's head commit, leaving its merge base to
// follow the base branch.
func (d *Domain) freezeHead(rs *repoState, pr *pull) {
	if head, _, ok := d.span(rs, pr); ok {
		pr.frozenHead = head
	}
}
