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
type TokenIssued struct {
	Token string `json:"token"`
	Login string `json:"login"`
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
	case d.isBot(p.Login):
		if ev.Actor != HarnessActor {
			return fmt.Errorf("%w: only the harness issues a bot's token, not %q", eventlog.ErrNotAllowed, ev.Actor)
		}
	default:
		return fmt.Errorf("%w: token holder %q is not a user or an App's bot", eventlog.ErrReference, p.Login)
	}
	if _, taken := d.tokens[p.Token]; taken {
		return fmt.Errorf("%w: token %q", eventlog.ErrExists, p.Token)
	}
	return nil
}

func (p TokenIssued) apply(d *Domain, _ eventlog.Event) { d.tokens[p.Token] = fold(p.Login) }
