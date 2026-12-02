package prproj

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog"
	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog/prdomain"
	"github.com/jay-aye-see-kay/digital-twins/internal/projection"
	"github.com/jay-aye-see-kay/digital-twins/internal/projection/orgproj"
)

// pullIDOf finds a pull request by repository and number.
func pullIDOf(ctx context.Context, tx *sql.Tx, repo string, number int) (int64, error) {
	return one[int64](ctx, tx, `SELECT p.id FROM pulls p JOIN repos r ON r.id = p.repo_id WHERE r.full_name_key = ? AND p.number = ?`, key(repo), number)
}

func applyPROpened(ctx context.Context, tx *sql.Tx, ev eventlog.Event, p prdomain.PROpened) error {
	repoID, err := repoIDOf(ctx, tx, p.Repo)
	if err != nil {
		return err
	}
	author, err := actorIDOf(ctx, tx, ev.Actor)
	if err != nil {
		return err
	}
	headRepoID := repoID
	if p.Cross() {
		if headRepoID, err = repoIDOf(ctx, tx, p.HeadRepo); err != nil {
			return err
		}
		if err := fetchHead(ctx, tx, repoID, headRepoID, p.Head); err != nil {
			return err
		}
	}
	return execOne(ctx, tx, `INSERT INTO pulls (id, repo_id, number, author_id, title, body, state, is_draft, base_branch, head_branch,
			head_repo_id, head_owner_id, maintainer_can_modify, created_at, updated_at)
		VALUES (?, ?, (SELECT COALESCE(MAX(number), 0) + 1 FROM pulls WHERE repo_id = ?), ?, ?, ?, 'open', ?, ?, ?,
			?, (SELECT owner_id FROM repos WHERE id = ?), ?, ?, ?)`,
		ev.Seq, repoID, repoID, author, p.Title, null(p.Body), b2i(p.Draft), p.Base, p.Head,
		headRepoID, headRepoID, b2i(p.MaintainerCanModify), ts(ev), ts(ev))
}

func applyPREdited(ctx context.Context, tx *sql.Tx, ev eventlog.Event, p prdomain.PREdited) error {
	id, err := pullIDOf(ctx, tx, p.Repo, p.Number)
	if err != nil {
		return err
	}
	var title, base any
	if p.Title != nil {
		title = *p.Title
	}
	if p.Base != nil {
		base = *p.Base
	}
	var body any
	if p.Body != nil {
		body = null(*p.Body)
	}
	// A new base is a new base_sha (believed): pull_git takes the base's tip.
	return execOne(ctx, tx, `UPDATE pulls SET title = COALESCE(?, title), base_branch = COALESCE(?, base_branch),
			base_sha = CASE WHEN ? IS NULL THEN base_sha END,
			body = CASE WHEN ? THEN ? ELSE body END, last_edited_at = CASE WHEN ? THEN ? ELSE last_edited_at END WHERE id = ?`,
		title, base, base, p.Body != nil, body, p.Body != nil, ts(ev), id)
}

// freeze pins a pull request to the commits it spans now, which the
// pull_git system computed after the last event that could move them.
func freeze(ctx context.Context, tx *sql.Tx, id int64) error {
	return execOne(ctx, tx, `UPDATE pulls SET frozen_head_sha = head_sha, frozen_merge_base_sha = merge_base_sha WHERE id = ?`, id)
}

func applyPRClosed(ctx context.Context, tx *sql.Tx, ev eventlog.Event, p prdomain.PRClosed) error {
	id, err := pullIDOf(ctx, tx, p.Repo, p.Number)
	if err != nil {
		return err
	}
	if err := freeze(ctx, tx, id); err != nil {
		return err
	}
	closer, err := actorIDOf(ctx, tx, ev.Actor)
	if err != nil {
		return err
	}
	return execOne(ctx, tx, `UPDATE pulls SET state = 'closed', closed_at = ?, closed_by_id = ? WHERE id = ?`, ts(ev), closer, id)
}

