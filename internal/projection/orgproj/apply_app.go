package orgproj

import (
	"context"
	"database/sql"
	"maps"
	"slices"

	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog"
	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog/orgdomain"
)

// applyAppRegistered creates the App and its bot, which share the event's ID
// and are different kinds, so their node IDs differ. The bot's login is
// "<slug>[bot]".
func applyAppRegistered(ctx context.Context, tx *sql.Tx, ev eventlog.Event, p orgdomain.AppRegistered) error {
	login := p.Slug + orgdomain.BotSuffix
	if err := exec(ctx, tx, insertActor, ev.Seq, "Bot", login, key(login), nil, nil, nil, nil, ts(ev), ts(ev)); err != nil {
		return err
	}
	return exec(ctx, tx, `INSERT INTO apps (id, slug, slug_key, name, description, owner_id, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, `+ownerID+`, ?, ?)`,
		ev.Seq, p.Slug, key(p.Slug), p.Name, null(p.Description), key(p.Owner), ts(ev), ts(ev))
}

const installationID = `(SELECT id FROM installations
	WHERE app_id = (SELECT id FROM apps WHERE slug_key = ?) AND org_id = ` + orgID + `)`

func applyAppInstalled(ctx context.Context, tx *sql.Tx, ev eventlog.Event, p orgdomain.AppInstalled) error {
	if err := exec(ctx, tx, `INSERT INTO installations (id, app_id, org_id, selection, created_at, updated_at)
		VALUES (?, (SELECT id FROM apps WHERE slug_key = ?), `+orgID+`, ?, ?, ?)`,
		ev.Seq, key(p.App), key(p.Org), string(p.Selection), ts(ev), ts(ev)); err != nil {
		return err
	}
	return setInstallationDetails(ctx, tx, ev.Seq, p.Org, p.Repos, p.Permissions)
}

func applyAppInstallationChanged(ctx context.Context, tx *sql.Tx, ev eventlog.Event, p orgdomain.AppInstallationChanged) error {
	var id int64
	if err := tx.QueryRowContext(ctx, `SELECT `+installationID, key(p.App), key(p.Org)).Scan(&id); err != nil {
		return queryErr(err)
	}
	if err := exec(ctx, tx, `UPDATE installations SET selection = ?, updated_at = ? WHERE id = ?`, string(p.Selection), ts(ev), id); err != nil {
		return err
	}
	if err := exec(ctx, tx, `DELETE FROM installation_repos WHERE installation_id = ?`, id); err != nil {
		return err
	}
	if err := exec(ctx, tx, `DELETE FROM installation_permissions WHERE installation_id = ?`, id); err != nil {
		return err
	}
	return setInstallationDetails(ctx, tx, id, p.Org, p.Repos, p.Permissions)
}

func applyAppUninstalled(ctx context.Context, tx *sql.Tx, _ eventlog.Event, p orgdomain.AppUninstalled) error {
	var id int64
	if err := tx.QueryRowContext(ctx, `SELECT `+installationID, key(p.App), key(p.Org)).Scan(&id); err != nil {
		return queryErr(err)
	}
	for _, table := range []string{
		`DELETE FROM installation_repos WHERE installation_id = ?`,
		`DELETE FROM installation_permissions WHERE installation_id = ?`,
		`DELETE FROM installations WHERE id = ?`,
	} {
		if err := exec(ctx, tx, table, id); err != nil {
			return err
		}
	}
	return nil
}

// setInstallationDetails writes an installation's repositories and
// permissions, in sorted order so the writes don't depend on map order.
func setInstallationDetails(ctx context.Context, tx *sql.Tx, id int64, org string, repos []string, perms map[string]string) error {
	for _, name := range repos {
		if err := exec(ctx, tx, `INSERT INTO installation_repos (installation_id, repo_id) VALUES (?, `+repoID+`)`,
			id, key(org+"/"+name)); err != nil {
			return err
		}
	}
	for _, name := range slices.Sorted(maps.Keys(perms)) {
		if err := exec(ctx, tx, `INSERT INTO installation_permissions (installation_id, name, level) VALUES (?, ?, ?)`,
			id, name, perms[name]); err != nil {
			return err
		}
	}
	return nil
}
