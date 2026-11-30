package prproj

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog"
	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog/prdomain"
	"github.com/jay-aye-see-kay/digital-twins/internal/projection"
	"github.com/jay-aye-see-kay/digital-twins/internal/projection/consistproj"
)

// runMergeableTiming is the mergeable system (card 023): when an event
// changes what a pull request's test merge would be made of, mergeable reads
// null (UNKNOWN) until the event's time plus the consistency setting
// mergeable_delay, or mergeable_push_delay for a head move. GitHub computes
// the test merge in the background, and mergeable is null until it does:
// captured for about 2 s after an open or a reopen, and longer after a push
// (docs/domain-pull-requests.md "Mergeability"). The value it shows after
// that is still the last mergeability_calculated, as the twin finds no
// conflicts itself (backlog: merge-conflict-detection).
//
// The causes are the ones captured: the pull request opened or reopened, and
// its head moved (a push to its head branch, or a merge into the branch it is
// headed at). A move of the base is believed to reset it too, but isn't
// captured, so it doesn't (docs/domain-pull-requests.md open question P8).
// With the delay at 0 the hiding ends at the event's own time, which no read
// can be before.
func runMergeableTiming(ctx context.Context, tx *sql.Tx, ev eventlog.Event) error {
	var (
		where string
		args  []any
		push  bool
	)
	switch p := ev.Payload.(type) {
	case prdomain.PROpened:
		where, args = `id = ?`, []any{ev.Seq}
	case prdomain.PRReopened:
		where, args = `number = ? AND repo_id = (SELECT id FROM repos WHERE full_name_key = ?)`, []any{p.Number, key(p.Repo)}
	case prdomain.CommitsPushed:
		where, args, push = headPullsWhere, []any{p.Branch, key(p.Repo)}, true
	case prdomain.PRMerged:
		repoID, err := repoIDOf(ctx, tx, p.Repo)
		if err != nil {
			return err
		}
		base, err := one[string](ctx, tx, `SELECT base_branch FROM pulls WHERE repo_id = ? AND number = ?`, repoID, p.Number)
		if err != nil {
			return err
		}
		where, args, push = headPullsWhere, []any{base, key(p.Repo)}, true
	default:
		return nil
	}
	s, err := consistproj.Load(ctx, tx)
	if err != nil {
		return fmt.Errorf("mergeable timing: %w", err)
	}
	delay := s.MergeableDelay
	if push {
		delay = s.MergeablePushDelay
	}
	until := projection.FormatTime(ev.At.Add(time.Duration(delay) * time.Second))
	return exec(ctx, tx, `UPDATE pulls SET mergeable_hidden_until = ? WHERE `+where, append([]any{until}, args...)...)
}

// headPullsWhere is the open pull requests whose head is a branch (its first
// argument) of a repository (its second, a key): what a push to the branch
// moves.
const headPullsWhere = `state = 'open' AND head_branch = ? AND repo_id = (SELECT id FROM repos WHERE full_name_key = ?)`
