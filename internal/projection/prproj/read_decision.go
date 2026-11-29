package prproj

import (
	"context"
	"errors"
	"fmt"

	"github.com/jay-aye-see-kay/digital-twins/internal/projection"
)

// ErrReviewDecisionUnknown means reviewDecision can't be answered yet: the
// pull request's base branch has a review rule, and what the decision is
// under one is card 014's (docs/domain-pull-requests.md "Review decision").
var ErrReviewDecisionUnknown = errors.New("reviewDecision under a review rule is not computed yet (card 014)")

// ReviewDecision is the pull request's reviewDecision as far as the twin
// knows it: nil (GraphQL null) where the base branch has no review rule,
// which GitHub was observed to answer even with an approving review (rule 4
// of the doc: six pull requests in golang/go and cli/cli#52), and
// ErrReviewDecisionUnknown where it has one, because the rest (the latest
// opinionated review per reviewer, dismissals, stale approvals, the required
// count) is card 014's system and the twin never invents a value. When 014
// lands this reads the column it computes, and the interim goes.
func (r *Reader) ReviewDecision(ctx context.Context, v Viewer, pullID int64) (*string, error) {
	e, err := r.env(ctx, v)
	if err != nil {
		return nil, err
	}
	if _, err := e.requirePull(ctx, pullID); err != nil {
		return nil, err
	}
	var ruled bool
	if err := e.db.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM pulls p JOIN review_rules rr ON rr.repo_id = p.repo_id AND rr.branch = p.base_branch WHERE p.id = ?)`, pullID).Scan(&ruled); err != nil {
		return nil, fmt.Errorf("%w: %w", projection.ErrDatabase, err)
	}
	if ruled {
		return nil, fmt.Errorf("pull request %d: %w", pullID, ErrReviewDecisionUnknown)
	}
	return nil, nil //nolint:nilnil // null is the observed answer without a review rule
}
