package prproj

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog"
	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog/prdomain"
	"github.com/jay-aye-see-kay/digital-twins/internal/gitmodel"
	"github.com/jay-aye-see-kay/digital-twins/internal/projection"
)

// runPullGit recomputes, for every open pull request, the commits it spans (its
// head, base and merge base), its commits, its changed files and the counts
// that come from them. A closed or merged pull request keeps what it had when it
// closed (frozen_head_sha, frozen_merge_base_sha), as GitHub's does, and is
// not touched: so a push to the head, or a merge that moves the base, can't
// change a finished pull request's files. Brute force: every open pull
// request, every tick of this module's events, which is fine at test scale.
func runPullGit(ctx context.Context, tx *sql.Tx, _ eventlog.Event) error {
	type openPull struct {
		id, repoID                 int64
		base, head                 string
		frozenHead, frozenMergeBse sql.NullString
	}
	pulls, err := queryAll(ctx, tx, func(r *sql.Rows) (openPull, error) {
		var x openPull
		return x, scanErr(r.Scan(&x.id, &x.repoID, &x.base, &x.head, &x.frozenHead, &x.frozenMergeBse))
	}, `SELECT id, repo_id, base_branch, head_branch, frozen_head_sha, frozen_merge_base_sha FROM pulls WHERE state = 'open' ORDER BY id`)
	if err != nil {
		return err
	}
	stores := map[int64]*gitmodel.Store{}
	for _, p := range pulls {
		store := stores[p.repoID]
		if store == nil {
			if store, err = loadStore(ctx, tx, p.repoID); err != nil {
				return err
			}
			stores[p.repoID] = store
		}
		head, mergeBase, ok := store.PullRange(p.base, p.head, p.frozenHead.String, p.frozenMergeBse.String)
		if !ok {
			return fmt.Errorf("%w: pull request %d has no head or base commit", projection.ErrSystem, p.id)
		}
		var baseSHA string
		if tip, ok := store.Tip(p.base); ok {
			baseSHA = tip.SHA
		}
		if err := writePullGit(ctx, tx, p.id, store, baseSHA, mergeBase, head); err != nil {
			return err
		}
	}
	return nil
}

func writePullGit(ctx context.Context, tx *sql.Tx, id int64, store *gitmodel.Store, baseSHA, mergeBase, head string) error {
	commits := store.Between(mergeBase, head)
	files := store.DiffRange(mergeBase, head)
	var additions, deletions int
	for _, f := range files {
		additions += f.Additions
		deletions += f.Deletions
	}
	if err := exec(ctx, tx, `UPDATE pulls SET head_sha = ?, base_sha = ?, merge_base_sha = ?, additions = ?, deletions = ?, changed_files = ?, commit_count = ? WHERE id = ?`,
		head, null(baseSHA), null(mergeBase), additions, deletions, len(files), len(commits), id); err != nil {
		return err
	}
	if err := exec(ctx, tx, `DELETE FROM pull_commits WHERE pull_id = ?`, id); err != nil {
		return err
	}
	for i, sha := range commits {
		if err := exec(ctx, tx, `INSERT INTO pull_commits (pull_id, pos, sha) VALUES (?, ?, ?)`, id, i, sha); err != nil {
			return err
		}
	}
	if err := exec(ctx, tx, `DELETE FROM pull_files WHERE pull_id = ?`, id); err != nil {
		return err
	}
	for _, f := range files {
		if err := exec(ctx, tx, `INSERT INTO pull_files (pull_id, path, status, additions, deletions, patch) VALUES (?, ?, ?, ?, ?, ?)`,
			id, f.Path, string(f.Status), f.Additions, f.Deletions, f.Patch()); err != nil {
			return err
		}
	}
	return nil
}

// fileAt is a file's content in a commit.
func fileAt(ctx context.Context, tx *sql.Tx, repoID int64, sha, path string) (content string, ok bool, err error) {
	err = tx.QueryRowContext(ctx, `SELECT b.content FROM git_files f JOIN git_blobs b ON b.sha = f.blob_sha
		WHERE f.repo_id = ? AND f.sha = ? AND f.path = ?`, repoID, sha, path).Scan(&content)
	switch {
	case err == nil:
		return content, true, nil
	case errors.Is(err, sql.ErrNoRows):
		return "", false, nil
	}
	return "", false, fmt.Errorf("%w: %w", projection.ErrDatabase, err)
}

