package prproj

import (
	"context"
	"database/sql"

	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog"
	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog/prdomain"
)

// bump says which pull requests an event moves updated_at on: one pull
// request by number, or (for a push) every open pull request whose head is a
// branch.
type bump struct {
	repo   string
	number int
	head   string // when set, every open pull request from this branch
}

// bumps lists the event types that bump the updated_at of the pull request
// they are on: docs/domain-pull-requests.md "updatedAt", row by row. Card 013
// settles the rows marked believed there from recordings; this is where.
//
// A pull request's own updated_at is its last bump, a whole second in UTC,
// set to the event's time (the log keeps timestamps from decreasing). The
// events that change nothing a pull request shows are not here:
//
//   - reactions, on a pull request or any child (observed: no reaction bumps,
//     not even one on the pull request itself);
//   - a label or milestone being defined or changed (a label's or milestone's
//     own updated_at moves; whether renaming a label bumps the pull requests
//     that carry it is open);
//   - a review rule, and mergeability being computed;
//   - opening, which sets updated_at to created_at.
//
// A push bumps the open pull requests it is the head of, at the push's time
// and not the commits' dates (bumpRules).
func bumps(t eventlog.Type) bool {
	switch t {
	case prdomain.TypePREdited, prdomain.TypePRClosed, prdomain.TypePRReopened, prdomain.TypePRMerged,
		prdomain.TypePRReadyForReview, prdomain.TypePRConvertedToDraft,
		prdomain.TypePRLabeled, prdomain.TypePRUnlabeled, prdomain.TypePRMilestoned, prdomain.TypePRDemilestoned,
		prdomain.TypePRAssigned, prdomain.TypePRUnassigned,
		prdomain.TypePRReviewRequested, prdomain.TypePRReviewRequestRemoved,
		prdomain.TypePRLocked, prdomain.TypePRUnlocked, prdomain.TypeHeadRefDeleted,
		prdomain.TypeIssueCommentPosted, prdomain.TypeIssueCommentEdited, prdomain.TypeIssueCommentDeleted,
		prdomain.TypeReviewSubmitted, prdomain.TypeReviewDismissed,
		prdomain.TypeReviewThreadResolved, prdomain.TypeReviewThreadUnresolved,
		prdomain.TypeReviewCommentEdited, prdomain.TypeReviewCommentDeleted:
		return true
	}
	return false
}

// bumpRules says which pull requests an event bumps.
func bumpRules(ev eventlog.Event) []bump {
	if p, ok := ev.Payload.(prdomain.CommitsPushed); ok {
		return []bump{{repo: p.Repo, head: p.Branch}}
	}
	if p, ok := ev.Payload.(prdomain.PullEvent); ok && bumps(ev.Type()) {
		repo, number := p.Pull()
		return []bump{{repo: repo, number: number}}
	}
	return nil
}

// runBumps sets updated_at to the event's time on every pull request the
// rules name.
func runBumps(ctx context.Context, tx *sql.Tx, ev eventlog.Event) error {
	for _, b := range bumpRules(ev) {
		var err error
		if b.head != "" {
			err = exec(ctx, tx, `UPDATE pulls SET updated_at = ? WHERE state = 'open' AND head_branch = ?
				AND repo_id = (SELECT id FROM repos WHERE full_name_key = ?)`, ts(ev), b.head, key(b.repo))
		} else {
			err = exec(ctx, tx, `UPDATE pulls SET updated_at = ? WHERE number = ?
				AND repo_id = (SELECT id FROM repos WHERE full_name_key = ?)`, ts(ev), b.number, key(b.repo))
		}
		if err != nil {
			return err
		}
	}
	return nil
}
