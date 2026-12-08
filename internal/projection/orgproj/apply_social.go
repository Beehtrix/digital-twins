package orgproj

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog"
	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog/orgdomain"
	"github.com/jay-aye-see-kay/digital-twins/internal/ids"
)

// The applies of card 068's events: follows, SSH keys and social accounts.

const (
	userByLogin    = `(SELECT id FROM actors WHERE login_key = ? AND kind = 'User')`
	accountByLogin = `(SELECT id FROM actors WHERE login_key = ? AND kind IN ('User', 'Organization'))`
)

func applyUserFollowed(ctx context.Context, tx *sql.Tx, ev eventlog.Event, p orgdomain.UserFollowed) error {
	return execOne(ctx, tx, `INSERT INTO follows (follower_id, target_id, seq) VALUES (`+userByLogin+`, `+accountByLogin+`, ?)`,
		key(p.Login), key(p.Target), ev.Seq)
}

func applyUserUnfollowed(ctx context.Context, tx *sql.Tx, _ eventlog.Event, p orgdomain.UserUnfollowed) error {
	return execOne(ctx, tx, `DELETE FROM follows WHERE follower_id = `+userByLogin+` AND target_id = `+accountByLogin,
		key(p.Login), key(p.Target))
}

func applySSHKeyAdded(ctx context.Context, tx *sql.Tx, ev eventlog.Event, p orgdomain.SSHKeyAdded) error {
	k, err := orgdomain.ParseSSHKey(p.Key)
	if err != nil {
		return fmt.Errorf("ssh key: %w", err) // checked when the log took it
	}
	return execOne(ctx, tx, `INSERT INTO ssh_keys (id, user_id, use, title, key, read_only, created_at)
		VALUES (?, `+userByLogin+`, ?, ?, ?, ?, ?)`,
		ids.Database(ev.Seq), key(p.Login), string(p.Use), p.Title, string(k), b2i(p.ReadOnly), ts(ev))
}

func applySSHKeyRemoved(ctx context.Context, tx *sql.Tx, _ eventlog.Event, p orgdomain.SSHKeyRemoved) error {
	return execOne(ctx, tx, `DELETE FROM ssh_keys WHERE id = ? AND user_id = `+userByLogin, p.ID, key(p.Login))
}

func applySocialAccountAdded(ctx context.Context, tx *sql.Tx, ev eventlog.Event, p orgdomain.SocialAccountAdded) error {
	return execOne(ctx, tx, `INSERT INTO social_accounts (user_id, url, url_key, seq) VALUES (`+userByLogin+`, ?, ?, ?)`,
		key(p.Login), p.URL, key(p.URL), ev.Seq)
}

func applySocialAccountRemoved(ctx context.Context, tx *sql.Tx, _ eventlog.Event, p orgdomain.SocialAccountRemoved) error {
	return execOne(ctx, tx, `DELETE FROM social_accounts WHERE user_id = `+userByLogin+` AND url_key = ?`, key(p.Login), key(p.URL))
}
