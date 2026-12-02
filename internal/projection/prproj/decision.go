package prproj

import (
	"context"
	"database/sql"

	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog"
	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog/orgdomain"
	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog/prdomain"
	"github.com/jay-aye-see-kay/digital-twins/internal/projection"
)

// The values of pulls.review_decision, which are GraphQL's
// PullRequestReviewDecision.
const (
	DecisionApproved         = "APPROVED"
	DecisionChangesRequested = "CHANGES_REQUESTED"
	DecisionReviewRequired   = "REVIEW_REQUIRED"
)

// runReviews is the reviews system (card 014), by the rules of
// docs/domain-pull-requests.md "Review decision". A push first dismisses the
// approvals it makes stale; then every pull request's reviewDecision is worked
// out again from its reviews, its base branch's rule and its reviewers'
// permissions. It runs for every event, the organisation domain's too,
// because a reviewer losing write changes what their review counts for.
func runReviews(ctx context.Context, tx *sql.Tx, ev eventlog.Event) error {
	if p, ok := ev.Payload.(prdomain.CommitsPushed); ok {
		if err := dismissStale(ctx, tx, ev, p); err != nil {
			return err
		}
	}
	return writeDecisions(ctx, tx)
}

// dismissStale is rule 7: under a rule that dismisses stale approvals, a push
// to an open pull request's head dismisses its approvals (captured: their
// updatedAt becomes the moment the push reached the pull request, the push's
// time plus the push lag, and submittedAt stays). A change request
// and a comment are untouched (captured). believed: a push to the base branch
// dismisses nothing, nor does a push to the head of a closed pull request.
// prdomain's CommitsPushed.apply marks the same reviews dismissed in the
// validation index, so a later review_dismissed of one is refused.
func dismissStale(ctx context.Context, tx *sql.Tx, ev eventlog.Event, p prdomain.CommitsPushed) error {
	lag, err := pushLag(ctx, tx, ev)
	if err != nil {
		return err
	}
	at := projection.FormatTime(movedAt(ev, lag))
	return exec(ctx, tx, `UPDATE reviews SET dismissed = 1, dismissed_at = ?, updated_at = ?
		WHERE state = 'approved' AND dismissed = 0 AND pull_id IN (
			SELECT p.id FROM pulls p JOIN review_rules rr ON rr.repo_id = p.repo_id AND rr.branch = p.base_branch
			WHERE p.state = 'open' AND p.head_branch = ? AND rr.dismiss_stale = 1
				AND p.repo_id = (SELECT id FROM repos WHERE full_name_key = ?))`,
		at, at, p.Branch, key(p.Repo))
}

// tally is what a pull request's reviews add up to.
type tally struct {
	approvals int
	changes   bool
}

// writeDecisions recomputes reviewDecision for every pull request (brute
// force: the twin runs at test scale) and writes the ones that changed.
func writeDecisions(ctx context.Context, tx *sql.Tx) error {
	type latest struct {
		pull, author int64
		state        string
		dismissed    bool
	}
	// Rule 1: each reviewer's latest opinionated review (an approval or a
	// change request, dismissed or not) is their vote; a comment never
	// replaces one. The rows come in ID order, so the last one per reviewer
	// wins. believed: only a reviewer with write counts (domain-pull-
	// requests.md rules 2 and 4: the sample's approvals that left it null,
	// and the change request an approval outvoted).
	reviews, err := queryAll(ctx, tx, func(r *sql.Rows) (latest, error) {
		var x latest
		return x, scanErr(r.Scan(&x.pull, &x.author, &x.state, &x.dismissed))
	}, `SELECT r.pull_id, r.author_id, r.state, r.dismissed FROM reviews r
		JOIN pulls p ON p.id = r.pull_id
		JOIN repo_permissions rp ON rp.repo_id = p.repo_id AND rp.actor_id = r.author_id
		WHERE r.state IN ('approved', 'changes_requested') AND rp.rank >= ?
		ORDER BY r.pull_id, r.id`, orgdomain.Write.Rank())
	if err != nil {
		return err
	}
	type voter struct{ pull, author int64 }
	votes := map[voter]latest{}
	for _, r := range reviews {
		votes[voter{r.pull, r.author}] = r
	}
	tallies := map[int64]tally{}
	for _, v := range votes {
		t := tallies[v.pull]
		switch {
		case v.dismissed: // rule 3: no vote
		case v.state == string(prdomain.Approved):
			t.approvals++
		default:
			t.changes = true
		}
		tallies[v.pull] = t
	}

	type pullRule struct {
		id       int64
		required int
	}
	pulls, err := queryAll(ctx, tx, func(r *sql.Rows) (pullRule, error) {
		var x pullRule
		return x, scanErr(r.Scan(&x.id, &x.required))
	}, `SELECT p.id, coalesce(rr.required_approvals, 0) FROM pulls p
		LEFT JOIN review_rules rr ON rr.repo_id = p.repo_id AND rr.branch = p.base_branch ORDER BY p.id`)
	if err != nil {
		return err
	}
	for _, p := range pulls {
		if err := exec(ctx, tx, `UPDATE pulls SET review_decision = ? WHERE id = ? AND review_decision IS NOT ?`,
			decide(p.required, tallies[p.id]), p.id, decide(p.required, tallies[p.id])); err != nil {
			return err
		}
	}
	return nil
}

// decide is reviewDecision from the votes and the number of approvals the
// base branch requires (0 for no rule): a standing change request wins (rule
// 2); under a rule, enough approvals approve and fewer leave it
// REVIEW_REQUIRED (rules 4 and 5); without one it is null until someone gives
// a verdict, then the verdict (rule 4). It is computed whatever the pull
// request's state, so it persists after close and merge (rule 8) and a rule
// change applies at once (rule 9). believed: a rule requiring no approvals
// behaves as no rule. nil is GraphQL's null.
func decide(required int, t tally) any {
	switch {
	case t.changes:
		return DecisionChangesRequested
	case required > 0 && t.approvals >= required:
		return DecisionApproved
	case required > 0:
		return DecisionReviewRequired
	case t.approvals > 0:
		return DecisionApproved
	default:
		return nil
	}
}
