package orgproj

import (
	"context"
	"database/sql"

	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog"
	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog/orgdomain"
)

// applyTokenIssued records the token against its holder, a user or an App's
// bot. It bumps nothing: a token isn't part of anything an API serves.
func applyTokenIssued(ctx context.Context, tx *sql.Tx, ev eventlog.Event, p orgdomain.TokenIssued) error {
	return execOne(ctx, tx, `INSERT INTO tokens (token, actor_id, created_at)
		VALUES (?, (SELECT id FROM actors WHERE login_key = ? AND kind IN ('User', 'Bot')), ?)`,
		p.Token, key(p.Login), ts(ev))
}
