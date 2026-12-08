package orgproj

import (
	"context"
	"database/sql"

	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog"
	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog/orgdomain"
	"github.com/jay-aye-see-kay/digital-twins/internal/ids"
)

// teamHandlers are the module's handlers of the team events.
func teamHandlers() map[eventlog.Type]handler {
	return map[eventlog.Type]handler{
		orgdomain.TypeTeamCreated:       handle(applyTeamCreated),
		orgdomain.TypeTeamChanged:       handle(applyTeamChanged),
		orgdomain.TypeTeamDeleted:       handle(applyTeamDeleted),
		orgdomain.TypeTeamMemberAdded:   handle(applyTeamMemberAdded),
		orgdomain.TypeTeamMemberRemoved: handle(applyTeamMemberRemoved),
		orgdomain.TypeTeamRepoAdded:     handle(applyTeamRepoAdded),
		orgdomain.TypeTeamRepoRemoved:   handle(applyTeamRepoRemoved),
	}
}

// teamID is a team's ID by its organisation's login and its slug.
const teamID = `(SELECT t.id FROM teams t WHERE t.org_id = ` + orgID + ` AND t.slug_key = ?)`

// findTeam is a team's ID, which the log's validation guarantees exists.
func findTeam(ctx context.Context, tx *sql.Tx, org, slug string) (int64, error) {
	var id int64
	if err := tx.QueryRowContext(ctx, `SELECT `+teamID, key(org), key(slug)).Scan(&id); err != nil {
		return 0, notFoundErr(err)
	}
	return id, nil
}

func applyTeamCreated(ctx context.Context, tx *sql.Tx, ev eventlog.Event, p orgdomain.TeamCreated) error {
	p = p.Defaults()
	slug := orgdomain.TeamSlug(p.Name)
	var parent any
	if p.Parent != "" {
		id, err := findTeam(ctx, tx, p.Org, p.Parent)
		if err != nil {
			return err
		}
		parent = id
	}
	if err := execOne(ctx, tx, `INSERT INTO teams (id, org_id, name, slug, slug_key, description, privacy, notification_setting, parent_id, created_at, updated_at)
		VALUES (?, `+orgID+`, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		ids.Database(ev.Seq), key(p.Org), p.Name, slug, key(slug), null(p.Description),
		string(p.Privacy), string(p.NotificationSetting), parent, ts(ev), ts(ev)); err != nil {
		return err
	}
	// The creator is the team's maintainer (orgdomain.TeamCreated).
	return execOne(ctx, tx, `INSERT INTO team_members (team_id, org_id, user_id, role)
		VALUES (?, `+orgID+`, `+userID+`, 'maintainer')`, ids.Database(ev.Seq), key(p.Org), key(ev.Actor))
}

func applyTeamChanged(ctx context.Context, tx *sql.Tx, _ eventlog.Event, p orgdomain.TeamChanged) error {
	id, err := findTeam(ctx, tx, p.Org, p.Team)
	if err != nil {
		return err
	}
	if p.Name != nil {
		slug := orgdomain.TeamSlug(*p.Name)
		if err := execOne(ctx, tx, `UPDATE teams SET name = ?, slug = ?, slug_key = ? WHERE id = ?`, *p.Name, slug, key(slug), id); err != nil {
			return err
		}
	}
	if set, v := optStr(p.Description); set {
		if err := execOne(ctx, tx, `UPDATE teams SET description = ? WHERE id = ?`, v, id); err != nil {
			return err
		}
	}
	if p.Privacy != nil {
		if err := execOne(ctx, tx, `UPDATE teams SET privacy = ? WHERE id = ?`, string(*p.Privacy), id); err != nil {
			return err
		}
	}
	if p.NotificationSetting != nil {
		if err := execOne(ctx, tx, `UPDATE teams SET notification_setting = ? WHERE id = ?`, string(*p.NotificationSetting), id); err != nil {
			return err
		}
	}
	if p.Parent != nil {
		var parent any
		if *p.Parent != "" {
			pid, err := findTeam(ctx, tx, p.Org, *p.Parent)
			if err != nil {
				return err
			}
			parent = pid
		}
		if err := execOne(ctx, tx, `UPDATE teams SET parent_id = ? WHERE id = ?`, parent, id); err != nil {
			return err
		}
	}
	return nil
}

// Deleting the row deletes its child teams, and every team's members and
// repositories (the references cascade).
func applyTeamDeleted(ctx context.Context, tx *sql.Tx, _ eventlog.Event, p orgdomain.TeamDeleted) error {
	return execOne(ctx, tx, `DELETE FROM teams WHERE id = `+teamID, key(p.Org), key(p.Team))
}

func applyTeamMemberAdded(ctx context.Context, tx *sql.Tx, _ eventlog.Event, p orgdomain.TeamMemberAdded) error {
	return execOne(ctx, tx, `INSERT INTO team_members (team_id, org_id, user_id, role)
		VALUES (`+teamID+`, `+orgID+`, `+userID+`, ?)
		ON CONFLICT (team_id, user_id) DO UPDATE SET role = excluded.role`,
		key(p.Org), key(p.Team), key(p.Org), key(p.Member), string(p.Role))
}

func applyTeamMemberRemoved(ctx context.Context, tx *sql.Tx, _ eventlog.Event, p orgdomain.TeamMemberRemoved) error {
	return execOne(ctx, tx, `DELETE FROM team_members WHERE team_id = `+teamID+` AND user_id = `+userID,
		key(p.Org), key(p.Team), key(p.Member))
}

func applyTeamRepoAdded(ctx context.Context, tx *sql.Tx, _ eventlog.Event, p orgdomain.TeamRepoAdded) error {
	return execOne(ctx, tx, `INSERT INTO team_repos (team_id, repo_id, permission)
		VALUES (`+teamID+`, (SELECT id FROM repos WHERE full_name_key = ?), ?)
		ON CONFLICT (team_id, repo_id) DO UPDATE SET permission = excluded.permission`,
		key(p.Org), key(p.Team), key(p.Repo), string(p.Permission))
}

func applyTeamRepoRemoved(ctx context.Context, tx *sql.Tx, _ eventlog.Event, p orgdomain.TeamRepoRemoved) error {
	return execOne(ctx, tx, `DELETE FROM team_repos WHERE team_id = `+teamID+` AND repo_id = (SELECT id FROM repos WHERE full_name_key = ?)`,
		key(p.Org), key(p.Team), key(p.Repo))
}
