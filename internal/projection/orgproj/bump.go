package orgproj

import (
	"context"
	"database/sql"

	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog"
	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog/orgdomain"
)

// bump is one row an event moves updated_at on: the table, its lookup column
// and the value to look for.
type bump struct {
	table  table
	column column
	value  string
}

// table and column name the tables and lookup columns a bump can use. They
// are typed constants, never taken from an event, so they are safe in the
// statement.
type (
	table  string
	column string
)

const (
	tblActors table = "actors"
	tblRepos  table = "repos"

	loginKey    column = "login_key"
	fullNameKey column = "full_name_key"
)

// bumpRules says which rows' updated_at an event bumps. This is the one place
// for the rule: card 013 settles the full set from recordings, and the pull
// request module has its own copy of this shape for pull requests ("every
// change to a PR or its children bumps the PR's updatedAt").
//
// What is here is believed, from docs/domain.md: an organisation's profile and
// settings bump it, a repository's settings bump it, and (a guess, as
// archiving and visibility are settings in GitHub's UI) so do its visibility
// and archiving. A user's own profile bumps the user. Membership, collaborator
// and repository-creation events bump nothing (whether they bump the
// organisation is open, question 8 in domain.md), and neither does setting
// the plan or an App being registered, installed or removed (an installation's
// own updated_at is set when it is changed, in apply_app.go). Creation sets
// updated_at to created_at without a bump.
func bumpRules(ev eventlog.Event) []bump {
	switch p := ev.Payload.(type) {
	case orgdomain.UserProfileChanged:
		return []bump{{tblActors, loginKey, key(p.Login)}}
	case orgdomain.OrgProfileChanged:
		return []bump{{tblActors, loginKey, key(p.Org)}}
	case orgdomain.OrgSettingChanged:
		return []bump{{tblActors, loginKey, key(p.Org)}}
	case orgdomain.RepoSettingsChanged:
		return []bump{repoBump(p.Repo)}
	case orgdomain.RepoVisibilityChanged:
		return []bump{repoBump(p.Repo)}
	case orgdomain.RepoArchived:
		return []bump{repoBump(p.Repo)}
	case orgdomain.RepoUnarchived:
		return []bump{repoBump(p.Repo)}
	}
	return nil
}

func repoBump(fullName string) bump { return bump{tblRepos, fullNameKey, key(fullName)} }

// runBumps sets updated_at to the event's time on every row the rules name.
// The log keeps timestamps from decreasing as the sequence rises, so
// updated_at never goes backwards.
func runBumps(ctx context.Context, tx *sql.Tx, ev eventlog.Event) error {
	for _, b := range bumpRules(ev) {
		query := "UPDATE " + string(b.table) + " SET updated_at = ? WHERE " + string(b.column) + " = ?"
		if err := exec(ctx, tx, query, ts(ev), b.value); err != nil {
			return err
		}
	}
	return nil
}