// applyPRReopened opens the pull request again, following its branches; a
// head in a fork is fetched again first.
func applyPRReopened(ctx context.Context, tx *sql.Tx, _ eventlog.Event, p prdomain.PRReopened) error {
	id, err := pullIDOf(ctx, tx, p.Repo, p.Number)
	if err != nil {
		return err
	}
	var (
		repoID   int64
		headRepo sql.NullInt64
		head     string
	)
	if err := tx.QueryRowContext(ctx, `SELECT repo_id, head_repo_id, head_branch FROM pulls WHERE id = ?`, id).Scan(&repoID, &headRepo, &head); err != nil {
		return fmt.Errorf("%w: %w", projection.ErrApply, err)
	}
	if headRepo.Valid && headRepo.Int64 != repoID {
		if err := fetchHead(ctx, tx, repoID, headRepo.Int64, head); err != nil {
			return err
		}
	}
	return execOne(ctx, tx, `UPDATE pulls SET state = 'open', closed_at = NULL, closed_by_id = NULL, frozen_head_sha = NULL, frozen_merge_base_sha = NULL,
		base_sha = NULL WHERE id = ?`, id) // believed: a reopen takes the base's tip again
}

// applyPRMerged makes the merge in git, with the function the domain's index
// uses (prdomain.PlanMerge), and moves the base branch to what it made. The
// pull request is frozen at the commits it spanned before the merge.
func applyPRMerged(ctx context.Context, tx *sql.Tx, ev eventlog.Event, p prdomain.PRMerged) error {
	type pull struct {
		id, repoID, author    int64
		number                int
		title                 string
		body                  sql.NullString
		base, head, authorLog string
		headSHA               string
	}
	// headOwner is the head repository's owner: the base's own, or the fork's
	// (as the domain's planMerge).
	var (
		pr        pull
		headOwner string
	)
	err := tx.QueryRowContext(ctx, `SELECT p.id, p.repo_id, p.author_id, p.number, p.title, p.body, p.base_branch, p.head_branch, a.login, p.head_sha, h.login
		FROM pulls p JOIN actors a ON a.id = p.author_id JOIN actors h ON h.id = p.head_owner_id JOIN repos r ON r.id = p.repo_id
		WHERE r.full_name_key = ? AND p.number = ?`,
		key(p.Repo), p.Number).Scan(&pr.id, &pr.repoID, &pr.author, &pr.number, &pr.title, &pr.body, &pr.base, &pr.head, &pr.authorLog, &pr.headSHA, &headOwner)
	if err != nil {
		return fmt.Errorf("%w: find the pull request: %w", projection.ErrApply, err)
	}
	merger, err := actorIDOf(ctx, tx, ev.Actor)
	if err != nil {
		return err
	}
	store, err := loadStore(ctx, tx, pr.repoID)
	if err != nil {
		return err
	}
	base, ok := store.Tip(pr.base)
	if !ok {
		return fmt.Errorf("%w: base branch %q has no tip", projection.ErrApply, pr.base)
	}
	commits, err := prdomain.PlanMerge(store, prdomain.MergeInput{
		Method: p.Method, Base: base.SHA, Head: pr.headSHA, Number: pr.number, Title: pr.title,
		HeadLabel: headOwner + "/" + pr.head, CommitTitle: p.CommitTitle, CommitMessage: p.CommitMessage,
		Author: prdomain.ActorIdentity(pr.authorLog, pr.author), Merger: prdomain.ActorIdentity(ev.Actor, merger), At: ev.At,
	})
	if err != nil {
		return fmt.Errorf("%w: %w", projection.ErrApply, err)
	}
	if err := freeze(ctx, tx, pr.id); err != nil {
		return err
	}
	for _, c := range commits {
		if err := insertCommit(ctx, tx, pr.repoID, c); err != nil {
			return err
		}
	}
	tip := commits[len(commits)-1].SHA
	if err := setBranch(ctx, tx, pr.repoID, pr.base, tip); err != nil {
		return err
	}
	if err := fetchForkHeads(ctx, tx, pr.repoID, pr.base); err != nil {
		return err
	}
	if err := execOne(ctx, tx, `UPDATE pulls SET state = 'merged', closed_at = ?, merged_at = ?, merged_by_id = ?, closed_by_id = ?, merge_commit_sha = ?, merge_method = ? WHERE id = ?`,
		ts(ev), ts(ev), merger, merger, tip, string(p.Method), pr.id); err != nil {
		return err
	}
	// believed: a merge counts as a push to the base (GitHub's pushed_at moves
	// when the merge button is used).
	return recordPush(ctx, tx, pr.repoID, ev)
}

