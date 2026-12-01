package orgproj

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

// Credential is what a bearer token is: who it acts as, and for a user's
// OAuth token, what it was granted (card 028).
type Credential struct {
	Viewer Viewer
	// OAuth is true for a user's token, which has scopes (perhaps none); an
	// App's installation token has permissions instead, which the twin
	// doesn't model, so it has no scopes and no OAuth headers.
	OAuth bool
	// Scopes are the granted scopes, sorted.
	Scopes []string
	// ClientID is the OAuth app that minted the token, if any.
	ClientID string
}

// ViewerForToken is who a bearer token acts as: the holder's login, as the
// Viewer the other reads take. A token nobody issued is ErrNotFound. The
// server maps that to GitHub's 401 "Bad credentials", and an absent token to
// the anonymous Viewer, which is the empty one.
func (r *Reader) ViewerForToken(ctx context.Context, token string) (Viewer, error) {
	c, err := r.CredentialForToken(ctx, token)
	return c.Viewer, err
}

// CredentialForToken is the token's holder and grant, or ErrNotFound for a
// token nobody issued.
func (r *Reader) CredentialForToken(ctx context.Context, token string) (Credential, error) {
	db, err := r.p.Read(ctx)
	if err != nil {
		return Credential{}, fmt.Errorf("read token: %w", err)
	}
	creds, err := queryAll(ctx, db, func(rows *sql.Rows) (Credential, error) {
		var c Credential
		var scopes sql.NullString
		if err := rows.Scan(&c.Viewer, &scopes, &c.ClientID); err != nil {
			return c, scanErr(err)
		}
		if scopes.Valid {
			c.OAuth = true
			c.Scopes = []string{}
			if scopes.String != "" {
				c.Scopes = strings.Split(scopes.String, ", ")
			}
		}
		return c, nil
	}, `SELECT a.login, t.scopes, t.oauth_client_id FROM tokens t JOIN actors a ON a.id = t.actor_id WHERE t.token = ?`, token)
	if err != nil {
		return Credential{}, err
	}
	if len(creds) == 0 {
		return Credential{}, fmt.Errorf("%w: token", ErrNotFound)
	}
	return creds[0], nil
}
