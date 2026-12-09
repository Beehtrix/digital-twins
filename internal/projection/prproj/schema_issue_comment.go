package prproj

// issueCommentTables are what card 094 adds for issue comments: the history
// of edits (GraphQL's userContentEdits), and the rule that an issue has one
// pinned comment. The pin, the minimizing and the last editor are columns of
// issue_comments (schema.go).
func issueCommentTables() []string {
	return []string{
		// One row per edit of an issue's body or a comment's body, in event
		// order (id is the event's sequence). Exactly one of issue_id and
		// comment_id is set; each cascades with what was edited.
		`CREATE TABLE content_edits (
		id INTEGER PRIMARY KEY,
		issue_id INTEGER REFERENCES issues (id) ON DELETE CASCADE,
		comment_id INTEGER REFERENCES issue_comments (id) ON DELETE CASCADE,
		editor_id INTEGER NOT NULL REFERENCES actors (id) ON DELETE NO ACTION,
		edited_at TEXT NOT NULL,
		CHECK ((issue_id IS NULL) <> (comment_id IS NULL))
	) STRICT`,
		`CREATE INDEX content_edits_by_issue ON content_edits (issue_id, id) WHERE issue_id IS NOT NULL`,
		`CREATE INDEX content_edits_by_comment ON content_edits (comment_id, id) WHERE comment_id IS NOT NULL`,
		`CREATE UNIQUE INDEX issue_comments_one_pin ON issue_comments (issue_id) WHERE pinned_at IS NOT NULL`,
	}
}
