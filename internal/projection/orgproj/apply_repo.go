package orgproj

import (
	"context"
	"database/sql"
	"time"

	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog"
	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog/orgdomain"
	"github.com/jay-aye-see-kay/digital-twins/internal/projection"
)

const (
	ownerID = `(SELECT id FROM actors WHERE login_key = ? AND kind IN ('User', 'Organization'))`
	repoID  = `(SELECT id FROM repos WHERE full_name_key = ?)`
)

// applyRepoCreated: a repository starts empty, with no push, unless AutoInit
// stands in for the initial commit, which makes it non-empty and pushed at its
// creation (believed: GitHub's pushed_at on a repository created with a
// README is about its created_at).
func applyRepoCreated(ctx context.Context, tx *sql.Tx, ev eventlog.Event, p orgdomain.RepoCreated) error {
	var pushed any
	if p.AutoInit {
		pushed = ts(ev)
	}
	return execOne(ctx, tx, `INSERT INTO repos (id, owner_id, name, full_name_key, visibility, description,
			default_branch, is_empty, created_at, updated_at, pushed_at)
		VALUES (?, `+ownerID+`, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		ev.Seq, key(p.Owner), p.Name, key(p.Owner+"/"+p.Name), string(p.Visibility), null(p.Description),
		p.Branch(), b2i(!p.AutoInit), ts(ev), ts(ev), pushed)
}

func applyRepoSettingsChanged(ctx context.Context, tx *sql.Tx, _ eventlog.Event, p orgdomain.RepoSettingsChanged) error {
	setDesc, desc := optStr(p.Description)
	setHome, home := optStr(p.Homepage)
	setBranch, branch := opt(p.DefaultBranch)
	setIssues, issues := optBool(p.HasIssues)
	setWiki, wiki := optBool(p.HasWiki)
	setProjects, projects := optBool(p.HasProjects)
	setDisc, disc := optBool(p.HasDiscussions)
	setPRs, prs := optBool(p.HasPullRequests)
	setTmpl, tmpl := optBool(p.IsTemplate)
	return execOne(ctx, tx, `UPDATE repos SET
			description = CASE WHEN ? THEN ? ELSE description END,
			homepage = CASE WHEN ? THEN ? ELSE homepage END,
			default_branch = CASE WHEN ? THEN ? ELSE default_branch END,
			has_issues = CASE WHEN ? THEN ? ELSE has_issues END,
			has_wiki = CASE WHEN ? THEN ? ELSE has_wiki END,
			has_projects = CASE WHEN ? THEN ? ELSE has_projects END,
			has_discussions = CASE WHEN ? THEN ? ELSE has_discussions END,
			has_pull_requests = CASE WHEN ? THEN ? ELSE has_pull_requests END,
			is_template = CASE WHEN ? THEN ? ELSE is_template END
		WHERE full_name_key = ?`,
		setDesc, desc, setHome, home, setBranch, branch, setIssues, issues, setWiki, wiki,
		setProjects, projects, setDisc, disc, setPRs, prs, setTmpl, tmpl, key(p.Repo))
}

func applyRepoVisibilityChanged(ctx context.Context, tx *sql.Tx, _ eventlog.Event, p orgdomain.RepoVisibilityChanged) error {
	return execOne(ctx, tx, `UPDATE repos SET visibility = ? WHERE full_name_key = ?`, string(p.Visibility), key(p.Repo))
}

func applyRepoArchived(ctx context.Context, tx *sql.Tx, _ eventlog.Event, p orgdomain.RepoArchived) error {
	return execOne(ctx, tx, `UPDATE repos SET archived = 1 WHERE full_name_key = ?`, key(p.Repo))
}

func applyRepoUnarchived(ctx context.Context, tx *sql.Tx, _ eventlog.Event, p orgdomain.RepoUnarchived) error {
	return execOne(ctx, tx, `UPDATE repos SET archived = 0 WHERE full_name_key = ?`, key(p.Repo))
}

// applyRepoForked copies what a fork starts with from its source: visibility
// (believed, as in orgdomain), description, default branch, and whether it has
// content and when it was last pushed (believed: a fork carries its source's
// commits, so it isn't empty and its pushed_at is the source's).
func applyRepoForked(ctx context.Context, tx *sql.Tx, ev eventlog.Event, p orgdomain.RepoForked) error {
	return execOne(ctx, tx, `INSERT INTO repos (id, owner_id, name, full_name_key, visibility, description,
			default_branch, is_empty, fork, parent_id, created_at, updated_at, pushed_at)
		SELECT ?, `+ownerID+`, ?, ?, visibility, description, default_branch, is_empty, 1, id, ?, ?, pushed_at
		FROM repos WHERE full_name_key = ?`,
		ev.Seq, key(p.Owner), p.Name, key(p.Owner+"/"+p.Name), ts(ev), ts(ev), key(p.Source))
}

func applyCollaboratorAdded(ctx context.Context, tx *sql.Tx, _ eventlog.Event, p orgdomain.CollaboratorAdded) error {
	return execOne(ctx, tx, `INSERT INTO collaborations (repo_id, user_id, permission) VALUES (`+repoID+`, `+userID+`, ?)`,
		key(p.Repo), key(p.User), string(p.Permission))
}

func applyCollaboratorPermissionChanged(ctx context.Context, tx *sql.Tx, _ eventlog.Event, p orgdomain.CollaboratorPermissionChanged) error {
	return execOne(ctx, tx, `UPDATE collaborations SET permission = ? WHERE repo_id = `+repoID+` AND user_id = `+userID,
		string(p.Permission), key(p.Repo), key(p.User))
}

func applyCollaboratorRemoved(ctx context.Context, tx *sql.Tx, _ eventlog.Event, p orgdomain.CollaboratorRemoved) error {
	return execOne(ctx, tx, `DELETE FROM collaborations WHERE repo_id = `+repoID+` AND user_id = `+userID,
		key(p.Repo), key(p.User))
}

// RecordPush is what a push does to a repository's own row: it is no longer
// empty, and it was pushed at the given time. The pull request module calls it
// from the apply of commits_pushed (and of a merge, which moves a branch), so
// the rule stays beside the schema (docs/projection.md "Who owns
// repos.pushed_at and is_empty"). Whether a push also bumps updated_at is open
// (question 4 in docs/domain.md) and would be a row in bumpRules.
func RecordPush(ctx context.Context, tx *sql.Tx, repoID int64, at time.Time) error {
	return execOne(ctx, tx, `UPDATE repos SET is_empty = 0, pushed_at = ? WHERE id = ?`, projection.FormatTime(at), repoID)
}
