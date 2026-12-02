package prdomain

import "github.com/jay-aye-see-kay/digital-twins/internal/eventlog"

// PullEvent is an event on one existing pull request, which every cause but
// opening one, pushing, and defining labels, milestones and review rules is.
// The projection's bump table reads the pull request from it.
type PullEvent interface {
	eventlog.Payload
	// Pull is the repository ("owner/name") and number of the pull request.
	Pull() (repo string, number int)
}

// Pull implements PullEvent.
func (p PREdited) Pull() (string, int) { return p.Repo, p.Number }

// Pull implements PullEvent.
func (p PRClosed) Pull() (string, int) { return p.Repo, p.Number }

// Pull implements PullEvent.
func (p PRReopened) Pull() (string, int) { return p.Repo, p.Number }

// Pull implements PullEvent.
func (p PRMerged) Pull() (string, int) { return p.Repo, p.Number }

// Pull implements PullEvent.
func (p PRReadyForReview) Pull() (string, int) { return p.Repo, p.Number }

// Pull implements PullEvent.
func (p PRConvertedToDraft) Pull() (string, int) { return p.Repo, p.Number }

// Pull implements PullEvent.
func (p PRLabeled) Pull() (string, int) { return p.Repo, p.Number }

// Pull implements PullEvent.
func (p PRUnlabeled) Pull() (string, int) { return p.Repo, p.Number }

// Pull implements PullEvent.
func (p PRMilestoned) Pull() (string, int) { return p.Repo, p.Number }

// Pull implements PullEvent.
func (p PRDemilestoned) Pull() (string, int) { return p.Repo, p.Number }

// Pull implements PullEvent.
func (p PRAssigned) Pull() (string, int) { return p.Repo, p.Number }

// Pull implements PullEvent.
func (p PRUnassigned) Pull() (string, int) { return p.Repo, p.Number }

// Pull implements PullEvent.
func (p PRReviewRequested) Pull() (string, int) { return p.Repo, p.Number }

// Pull implements PullEvent.
func (p PRReviewRequestRemoved) Pull() (string, int) { return p.Repo, p.Number }

// Pull implements PullEvent.
func (p PRLocked) Pull() (string, int) { return p.Repo, p.Number }

// Pull implements PullEvent.
func (p PRUnlocked) Pull() (string, int) { return p.Repo, p.Number }

// Pull implements PullEvent.
func (p HeadRefDeleted) Pull() (string, int) { return p.Repo, p.Number }

// Pull implements PullEvent.
func (p MergeabilityCalculated) Pull() (string, int) { return p.Repo, p.Number }

// Pull implements PullEvent.
func (p IssueCommentPosted) Pull() (string, int) { return p.Repo, p.Number }

// Pull implements PullEvent.
func (p IssueCommentEdited) Pull() (string, int) { return p.Repo, p.Number }

// Pull implements PullEvent.
func (p IssueCommentDeleted) Pull() (string, int) { return p.Repo, p.Number }

// Pull implements PullEvent.
func (p ReviewSubmitted) Pull() (string, int) { return p.Repo, p.Number }

// Pull implements PullEvent.
func (p ReviewStarted) Pull() (string, int) { return p.Repo, p.Number }

// Pull implements PullEvent.
func (p ReviewDeleted) Pull() (string, int) { return p.Repo, p.Number }

// Pull implements PullEvent.
func (p ReviewDismissed) Pull() (string, int) { return p.Repo, p.Number }

// Pull implements PullEvent.
func (p ReviewEdited) Pull() (string, int) { return p.Repo, p.Number }

// Pull implements PullEvent.
func (p ReviewThreadResolved) Pull() (string, int) { return p.Repo, p.Number }

// Pull implements PullEvent.
func (p ReviewThreadUnresolved) Pull() (string, int) { return p.Repo, p.Number }

// Pull implements PullEvent.
func (p ReviewCommentEdited) Pull() (string, int) { return p.Repo, p.Number }

// Pull implements PullEvent.
func (p ReviewCommentDeleted) Pull() (string, int) { return p.Repo, p.Number }

// Pull implements PullEvent.
func (p ReactionAdded) Pull() (string, int) { return p.Repo, p.Number }

// Pull implements PullEvent.
func (p ReactionRemoved) Pull() (string, int) { return p.Repo, p.Number }

var (
	_ PullEvent = PREdited{}
	_ PullEvent = PRClosed{}
	_ PullEvent = PRReopened{}
	_ PullEvent = PRMerged{}
	_ PullEvent = PRReadyForReview{}
	_ PullEvent = PRConvertedToDraft{}
	_ PullEvent = PRLabeled{}
	_ PullEvent = PRUnlabeled{}
	_ PullEvent = PRMilestoned{}
	_ PullEvent = PRDemilestoned{}
	_ PullEvent = PRAssigned{}
	_ PullEvent = PRUnassigned{}
	_ PullEvent = PRReviewRequested{}
	_ PullEvent = PRReviewRequestRemoved{}
	_ PullEvent = PRLocked{}
	_ PullEvent = PRUnlocked{}
	_ PullEvent = HeadRefDeleted{}
	_ PullEvent = MergeabilityCalculated{}
	_ PullEvent = IssueCommentPosted{}
	_ PullEvent = IssueCommentEdited{}
	_ PullEvent = IssueCommentDeleted{}
	_ PullEvent = ReviewSubmitted{}
	_ PullEvent = ReviewStarted{}
	_ PullEvent = ReviewDeleted{}
	_ PullEvent = ReviewDismissed{}
	_ PullEvent = ReviewEdited{}
	_ PullEvent = ReviewThreadResolved{}
	_ PullEvent = ReviewThreadUnresolved{}
	_ PullEvent = ReviewCommentEdited{}
	_ PullEvent = ReviewCommentDeleted{}
	_ PullEvent = ReactionAdded{}
	_ PullEvent = ReactionRemoved{}
)
