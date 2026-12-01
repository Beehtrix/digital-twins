package prproj

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog"
	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog/prdomain"
	"github.com/jay-aye-see-kay/digital-twins/internal/ids"
	"github.com/jay-aye-see-kay/digital-twins/internal/projection"
)

func applyIssueCommentPosted(ctx context.Context, tx *sql.Tx, ev eventlog.Event, p prdomain.IssueCommentPosted) error {
	pull, err := pullIDOf(ctx, tx, p.Repo, p.Number)
	if err != nil {
		return err
	}
	author, err := actorIDOf(ctx, tx, ev.Actor)
	if err != nil {
		return err
	}
	return execOne(ctx, tx, `INSERT INTO issue_comments (id, pull_id, author_id, body, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)`,
		ev.Seq, pull, author, p.Body, ts(ev), ts(ev))
}

// applyIssueCommentEdited changes the body; the comment's updated_at is
// bumpRules'.
func applyIssueCommentEdited(ctx context.Context, tx *sql.Tx, ev eventlog.Event, p prdomain.IssueCommentEdited) error {
	return execOne(ctx, tx, `UPDATE issue_comments SET body = ?, last_edited_at = ? WHERE id = ?`, p.Body, ts(ev), p.Comment)
}

func applyIssueCommentDeleted(ctx context.Context, tx *sql.Tx, _ eventlog.Event, p prdomain.IssueCommentDeleted) error {
	if err := exec(ctx, tx, `DELETE FROM reactions WHERE subject = 'issue_comment' AND subject_id = ?`, p.Comment); err != nil {
		return err
	}
	return execOne(ctx, tx, `DELETE FROM issue_comments WHERE id = ?`, p.Comment)
}

// applyReviewSubmitted makes the review, and for each comment either a new
// thread (whose ID is the comment's) or a reply in the thread of the comment
// it answers, on the head the pull request has now.
func applyReviewSubmitted(ctx context.Context, tx *sql.Tx, ev eventlog.Event, p prdomain.ReviewSubmitted) error {
	pull, err := pullIDOf(ctx, tx, p.Repo, p.Number)
	if err != nil {
		return err
	}
	author, err := actorIDOf(ctx, tx, ev.Actor)
	if err != nil {
		return err
	}
	head, err := one[string](ctx, tx, `SELECT head_sha FROM pulls WHERE id = ?`, pull)
	if err != nil {
		return err
	}
	if err := execOne(ctx, tx, `INSERT INTO reviews (id, pull_id, author_id, state, body, commit_sha, submitted_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		ev.Seq, pull, author, string(p.State), null(p.Body), head, ts(ev), ts(ev)); err != nil {
		return err
	}
	for i, c := range p.Comments {
		id := ids.Child(ev.Seq, i+1)
		var thread int64
		var replyTo any
		if c.ReplyTo != 0 {
			if thread, err = one[int64](ctx, tx, `SELECT thread_id FROM review_comments WHERE id = ? AND pull_id = ?`, c.ReplyTo, pull); err != nil {
				return err
			}
			replyTo = thread
		} else {
			thread = id
			var startLine any
			if c.StartLine != 0 {
				startLine = c.StartLine
			}
			if err := execOne(ctx, tx, `INSERT INTO review_threads (id, pull_id, path, side, line, start_line, original_commit_sha, current_line, current_start_line)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
				id, pull, c.Path, string(c.SideOrDefault()), c.Line, startLine, head, c.Line, startLine); err != nil {
				return err
			}
		}
		if err := execOne(ctx, tx, `INSERT INTO review_comments (id, thread_id, pull_id, review_id, author_id, reply_to_id, body, commit_sha, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, id, thread, pull, ev.Seq, author, replyTo, c.Body, head, ts(ev), ts(ev)); err != nil {
			return err
		}
	}
	return nil
}

func applyReviewDismissed(ctx context.Context, tx *sql.Tx, ev eventlog.Event, p prdomain.ReviewDismissed) error {
	by, err := actorIDOf(ctx, tx, ev.Actor)
	if err != nil {
		return err
	}
	return execOne(ctx, tx, `UPDATE reviews SET dismissed = 1, dismissal_message = ?, dismissed_by_id = ?, dismissed_at = ? WHERE id = ?`,
		p.Message, by, ts(ev), p.Review)
}

func applyThreadResolved(ctx context.Context, tx *sql.Tx, ev eventlog.Event, p prdomain.ReviewThreadResolved) error {
	by, err := actorIDOf(ctx, tx, ev.Actor)
	if err != nil {
		return err
	}
	return execOne(ctx, tx, `UPDATE review_threads SET is_resolved = 1, resolved_by_id = ? WHERE id = ?`, by, p.Thread)
}

func applyThreadUnresolved(ctx context.Context, tx *sql.Tx, _ eventlog.Event, p prdomain.ReviewThreadUnresolved) error {
	return execOne(ctx, tx, `UPDATE review_threads SET is_resolved = 0, resolved_by_id = NULL WHERE id = ?`, p.Thread)
}

// applyReviewCommentEdited changes the body; the comment's updated_at is
// bumpRules'.
func applyReviewCommentEdited(ctx context.Context, tx *sql.Tx, ev eventlog.Event, p prdomain.ReviewCommentEdited) error {
	return execOne(ctx, tx, `UPDATE review_comments SET body = ?, last_edited_at = ? WHERE id = ?`, p.Body, ts(ev), p.Comment)
}

// applyReviewEdited changes a review's body; its updated_at is bumpRules'.
func applyReviewEdited(ctx context.Context, tx *sql.Tx, ev eventlog.Event, p prdomain.ReviewEdited) error {
	return execOne(ctx, tx, `UPDATE reviews SET body = ?, last_edited_at = ? WHERE id = ?`, p.Body, ts(ev), p.Review)
}

// applyReviewCommentDeleted removes the comment and its reactions, the
// thread if it was the last comment, and the review if that leaves it empty
// (a comment-only review with no body and no comments: a deleted reply's).
func applyReviewCommentDeleted(ctx context.Context, tx *sql.Tx, _ eventlog.Event, p prdomain.ReviewCommentDeleted) error {
	thread, err := one[int64](ctx, tx, `SELECT thread_id FROM review_comments WHERE id = ?`, p.Comment)
	if err != nil {
		return err
	}
	review, err := one[int64](ctx, tx, `SELECT review_id FROM review_comments WHERE id = ?`, p.Comment)
	if err != nil {
		return err
	}
	if err := exec(ctx, tx, `DELETE FROM reactions WHERE subject = 'review_comment' AND subject_id = ?`, p.Comment); err != nil {
		return err
	}
	if err := execOne(ctx, tx, `DELETE FROM review_comments WHERE id = ?`, p.Comment); err != nil {
		return err
	}
	var left int
	if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM review_comments WHERE thread_id = ?`, thread).Scan(&left); err != nil {
		return fmt.Errorf("%w: %w", projection.ErrDatabase, err)
	}
	if left == 0 {
		if err := execOne(ctx, tx, `DELETE FROM review_threads WHERE id = ?`, thread); err != nil {
			return err
		}
	}
	return deleteEmptiedReview(ctx, tx, review)
}