func applyPRReady(ctx context.Context, tx *sql.Tx, _ eventlog.Event, p prdomain.PRReadyForReview) error {
	return setDraft(ctx, tx, p.Repo, p.Number, false)
}

func applyPRDraft(ctx context.Context, tx *sql.Tx, _ eventlog.Event, p prdomain.PRConvertedToDraft) error {
	return setDraft(ctx, tx, p.Repo, p.Number, true)
}

func setDraft(ctx context.Context, tx *sql.Tx, repo string, number int, draft bool) error {
	id, err := pullIDOf(ctx, tx, repo, number)
	if err != nil {
		return err
	}
	return execOne(ctx, tx, `UPDATE pulls SET is_draft = ? WHERE id = ?`, b2i(draft), id)
}

func labelIDOf(ctx context.Context, tx *sql.Tx, repo, name string) (int64, error) {
	return one[int64](ctx, tx, `SELECT l.id FROM labels l JOIN repos r ON r.id = l.repo_id WHERE r.full_name_key = ? AND l.name_key = ?`, key(repo), key(name))
}

func applyPRLabeled(ctx context.Context, tx *sql.Tx, ev eventlog.Event, p prdomain.PRLabeled) error {
	id, err := pullIDOf(ctx, tx, p.Repo, p.Number)
	if err != nil {
		return err
	}
	label, err := labelIDOf(ctx, tx, p.Repo, p.Label)
	if err != nil {
		return err
	}
	return execOne(ctx, tx, `INSERT INTO pull_labels (pull_id, label_id, seq) VALUES (?, ?, ?)`, id, label, ev.Seq)
}

func applyPRUnlabeled(ctx context.Context, tx *sql.Tx, _ eventlog.Event, p prdomain.PRUnlabeled) error {
	id, err := pullIDOf(ctx, tx, p.Repo, p.Number)
	if err != nil {
		return err
	}
	label, err := labelIDOf(ctx, tx, p.Repo, p.Label)
	if err != nil {
		return err
	}
	return execOne(ctx, tx, `DELETE FROM pull_labels WHERE pull_id = ? AND label_id = ?`, id, label)
}

func applyPRMilestoned(ctx context.Context, tx *sql.Tx, _ eventlog.Event, p prdomain.PRMilestoned) error {
	id, err := pullIDOf(ctx, tx, p.Repo, p.Number)
	if err != nil {
		return err
	}
	return execOne(ctx, tx, `UPDATE pulls SET milestone_id = (SELECT m.id FROM milestones m WHERE m.repo_id = pulls.repo_id AND m.number = ?) WHERE id = ?`, p.Milestone, id)
}

func applyPRDemilestoned(ctx context.Context, tx *sql.Tx, _ eventlog.Event, p prdomain.PRDemilestoned) error {
	id, err := pullIDOf(ctx, tx, p.Repo, p.Number)
	if err != nil {
		return err
	}
	return execOne(ctx, tx, `UPDATE pulls SET milestone_id = NULL WHERE id = ?`, id)
}

func applyPRAssigned(ctx context.Context, tx *sql.Tx, ev eventlog.Event, p prdomain.PRAssigned) error {
	return attachUser(ctx, tx, ev, "pull_assignees", p.Repo, p.Number, p.User)
}

func applyPRUnassigned(ctx context.Context, tx *sql.Tx, _ eventlog.Event, p prdomain.PRUnassigned) error {
	return detachUser(ctx, tx, "pull_assignees", p.Repo, p.Number, p.User)
}

