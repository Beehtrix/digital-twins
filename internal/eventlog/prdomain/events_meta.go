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
	if err := a.authorOrWrite(pr, ev, "mark it ready"); err != nil {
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
	if err := a.authorOrWrite(pr, ev, "convert it to a draft"); err != nil {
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

// PRLabeled is someone with triage adding a label to a pull request. The
// label must exist (label_created).
type PRLabeled struct {
	Repo   string `json:"repo"`
	Number int    `json:"number"`
	Label  string `json:"label"`
}

// EventType implements eventlog.Payload.
func (PRLabeled) EventType() eventlog.Type { return TypePRLabeled }

func (p PRLabeled) check(d *Domain, ev eventlog.Event) error {
	a, pr, err := d.pullAccess(ev, p.Repo, p.Number, orgdomain.Triage)
	if err != nil {
		return err
	}
	if a.rs.labels[fold(p.Label)] == nil {
		return fmt.Errorf("%w: label %q in %s", eventlog.ErrReference, p.Label, p.Repo)
	}
	if pr.labels[fold(p.Label)] {
		return fmt.Errorf("%w: #%d already has label %q", eventlog.ErrExists, p.Number, p.Label)
	}
	return nil
}

func (p PRLabeled) apply(d *Domain, _ eventlog.Event) {
	d.state(p.Repo).prs[p.Number].labels[fold(p.Label)] = true
}

// PRUnlabeled is someone with triage taking a label off a pull request.
type PRUnlabeled struct {
	Repo   string `json:"repo"`
	Number int    `json:"number"`
	Label  string `json:"label"`
}

// EventType implements eventlog.Payload.
func (PRUnlabeled) EventType() eventlog.Type { return TypePRUnlabeled }

func (p PRUnlabeled) check(d *Domain, ev eventlog.Event) error {
	_, pr, err := d.pullAccess(ev, p.Repo, p.Number, orgdomain.Triage)
	if err != nil {
		return err
	}
	if !pr.labels[fold(p.Label)] {
		return fmt.Errorf("%w: #%d doesn't have label %q", eventlog.ErrReference, p.Number, p.Label)
	}
	return nil
}

func (p PRUnlabeled) apply(d *Domain, _ eventlog.Event) {
	delete(d.state(p.Repo).prs[p.Number].labels, fold(p.Label))
}

// PRMilestoned is someone with triage putting a pull request in a milestone
// (by its number), replacing any milestone it was in.
type PRMilestoned struct {
	Repo      string `json:"repo"`
	Number    int    `json:"number"`
	Milestone int    `json:"milestone"`
}

// EventType implements eventlog.Payload.
func (PRMilestoned) EventType() eventlog.Type { return TypePRMilestoned }

func (p PRMilestoned) check(d *Domain, ev eventlog.Event) error {
	a, pr, err := d.pullAccess(ev, p.Repo, p.Number, orgdomain.Triage)
	if err != nil {
		return err
	}
	if a.rs.milestones[p.Milestone] == nil {
		return fmt.Errorf("%w: milestone %d in %s", eventlog.ErrReference, p.Milestone, p.Repo)
	}
	if pr.milestone == p.Milestone {
		return fmt.Errorf("%w: #%d is already in milestone %d", eventlog.ErrExists, p.Number, p.Milestone)
	}
	return nil
}

func (p PRMilestoned) apply(d *Domain, _ eventlog.Event) {
	d.state(p.Repo).prs[p.Number].milestone = p.Milestone
}

// PRDemilestoned is someone with triage taking a pull request out of its
// milestone.
type PRDemilestoned struct {
	Repo   string `json:"repo"`
	Number int    `json:"number"`
}

// EventType implements eventlog.Payload.
func (PRDemilestoned) EventType() eventlog.Type { return TypePRDemilestoned }

func (p PRDemilestoned) check(d *Domain, ev eventlog.Event) error {
	_, pr, err := d.pullAccess(ev, p.Repo, p.Number, orgdomain.Triage)
	if err != nil {
		return err
	}
	if pr.milestone == 0 {
		return fmt.Errorf("%w: #%d is in no milestone", eventlog.ErrInvalid, p.Number)
	}
	return nil
}

func (p PRDemilestoned) apply(d *Domain, _ eventlog.Event) {
	d.state(p.Repo).prs[p.Number].milestone = 0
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

// PRAssigned is someone with triage assigning a user to a pull request.
type PRAssigned struct {
	Repo   string `json:"repo"`
	Number int    `json:"number"`
	User   string `json:"user"`
}

// EventType implements eventlog.Payload.
func (PRAssigned) EventType() eventlog.Type { return TypePRAssigned }

func (p PRAssigned) check(d *Domain, ev eventlog.Event) error {
	_, pr, err := d.pullAccess(ev, p.Repo, p.Number, orgdomain.Triage)
	if err != nil {
		return err
	}
	if err := d.checkPerson(p.User, p.Repo); err != nil {
		return err
	}
	if pr.assignees[fold(p.User)] {
		return fmt.Errorf("%w: %q is already assigned to #%d", eventlog.ErrExists, p.User, p.Number)
	}
	return nil
}

func (p PRAssigned) apply(d *Domain, _ eventlog.Event) {
	d.state(p.Repo).prs[p.Number].assignees[fold(p.User)] = true
}

// PRUnassigned is someone with triage removing an assignee.
type PRUnassigned struct {
	Repo   string `json:"repo"`
	Number int    `json:"number"`
	User   string `json:"user"`
}

// EventType implements eventlog.Payload.
func (PRUnassigned) EventType() eventlog.Type { return TypePRUnassigned }

func (p PRUnassigned) check(d *Domain, ev eventlog.Event) error {
	_, pr, err := d.pullAccess(ev, p.Repo, p.Number, orgdomain.Triage)
	if err != nil {
		return err
	}
	if !pr.assignees[fold(p.User)] {
		return fmt.Errorf("%w: %q is not assigned to #%d", eventlog.ErrReference, p.User, p.Number)
	}
	return nil
}

func (p PRUnassigned) apply(d *Domain, _ eventlog.Event) {
	delete(d.state(p.Repo).prs[p.Number].assignees, fold(p.User))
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

// PRLocked is someone with write locking a pull request's conversation: from
// then on only write can comment.
type PRLocked struct {
	Repo   string     `json:"repo"`
	Number int        `json:"number"`
	Reason LockReason `json:"reason,omitempty"`
}

// EventType implements eventlog.Payload.
func (PRLocked) EventType() eventlog.Type { return TypePRLocked }

func (p PRLocked) check(d *Domain, ev eventlog.Event) error {
	_, pr, err := d.pullAccess(ev, p.Repo, p.Number, orgdomain.Write)
	if err != nil {
		return err
	}
	if !p.Reason.valid() {
		return fmt.Errorf("%w: lock reason %q (want off-topic, too heated, resolved or spam)", eventlog.ErrInvalid, p.Reason)
	}
	if pr.locked {
		return fmt.Errorf("%w: #%d is already locked", eventlog.ErrInvalid, p.Number)
	}
	return nil
}

func (p PRLocked) apply(d *Domain, _ eventlog.Event) {
	d.state(p.Repo).prs[p.Number].locked = true
}

// PRUnlocked is someone with write unlocking a pull request.
type PRUnlocked struct {
	Repo   string `json:"repo"`
	Number int    `json:"number"`
}

// EventType implements eventlog.Payload.
func (PRUnlocked) EventType() eventlog.Type { return TypePRUnlocked }

func (p PRUnlocked) check(d *Domain, ev eventlog.Event) error {
	_, pr, err := d.pullAccess(ev, p.Repo, p.Number, orgdomain.Write)
	if err != nil {
		return err
	}
	if !pr.locked {
		return fmt.Errorf("%w: #%d is not locked", eventlog.ErrInvalid, p.Number)
	}
	return nil
}

func (p PRUnlocked) apply(d *Domain, _ eventlog.Event) {
	d.state(p.Repo).prs[p.Number].locked = false
}

// HeadRefDeleted is someone with write deleting a pull request's head branch,
// as the "delete branch" button does after a merge. The pull request keeps
// the head commit. It is not a core field but a timeline event that bumps
// updatedAt (observed), so it is a cause. Another open pull request from the
// same head is frozen too, as it would lose its head.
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
	for _, other := range rs.prs {
		if other.head == pr.head && !other.headDeleted {
			if other.state == Open {
				d.freezeHead(rs, other)
			}
			other.headDeleted = true
		}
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

// MergeabilityCalculated stands in for GitHub's background test merge: it
// says whether the pull request conflicts with its base. Until the twin
// merges in git for real, a story seeds it ("Mergeability" in
// docs/domain-pull-requests.md); the "unknown until N seconds later" timing is
// a read-side visibility rule. The actor is the harness (GitHub's own doing).
type MergeabilityCalculated struct {
	Repo        string `json:"repo"`
	Number      int    `json:"number"`
	Conflicting bool   `json:"conflicting"`
}

// EventType implements eventlog.Payload.
func (MergeabilityCalculated) EventType() eventlog.Type { return TypeMergeabilityCalculated }

func (p MergeabilityCalculated) check(d *Domain, ev eventlog.Event) error {
	if ev.Actor != orgdomain.HarnessActor {
		return fmt.Errorf("%w: mergeability is GitHub's own doing, so the actor is %q, not %q", eventlog.ErrNotAllowed, orgdomain.HarnessActor, ev.Actor)
	}
	rs := d.repos[fold(p.Repo)]
	if rs == nil {
		return fmt.Errorf("%w: pull request #%d in %s", eventlog.ErrReference, p.Number, p.Repo)
	}
	pr, err := rs.pull(p.Number)
	if err != nil {
		return err
	}
	if pr.state != Open {
		return fmt.Errorf("%w: #%d is %s, and GitHub no longer computes it", eventlog.ErrInvalid, p.Number, pr.state)
	}
	return nil
}

func (p MergeabilityCalculated) apply(d *Domain, _ eventlog.Event) {
	d.state(p.Repo).prs[p.Number].conflict = p.Conflicting
}
