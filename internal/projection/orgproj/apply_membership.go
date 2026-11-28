package orgproj

import (
	"context"
	"database/sql"

	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog"
	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog/orgdomain"
	"github.com/jay-aye-see-kay/digital-twins/internal/ids"
)

const (
	orgID  = `(SELECT id FROM actors WHERE login_key = ? AND kind = 'Organization')`
	userID = `(SELECT id FROM actors WHERE login_key = ? AND kind = 'User')`
)

func applyMemberInvited(ctx context.Context, tx *sql.Tx, ev eventlog.Event, p orgdomain.MemberInvited) error {
	return execOne(ctx, tx, `INSERT INTO memberships (org_id, user_id, role, state, public, invitation_id, invited_at, invited_by)
		VALUES (`+orgID+`, `+userID+`, ?, 'pending', 0, ?, ?, (SELECT id FROM actors WHERE login_key = ?))`,
		key(p.Org), key(p.Invitee), string(p.Role), ids.Database(ev.Seq), ts(ev), key(ev.Actor))
}

func applyInvitationAccepted(ctx context.Context, tx *sql.Tx, _ eventlog.Event, p orgdomain.InvitationAccepted) error {
	return execOne(ctx, tx, `UPDATE memberships SET state = 'active' WHERE org_id = `+orgID+` AND user_id = `+userID,
		key(p.Org), key(p.Invitee))
}

func applyMemberRoleChanged(ctx context.Context, tx *sql.Tx, _ eventlog.Event, p orgdomain.MemberRoleChanged) error {
	return execOne(ctx, tx, `UPDATE memberships SET role = ? WHERE org_id = `+orgID+` AND user_id = `+userID,
		string(p.Role), key(p.Org), key(p.Member))
}

func applyMembershipPublicised(ctx context.Context, tx *sql.Tx, _ eventlog.Event, p orgdomain.MembershipPublicised) error {
	return setPublic(ctx, tx, p.Org, p.Member, 1)
}

func applyMembershipConcealed(ctx context.Context, tx *sql.Tx, _ eventlog.Event, p orgdomain.MembershipConcealed) error {
	return setPublic(ctx, tx, p.Org, p.Member, 0)
}

func setPublic(ctx context.Context, tx *sql.Tx, org, member string, public int) error {
	return execOne(ctx, tx, `UPDATE memberships SET public = ? WHERE org_id = `+orgID+` AND user_id = `+userID,
		public, key(org), key(member))
}

// A removed member's direct grants stay (believed, as in orgdomain), so only
// the membership row goes; the permissions system drops their base access.
func applyMemberRemoved(ctx context.Context, tx *sql.Tx, _ eventlog.Event, p orgdomain.MemberRemoved) error {
	return execOne(ctx, tx, `DELETE FROM memberships WHERE org_id = `+orgID+` AND user_id = `+userID,
		key(p.Org), key(p.Member))
}
