package orgproj

import (
	"context"
	"database/sql"

	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog"
	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog/orgdomain"
)

// Stars and subscriptions (card 069). The counts REST and GraphQL serve
// (stargazers_count, watchers_count, subscribers_count, stargazerCount) are
// counted from these rows at read time, never stored.

// starTables are the stars and subscriptions, after the repositories they
// belong to.
func starTables() []string {
	return []string{
		// One user's star on one repository: the repo_starred event's
		// sequence (the star's ID, for cursors and ties) and time
		// (starred_at). Unstarring deletes it.
		`CREATE TABLE stars (
		id INTEGER PRIMARY KEY,
		repo_id INTEGER NOT NULL REFERENCES repos (id) ON DELETE CASCADE,
		user_id INTEGER NOT NULL REFERENCES actors (id) ON DELETE NO ACTION,
		starred_at TEXT NOT NULL,
		UNIQUE (repo_id, user_id)
	) STRICT`,
		`CREATE INDEX stars_by_user ON stars (user_id, id)`,

		// One user's subscription to one repository, watching or ignoring
		// it: the latest repo_subscription_set's sequence and time (GitHub's
		// created_at moves with each change, believed). Removing it deletes
		// the row.
		`CREATE TABLE subscriptions (
		id INTEGER PRIMARY KEY,
		repo_id INTEGER NOT NULL REFERENCES repos (id) ON DELETE CASCADE,
		user_id INTEGER NOT NULL REFERENCES actors (id) ON DELETE NO ACTION,
		state TEXT NOT NULL CHECK (state IN ('subscribed', 'ignored')),
		created_at TEXT NOT NULL,
		UNIQUE (repo_id, user_id)
	) STRICT`,
		`CREATE INDEX subscriptions_by_user ON subscriptions (user_id, id)`,
	}
}

// repoIDOf and userIDOf find an event's repository, by its full name, and
// its user, by the actor's login.
const (
	repoIDOf = `(SELECT id FROM repos WHERE full_name_key = ?)`
	userIDOf = `(SELECT id FROM actors WHERE login_key = ? AND kind = 'User')`
)

func applyRepoStarred(ctx context.Context, tx *sql.Tx, ev eventlog.Event, p orgdomain.RepoStarred) error {
	return execOne(ctx, tx, `INSERT INTO stars (id, repo_id, user_id, starred_at)
		VALUES (?, `+repoIDOf+`, `+userIDOf+`, ?)`, ev.Seq, key(p.Repo), key(ev.Actor), ts(ev))
}

func applyRepoUnstarred(ctx context.Context, tx *sql.Tx, ev eventlog.Event, p orgdomain.RepoUnstarred) error {
	return execOne(ctx, tx, `DELETE FROM stars WHERE repo_id = `+repoIDOf+` AND user_id = `+userIDOf,
		key(p.Repo), key(ev.Actor))
}

func applyRepoSubscriptionSet(ctx context.Context, tx *sql.Tx, ev eventlog.Event, p orgdomain.RepoSubscriptionSet) error {
	if p.State == orgdomain.Unsubscribed {
		return execOne(ctx, tx, `DELETE FROM subscriptions WHERE repo_id = `+repoIDOf+` AND user_id = `+userIDOf,
			key(p.Repo), key(ev.Actor))
	}
	return execOne(ctx, tx, `INSERT INTO subscriptions (id, repo_id, user_id, state, created_at)
		VALUES (?, `+repoIDOf+`, `+userIDOf+`, ?, ?)
		ON CONFLICT (repo_id, user_id) DO UPDATE SET id = excluded.id, state = excluded.state, created_at = excluded.created_at`,
		ev.Seq, key(p.Repo), key(ev.Actor), string(p.State), ts(ev))
}
