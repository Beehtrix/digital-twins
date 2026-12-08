package orgproj

import (
	"context"
	"database/sql"

	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog"
	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog/orgdomain"
	"github.com/jay-aye-see-kay/digital-twins/internal/ids"
)

// Repository invitations (card 036): a pending row until the invitee accepts,
// which turns it into a collaborations row, or it is removed.

func applyCollaboratorInvited(ctx context.Context, tx *sql.Tx, ev eventlog.Event, p orgdomain.CollaboratorInvited) error {
	return execOne(ctx, tx, `INSERT INTO repo_invitations (id, repo_id, invitee_id, inviter_id, permission, created_at)
		VALUES (?, `+repoID+`, `+userID+`, (SELECT id FROM actors WHERE login_key = ?), ?, ?)`,
		ids.Database(ev.Seq), key(p.Repo), key(p.User), key(ev.Actor), string(p.Permission), ts(ev))
}

func applyCollaboratorInvitationAccepted(ctx context.Context, tx *sql.Tx, _ eventlog.Event, p orgdomain.CollaboratorInvitationAccepted) error {
	if err := execOne(ctx, tx, `INSERT INTO collaborations (repo_id, user_id, permission)
		SELECT repo_id, invitee_id, permission FROM repo_invitations
		WHERE repo_id = `+repoID+` AND invitee_id = `+userID,
		key(p.Repo), key(p.User)); err != nil {
		return err
	}
	return deleteInvitation(ctx, tx, p.Repo, p.User)
}

func applyCollaboratorInvitationRemoved(ctx context.Context, tx *sql.Tx, _ eventlog.Event, p orgdomain.CollaboratorInvitationRemoved) error {
	return deleteInvitation(ctx, tx, p.Repo, p.User)
}

func applyCollaboratorInvitationDeclined(ctx context.Context, tx *sql.Tx, _ eventlog.Event, p orgdomain.CollaboratorInvitationDeclined) error {
	return deleteInvitation(ctx, tx, p.Repo, p.User)
}

func applyCollaboratorInvitationChanged(ctx context.Context, tx *sql.Tx, _ eventlog.Event, p orgdomain.CollaboratorInvitationChanged) error {
	return execOne(ctx, tx, `UPDATE repo_invitations SET permission = ? WHERE repo_id = `+repoID+` AND invitee_id = `+userID,
		string(p.Permission), key(p.Repo), key(p.User))
}

func deleteInvitation(ctx context.Context, tx *sql.Tx, repo, user string) error {
	return execOne(ctx, tx, `DELETE FROM repo_invitations WHERE repo_id = `+repoID+` AND invitee_id = `+userID,
		key(repo), key(user))
}
