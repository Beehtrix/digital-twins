package prproj

import (
	"context"
	"database/sql"

	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog"
	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog/prdomain"
)

// Card 094's applies: a comment pinned and unpinned, minimized and shown
// again. None moves an updated_at (believed: the only capture of a pin, in
// issues-rest, shows the comment's updated_at the same after it).

func applyIssueCommentPinned(ctx context.Context, tx *sql.Tx, ev eventlog.Event, p prdomain.IssueCommentPinned) error {
	by, err := actorIDOf(ctx, tx, ev.Actor)
	if err != nil {
		return err
	}
	return execOne(ctx, tx, `UPDATE issue_comments SET pinned_at = ?, pinned_by = ? WHERE id = ?`, ts(ev), by, p.Comment)
}

func applyIssueCommentUnpinned(ctx context.Context, tx *sql.Tx, _ eventlog.Event, p prdomain.IssueCommentUnpinned) error {
	return execOne(ctx, tx, `UPDATE issue_comments SET pinned_at = NULL, pinned_by = NULL WHERE id = ?`, p.Comment)
}

func applyCommentMinimized(ctx context.Context, tx *sql.Tx, _ eventlog.Event, p prdomain.CommentMinimized) error {
	return execOne(ctx, tx, `UPDATE issue_comments SET minimized = ? WHERE id = ?`, string(p.Classifier), p.Comment)
}

func applyCommentUnminimized(ctx context.Context, tx *sql.Tx, _ eventlog.Event, p prdomain.CommentUnminimized) error {
	return execOne(ctx, tx, `UPDATE issue_comments SET minimized = NULL WHERE id = ?`, p.Comment)
}

// recordEdit adds an edit of an issue's body (issue) or a comment's body
// (comment) to the history.
func recordEdit(ctx context.Context, tx *sql.Tx, ev eventlog.Event, issue, comment any) error {
	editor, err := actorIDOf(ctx, tx, ev.Actor)
	if err != nil {
		return err
	}
	return execOne(ctx, tx, `INSERT INTO content_edits (id, issue_id, comment_id, editor_id, edited_at) VALUES (?, ?, ?, ?, ?)`,
		ev.Seq, issue, comment, editor, ts(ev))
}