func applyPRReviewRequested(ctx context.Context, tx *sql.Tx, ev eventlog.Event, p prdomain.PRReviewRequested) error {
	return attachUser(ctx, tx, ev, "pull_review_requests", p.Repo, p.Number, p.Reviewer)
}

func applyPRReviewRequestRemoved(ctx context.Context, tx *sql.Tx, _ eventlog.Event, p prdomain.PRReviewRequestRemoved) error {
	return detachUser(ctx, tx, "pull_review_requests", p.Repo, p.Number, p.Reviewer)
}

// attachUser and detachUser take a table name that is one of two constants
// below, never an event's text.
func attachUser(ctx context.Context, tx *sql.Tx, ev eventlog.Event, table, repo string, number int, login string) error {
	id, err := pullIDOf(ctx, tx, repo, number)
	if err != nil {
		return err
	}
	user, err := actorIDOf(ctx, tx, login)
	if err != nil {
		return err
	}
	return execOne(ctx, tx, `INSERT INTO `+table+` (pull_id, user_id, seq) VALUES (?, ?, ?)`, id, user, ev.Seq)
}

func detachUser(ctx context.Context, tx *sql.Tx, table, repo string, number int, login string) error {
	id, err := pullIDOf(ctx, tx, repo, number)
	if err != nil {
		return err
	}
	user, err := actorIDOf(ctx, tx, login)
	if err != nil {
		return err
	}
	return execOne(ctx, tx, `DELETE FROM `+table+` WHERE pull_id = ? AND user_id = ?`, id, user)
}

func applyPRLocked(ctx context.Context, tx *sql.Tx, _ eventlog.Event, p prdomain.PRLocked) error {
	id, err := pullIDOf(ctx, tx, p.Repo, p.Number)
	if err != nil {
		return err
	}
	return execOne(ctx, tx, `UPDATE pulls SET locked = 1, lock_reason = ? WHERE id = ?`, null(string(p.Reason)), id)
}

func applyPRUnlocked(ctx context.Context, tx *sql.Tx, _ eventlog.Event, p prdomain.PRUnlocked) error {
	id, err := pullIDOf(ctx, tx, p.Repo, p.Number)
	if err != nil {
		return err
	}
	return execOne(ctx, tx, `UPDATE pulls SET locked = 0, lock_reason = NULL WHERE id = ?`, id)
}

// applyHeadRefDeleted deletes the branch, and freezes every open pull request
// whose head it was at its head commit (the domain does the same). Deleting a
// branch is a push of the ref to GitHub: it moves the repository's pushed_at
// (captured 2026-12-02: sandbox-a's moved to push-lag's and review-extras'
// branch deletions, read by pr-orders).
func applyHeadRefDeleted(ctx context.Context, tx *sql.Tx, ev eventlog.Event, p prdomain.HeadRefDeleted) error {
	id, err := pullIDOf(ctx, tx, p.Repo, p.Number)
	if err != nil {
		return err
	}
	var repoID int64
	var head string
	if err := tx.QueryRowContext(ctx, `SELECT repo_id, head_branch FROM pulls WHERE id = ?`, id).Scan(&repoID, &head); err != nil {
		return fmt.Errorf("%w: %w", projection.ErrApply, err)
	}
	// The pull requests from this branch of this repository (the domain
	// refuses deleting a head in a fork).
	if err := exec(ctx, tx, `UPDATE pulls SET frozen_head_sha = head_sha WHERE head_repo_id = ? AND head_branch = ? AND head_deleted = 0 AND state = 'open'`, repoID, head); err != nil {
		return err
	}
	if err := exec(ctx, tx, `UPDATE pulls SET head_deleted = 1 WHERE head_repo_id = ? AND head_branch = ? AND head_deleted = 0`, repoID, head); err != nil {
		return err
	}
	if err := execOne(ctx, tx, `DELETE FROM git_branches WHERE repo_id = ? AND name = ?`, repoID, head); err != nil {
		return err
	}
	if err := orgproj.RecordBranchDeleted(ctx, tx, repoID, ev.At); err != nil {
		return fmt.Errorf("record the branch deletion: %w", err)
	}
	return nil
}
