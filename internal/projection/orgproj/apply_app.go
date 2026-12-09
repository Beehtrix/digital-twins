package orgproj

import (
	"context"
	"database/sql"
	"maps"
	"slices"

	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog"
	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog/orgdomain"
	"github.com/jay-aye-see-kay/digital-twins/internal/ids"
)

// applyAppRegistered creates the App and its bot, which share the event's ID
// and are different kinds, so their node IDs differ. The bot's login is
// "<slug>[bot]".
func applyAppRegistered(ctx context.Context, tx *sql.Tx, ev eventlog.Event, p orgdomain.AppRegistered) error {
	login := p.Slug + orgdomain.BotSuffix
	if err := exec(ctx, tx, insertActor, ev.Seq, "Bot", login, key(login), nil, nil, nil, nil, ts(ev), ts(ev)); err != nil {
		return err
	}
	if err := execOne(ctx, tx, `INSERT INTO apps (id, slug, slug_key, name, description, owner_id, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, `+ownerID+`, ?, ?)`,
		ev.Seq, p.Slug, key(p.Slug), p.Name, null(p.Description), key(p.Owner), ts(ev), ts(ev)); err != nil {
		return err
	}
	clientID := p.ClientID
	if clientID == "" {
		clientID = ids.AppClientID(ev.Seq)
	}
	if err := execOne(ctx, tx, `INSERT INTO app_details (app_id, client_id, url, public_key, permissions_told, public) VALUES (?, ?, ?, ?, ?, ?)`,
		ev.Seq, clientID, null(p.URL), null(p.PublicKey), p.Permissions != nil, p.Public); err != nil {
		return err
	}
	for _, name := range slices.Sorted(maps.Keys(p.Permissions)) {
		if err := exec(ctx, tx, `INSERT INTO app_permissions (app_id, name, level) VALUES (?, ?, ?)`, ev.Seq, name, p.Permissions[name]); err != nil {
			return err
		}
	}
	return nil
}

// applyAppPermissionsChanged replaces what the App asks for; its
// updated_at is bumpRules'.
func applyAppPermissionsChanged(ctx context.Context, tx *sql.Tx, _ eventlog.Event, p orgdomain.AppPermissionsChanged) error {
	const app = `(SELECT id FROM apps WHERE slug_key = ?)`
	if err := exec(ctx, tx, `DELETE FROM app_permissions WHERE app_id = `+app, key(p.App)); err != nil {
		return err
	}
	if err := execOne(ctx, tx, `UPDATE app_details SET permissions_told = 1 WHERE app_id = `+app, key(p.App)); err != nil {
		return err
	}
	for _, name := range slices.Sorted(maps.Keys(p.Permissions)) {
		if err := exec(ctx, tx, `INSERT INTO app_permissions (app_id, name, level) VALUES (`+app+`, ?, ?)`, key(p.App), name, p.Permissions[name]); err != nil {
			return err
		}
	}
	return nil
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

// findInstallation returns the installation's ID, which the log's validation
// guarantees exists.
func findInstallation(ctx context.Context, tx *sql.Tx, app, org string) (int64, error) {
	var id sql.NullInt64
	if err := tx.QueryRowContext(ctx, `SELECT `+installationID, key(app), key(org)).Scan(&id); err != nil {
		return 0, notFoundErr(err)
	}
	if !id.Valid {
		return 0, notFoundErr(sql.ErrNoRows)
	}
	return id.Int64, nil
}

// applyAppInstallationChanged records the new selection and permissions; the
// installation's updated_at is bumpRules'.
func applyAppInstallationChanged(ctx context.Context, tx *sql.Tx, _ eventlog.Event, p orgdomain.AppInstallationChanged) error {
	id, err := findInstallation(ctx, tx, p.App, p.Org)
	if err != nil {
		return err
	}
	if err := execOne(ctx, tx, `UPDATE installations SET selection = ? WHERE id = ?`, string(p.Selection), id); err != nil {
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
	id, err := findInstallation(ctx, tx, p.App, p.Org)
	if err != nil {
		return err
	}
	// An installation may have no repositories (selection all), so only the
	// installation itself must be found.
	for _, query := range []string{
		`DELETE FROM installation_repos WHERE installation_id = ?`,
		`DELETE FROM installation_permissions WHERE installation_id = ?`,
	} {
		if err := exec(ctx, tx, query, id); err != nil {
			return err
		}
	}
	return execOne(ctx, tx, `DELETE FROM installations WHERE id = ?`, id)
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