// deleteEmptiedReview deletes a review left with nothing: comment-only, no
// body, no comments. GitHub does (observed 2026-11-29, a deleted reply's
// review gone from REST and GraphQL); the domain's emptied is the same rule.
func deleteEmptiedReview(ctx context.Context, tx *sql.Tx, review int64) error {
	var empty bool
	err := tx.QueryRowContext(ctx, `SELECT state = 'commented' AND coalesce(body, '') = ''
		AND NOT EXISTS (SELECT 1 FROM review_comments WHERE review_id = reviews.id) FROM reviews WHERE id = ?`, review).Scan(&empty)
	if err != nil {
		return fmt.Errorf("%w: %w", projection.ErrDatabase, err)
	}
	if !empty {
		return nil
	}
	if err := exec(ctx, tx, `DELETE FROM reactions WHERE subject = 'review' AND subject_id = ?`, review); err != nil {
		return err
	}
	return execOne(ctx, tx, `DELETE FROM reviews WHERE id = ?`, review)
}

func applyReactionAdded(ctx context.Context, tx *sql.Tx, ev eventlog.Event, p prdomain.ReactionAdded) error {
	pull, err := pullIDOf(ctx, tx, p.Repo, p.Number)
	if err != nil {
		return err
	}
	user, err := actorIDOf(ctx, tx, ev.Actor)
	if err != nil {
		return err
	}
	return execOne(ctx, tx, `INSERT INTO reactions (id, pull_id, subject, subject_id, user_id, content, created_at) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		ev.Seq, pull, string(p.Subject), p.ID, user, string(p.Content), ts(ev))
}

func applyReactionRemoved(ctx context.Context, tx *sql.Tx, ev eventlog.Event, p prdomain.ReactionRemoved) error {
	pull, err := pullIDOf(ctx, tx, p.Repo, p.Number)
	if err != nil {
		return err
	}
	user, err := actorIDOf(ctx, tx, ev.Actor)
	if err != nil {
		return err
	}
	return execOne(ctx, tx, `DELETE FROM reactions WHERE pull_id = ? AND subject = ? AND subject_id = ? AND user_id = ? AND content = ?`,
		pull, string(p.Subject), p.ID, user, string(p.Content))
}