// runThreads recomputes, for every open pull request's review threads,
// whether they are outdated and the lines they sit on now.
//
// believed (docs/domain-pull-requests.md "Review threads and comments"): a
// thread on the new side (RIGHT) follows its line through the changes between
// the commit it was made on and the head, and is outdated when the line was
// changed or removed, or the file is no longer in the pull request; a thread
// on the old side (LEFT) is outdated only when its file leaves the pull
// request. The line of an outdated thread is NULL (observed). GitHub's own rule
// is not documented, so this is the simplest one that fits what was observed.
func runThreads(ctx context.Context, tx *sql.Tx, _ eventlog.Event) error {
	type threadRow struct {
		id, pullID, repoID, line int64
		path, side, origin, head string
		startLine                sql.NullInt64
		inDiff                   bool
	}
	threads, err := queryAll(ctx, tx, func(r *sql.Rows) (threadRow, error) {
		var x threadRow
		var inDiff int
		err := r.Scan(&x.id, &x.pullID, &x.repoID, &x.path, &x.side, &x.line, &x.startLine, &x.origin, &x.head, &inDiff)
		x.inDiff = inDiff == 1
		return x, scanErr(err)
	}, `SELECT t.id, t.pull_id, p.repo_id, t.path, t.side, t.line, t.start_line, t.original_commit_sha, p.head_sha,
			EXISTS (SELECT 1 FROM pull_files f WHERE f.pull_id = p.id AND f.path = t.path)
		FROM review_threads t JOIN pulls p ON p.id = t.pull_id WHERE p.state = 'open' ORDER BY t.id`)
	if err != nil {
		return err
	}
	for _, t := range threads {
		outdated, line, start, err := threadNow(ctx, tx, t.repoID, t.path, t.side, t.origin, t.head, int(t.line), t.startLine, t.inDiff)
		if err != nil {
			return err
		}
		if err := exec(ctx, tx, `UPDATE review_threads SET is_outdated = ?, current_line = ?, current_start_line = ? WHERE id = ?`,
			b2i(outdated), line, start, t.id); err != nil {
			return err
		}
	}
	return nil
}

// threadNow works out where a thread is at the head: whether it is outdated
// and the line and start line it sits on, NULL if outdated (or unset).
func threadNow(ctx context.Context, tx *sql.Tx, repoID int64, path, side, origin, head string, line int, startLine sql.NullInt64, inDiff bool) (outdated bool, curLine, curStart any, err error) {
	keep := func() (bool, any, any, error) {
		var start any
		if startLine.Valid {
			start = startLine.Int64
		}
		return false, line, start, nil
	}
	switch {
	case !inDiff:
		return true, nil, nil, nil
	case side == string(prdomain.Left) || origin == head:
		return keep()
	}
	was, okWas, err := fileAt(ctx, tx, repoID, origin, path)
	if err != nil {
		return false, nil, nil, err
	}
	now, okNow, err := fileAt(ctx, tx, repoID, head, path)
	if err != nil {
		return false, nil, nil, err
	}
	if !okWas || !okNow {
		return true, nil, nil, nil
	}
	mapped, ok := gitmodel.MapLine(was, now, line)
	if !ok {
		return true, nil, nil, nil
	}
	var start any
	if startLine.Valid {
		s, ok := gitmodel.MapLine(was, now, int(startLine.Int64))
		if !ok {
			return true, nil, nil, nil
		}
		start = s
	}
	return false, mapped, start, nil
}

// runCounts recomputes the comment and review counts of every pull request,
// and each repository's open_issues (its open pull requests: a column of the
// organisation module's table that only this system writes).
func runCounts(ctx context.Context, tx *sql.Tx, _ eventlog.Event) error {
	if err := exec(ctx, tx, `UPDATE repos SET open_issues = (SELECT COUNT(*) FROM pulls p WHERE p.repo_id = repos.id AND p.state = 'open')`); err != nil {
		return err
	}
	return exec(ctx, tx, `UPDATE pulls SET
		comment_count = (SELECT COUNT(*) FROM issue_comments c WHERE c.pull_id = pulls.id),
		review_comment_count = (SELECT COUNT(*) FROM review_comments c WHERE c.pull_id = pulls.id),
		review_count = (SELECT COUNT(*) FROM reviews r WHERE r.pull_id = pulls.id)`)
}
