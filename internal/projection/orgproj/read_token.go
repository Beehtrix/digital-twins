package orgproj

import (
	"context"
	"database/sql"
	"fmt"
)

// ViewerForToken is who a bearer token acts as: the holder's login, as the
// Viewer the other reads take. A token nobody issued is ErrNotFound. The
// server maps that to GitHub's 401 "Bad credentials", and an absent token to
// the anonymous Viewer, which is the empty one.
func (r *Reader) ViewerForToken(ctx context.Context, token string) (Viewer, error) {
	db, err := r.p.Read(ctx)
	if err != nil {
		return "", fmt.Errorf("read token: %w", err)
	}
	logins, err := queryAll(ctx, db, func(rows *sql.Rows) (string, error) {
		var login string
		return login, scanErr(rows.Scan(&login))
	}, `SELECT a.login FROM tokens t JOIN actors a ON a.id = t.actor_id WHERE t.token = ?`, token)
	if err != nil {
		return "", err
	}
	if len(logins) == 0 {
		return "", fmt.Errorf("%w: token", ErrNotFound)
	}
	return Viewer(logins[0]), nil
}
