package orgdomain

import (
	"fmt"
	"regexp"

	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog"
)

// TypeTokenIssued is the event type of TokenIssued.
const TypeTokenIssued eventlog.Type = "token_issued"

// tokenPattern is deliberately loose: real GitHub tokens have prefixes
// (ghp_, ghs_) and fixed lengths, but a fixture reads better with
// "alice-token". What matters is that a token is one header-safe word.
var tokenPattern = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,255}$`)

// TokenIssued is a bearer token being created for an actor, so a request that
// presents it is made as that actor: the server's viewer is resolved from it
// (card 008). Tokens are plain test fixtures, stored as they are, and never
// real credentials.
//
// Login is the holder: a user, or an App's bot ("slug[bot]"), which stands for
// an installation token. A user issues their own tokens (a personal access
// token). A bot's tokens are issued by the harness, which stands in for the
// App's JWT exchange with GitHub (the backlog idea github-app-auth). A token
// is valid for as long as the log lasts: there is no expiry or revocation yet,
// and an uninstalled App's token still resolves (believed to differ from
// GitHub, where an installation token dies with its installation).
//
// A user's token is a classic OAuth token: Scopes are what it was granted,
// and must be given, an empty list for none, so the twin never guesses what a
// token may do (card 028). OAuthClientID is the OAuth app that minted it (gh's,
// for a `gh auth login` token), empty for a personal access token. A bot's
// token has neither: an installation token has permissions, not scopes, and
// the twin doesn't model them yet (backlog: github-app-auth).
type TokenIssued struct {
	Token string `json:"token"`
	Login string `json:"login"`
	// Scopes is omitted only for a bot's token: omitzero keeps an empty list.
	Scopes        []string `json:"scopes,omitzero"`
	OAuthClientID string   `json:"oauth_client_id,omitempty"`
}

// EventType implements eventlog.Payload.
func (TokenIssued) EventType() eventlog.Type { return TypeTokenIssued }

func (p TokenIssued) check(d *Domain, ev eventlog.Event) error {
	if !tokenPattern.MatchString(p.Token) {
		return fmt.Errorf("%w: a token is 1 to 255 letters, digits, '_', '.' or '-'", eventlog.ErrInvalid)
	}
	if err := d.requireActor(ev); err != nil {
		return err
	}
	switch {
	case d.users[fold(p.Login)] != nil:
		if ev.Actor != HarnessActor && fold(ev.Actor) != fold(p.Login) {
			return fmt.Errorf("%w: %q can't issue a token for %q", eventlog.ErrNotAllowed, ev.Actor, p.Login)
		}
		if err := checkScopes(p.Scopes); err != nil {
			return err
		}
	case d.isBot(p.Login):
		if ev.Actor != HarnessActor {
			return fmt.Errorf("%w: only the harness issues a bot's token, not %q", eventlog.ErrNotAllowed, ev.Actor)
		}
		if p.Scopes != nil || p.OAuthClientID != "" {
			return fmt.Errorf("%w: a bot's installation token has no OAuth scopes or client", eventlog.ErrInvalid)
		}
	default:
		return fmt.Errorf("%w: token holder %q is not a user or an App's bot", eventlog.ErrReference, p.Login)
	}
	if p.OAuthClientID != "" && !clientIDPattern.MatchString(p.OAuthClientID) {
		return fmt.Errorf("%w: an OAuth client ID is one word", eventlog.ErrInvalid)
	}
	if _, taken := d.tokens[p.Token]; taken {
		return fmt.Errorf("%w: token %q", eventlog.ErrExists, p.Token)
	}
	return nil
}

func (p TokenIssued) apply(d *Domain, _ eventlog.Event) { d.tokens[p.Token] = fold(p.Login) }

// clientIDPattern is an OAuth app's client ID: GitHub's are 20 hex digits
// (gh's is 178c6fc778ccc68e1d6a) or Iv1./Ov23 prefixed; any one word will do.
var clientIDPattern = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,64}$`)

func checkScopes(scopes []string) error {
	if scopes == nil {
		return fmt.Errorf("%w: a user's token gives its scopes (an empty list for none)", eventlog.ErrInvalid)
	}
	seen := map[Scope]bool{}
	for _, s := range scopes {
		sc := Scope(s)
		if !sc.Valid() {
			return fmt.Errorf("%w: scope %q is not one of GitHub's OAuth scopes", eventlog.ErrInvalid, s)
		}
		if seen[sc] {
			return fmt.Errorf("%w: scope %q given twice", eventlog.ErrInvalid, s)
		}
		seen[sc] = true
	}
	return nil
}
