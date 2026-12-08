package orgproj

import (
	"context"
	"database/sql"

	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog"
	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog/orgdomain"
)

// The apply functions record an event's direct effect. updated_at is not set
// here beyond creation: the updated_at system bumps it (bump.go).

const insertActor = `INSERT INTO actors (id, kind, login, login_key, name, description, email, location, created_at, updated_at)
	VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

func applyUserCreated(ctx context.Context, tx *sql.Tx, ev eventlog.Event, p orgdomain.UserCreated) error {
	// A user's bio is their description.
	return execOne(ctx, tx, insertActor, ev.Seq, "User", p.Login, key(p.Login), null(p.Name), null(p.Bio), null(p.Email), nil, ts(ev), ts(ev))
}

func applyUserProfileChanged(ctx context.Context, tx *sql.Tx, _ eventlog.Event, p orgdomain.UserProfileChanged) error {
	setName, name := optStr(p.Name)
	setEmail, email := optStr(p.Email)
	setBio, bio := optStr(p.Bio)
	setLoc, loc := optStr(p.Location)
	if err := execOne(ctx, tx, `UPDATE actors SET
			name = CASE WHEN ? THEN ? ELSE name END,
			email = CASE WHEN ? THEN ? ELSE email END,
			description = CASE WHEN ? THEN ? ELSE description END,
			location = CASE WHEN ? THEN ? ELSE location END
		WHERE login_key = ?`, setName, name, setEmail, email, setBio, bio, setLoc, loc, key(p.Login)); err != nil {
		return err
	}
	return applyProfile(ctx, tx, p)
}

func applyUserTwoFactorSet(ctx context.Context, tx *sql.Tx, _ eventlog.Event, p orgdomain.UserTwoFactorSet) error {
	return execOne(ctx, tx, `INSERT INTO two_factor (user_id, method)
		SELECT id, ? FROM actors WHERE login_key = ? AND kind = 'User'
		ON CONFLICT (user_id) DO UPDATE SET method = excluded.method`, string(p.Method), key(p.Login))
}

func applyOrgCreated(ctx context.Context, tx *sql.Tx, ev eventlog.Event, p orgdomain.OrgCreated) error {
	if err := exec(ctx, tx, insertActor, ev.Seq, "Organization", p.Login, key(p.Login),
		null(p.Name), p.Description, null(p.Email), null(p.Location), ts(ev), ts(ev)); err != nil {
		return err
	}
	s := orgdomain.DefaultSettings()
	if err := exec(ctx, tx, `INSERT INTO orgs (actor_id, base_permission, two_factor_required, members_can_create_repos,
			members_can_fork_private_repos, members_can_change_repo_visibility) VALUES (?, ?, ?, ?, ?, ?)`,
		ev.Seq, string(s.BasePermission), b2i(s.TwoFactorRequired), b2i(s.MembersCanCreateRepos),
		b2i(s.MembersCanForkPrivateRepos), b2i(s.MembersCanChangeRepoVisibility)); err != nil {
		return err
	}
	// The creator becomes the first owner; an organisation the harness
	// records has none (orgdomain.OrgCreated).
	if ev.Actor == orgdomain.HarnessActor {
		return nil
	}
	return execOne(ctx, tx, `INSERT INTO memberships (org_id, user_id, role, state, public)
		VALUES (?, (SELECT id FROM actors WHERE login_key = ?), 'admin', 'active', 0)`, ev.Seq, key(ev.Actor))
}

func applyOrgProfileChanged(ctx context.Context, tx *sql.Tx, _ eventlog.Event, p orgdomain.OrgProfileChanged) error {
	setName, name := optStr(p.Name)
	setDesc, desc := optStr(p.Description)
	setEmail, email := optStr(p.Email)
	setLoc, loc := optStr(p.Location)
	return execOne(ctx, tx, `UPDATE actors SET
			name = CASE WHEN ? THEN ? ELSE name END,
			description = CASE WHEN ? THEN ? ELSE description END,
			email = CASE WHEN ? THEN ? ELSE email END,
			location = CASE WHEN ? THEN ? ELSE location END
		WHERE login_key = ?`, setName, name, setDesc, desc, setEmail, email, setLoc, loc, key(p.Org))
}

func applyOrgSettingChanged(ctx context.Context, tx *sql.Tx, _ eventlog.Event, p orgdomain.OrgSettingChanged) error {
	var base *string
	if p.DefaultRepositoryPermission != nil {
		base = new(string(*p.DefaultRepositoryPermission))
	}
	setBase, baseV := opt(base)
	setTwoFA, twoFA := optBool(p.TwoFactorRequired)
	setCreate, create := optBool(p.MembersCanCreateRepositories)
	setFork, fork := optBool(p.MembersCanForkPrivateRepos)
	setVis, vis := optBool(p.MembersCanChangeRepoVisibility)
	return execOne(ctx, tx, `UPDATE orgs SET
			base_permission = CASE WHEN ? THEN ? ELSE base_permission END,
			two_factor_required = CASE WHEN ? THEN ? ELSE two_factor_required END,
			members_can_create_repos = CASE WHEN ? THEN ? ELSE members_can_create_repos END,
			members_can_fork_private_repos = CASE WHEN ? THEN ? ELSE members_can_fork_private_repos END,
			members_can_change_repo_visibility = CASE WHEN ? THEN ? ELSE members_can_change_repo_visibility END
		WHERE actor_id = (SELECT id FROM actors WHERE login_key = ?)`,
		setBase, baseV, setTwoFA, twoFA, setCreate, create, setFork, fork, setVis, vis, key(p.Org))
}

func applyOrgPlanSet(ctx context.Context, tx *sql.Tx, _ eventlog.Event, p orgdomain.OrgPlanSet) error {
	return execOne(ctx, tx, `UPDATE orgs SET plan_name = ?, plan_space = ?, plan_private_repos = ?, plan_seats = ?
		WHERE actor_id = (SELECT id FROM actors WHERE login_key = ?)`, p.Name, p.Space, p.PrivateRepos, p.Seats, key(p.Org))
}
