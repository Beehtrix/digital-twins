package orgdomain

import (
	"fmt"
	"time"

	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog"
)

// Event types for repository invitations: how a user who isn't a member of
// the owning organisation becomes a collaborator (card 036).
const (
	TypeCollaboratorInvited            eventlog.Type = "collaborator_invited"
	TypeCollaboratorInvitationAccepted eventlog.Type = "collaborator_invitation_accepted"
	TypeCollaboratorInvitationRemoved  eventlog.Type = "collaborator_invitation_removed"
)

// InvitationLifetime is how long a repository invitation can be accepted:
// after it, the invitation reads as expired and can't be (believed: GitHub's
// docs on inviting collaborators say invitations expire after seven days; the
// org-reads capture only shows a fresh one, expired false).
const InvitationLifetime = 7 * 24 * time.Hour

// invitation is a pending repository invitation.
type invitation struct {
	permission Permission
	at         time.Time
}

// CollaboratorInvited is a repository admin adding a collaborator who isn't a
// member of the owning organisation (or anyone, on a user's repository):
// GitHub creates a pending invitation, and the grant only takes effect when
// the invitee accepts (captured: org-reads, admin's PUT collaborators for
// ghtwin-charlie is a 201 with the invitation). An active member is added
// directly, with no invitation, so for one this is refused: tell it as
// collaborator_added. collaborator_added also seeds an outside collaborator
// without the invitation, as a shortcut. The invitation's ID is this event's
// sequence, its time the event's, its inviter the event's actor.
type CollaboratorInvited struct {
	Repo       string     `json:"repo"`
	User       string     `json:"user"`
	Permission Permission `json:"permission"`
}

// EventType implements eventlog.Payload.
func (CollaboratorInvited) EventType() eventlog.Type { return TypeCollaboratorInvited }

func (p CollaboratorInvited) check(d *Domain, ev eventlog.Event) error {
	r, err := d.checkCollaboration(p.Repo, p.User, p.Permission, ev)
	if err != nil {
		return err
	}
	if _, ok := r.collaborators[fold(p.User)]; ok {
		return fmt.Errorf("%w: %q is already a collaborator on %s", eventlog.ErrExists, p.User, r.fullName())
	}
	if _, ok := r.invitations[fold(p.User)]; ok {
		return fmt.Errorf("%w: %q is already invited to %s", eventlog.ErrExists, p.User, r.fullName())
	}
	if r.ownerIsOrg {
		if m := d.orgs[fold(r.owner)].members[fold(p.User)]; m != nil && !m.pending {
			return fmt.Errorf("%w: %q is a member of %s, so GitHub adds them directly: tell it as collaborator_added",
				eventlog.ErrInvalid, p.User, r.owner)
		}
	}
	return nil
}

func (p CollaboratorInvited) apply(d *Domain, ev eventlog.Event) {
	r := d.repos[fold(p.Repo)]
	if r.invitations == nil {
		r.invitations = map[string]invitation{}
	}
	r.invitations[fold(p.User)] = invitation{permission: p.Permission, at: ev.At}
}

// CollaboratorInvitationAccepted is the invitee accepting a repository
// invitation before it expires: they become a collaborator at the invited
// permission, and the invitation is gone (captured: org-reads, the
// invitations list is empty after charlie accepts).
type CollaboratorInvitationAccepted struct {
	Repo string `json:"repo"`
	User string `json:"user"`
}

// EventType implements eventlog.Payload.
func (CollaboratorInvitationAccepted) EventType() eventlog.Type {
	return TypeCollaboratorInvitationAccepted
}

func (p CollaboratorInvitationAccepted) check(d *Domain, ev eventlog.Event) error {
	r, in, err := d.pendingInvitation(p.Repo, p.User, ev)
	if err != nil {
		return err
	}
	if fold(ev.Actor) != fold(p.User) {
		return fmt.Errorf("%w: only %q can accept their invitation, not %q", eventlog.ErrNotAllowed, p.User, ev.Actor)
	}
	if !ev.At.Before(in.at.Add(InvitationLifetime)) {
		return fmt.Errorf("%w: %q's invitation to %s has expired", eventlog.ErrNotAllowed, p.User, r.fullName())
	}
	return nil
}

func (p CollaboratorInvitationAccepted) apply(d *Domain, _ eventlog.Event) {
	r := d.repos[fold(p.Repo)]
	r.collaborators[fold(p.User)] = r.invitations[fold(p.User)].permission
	delete(r.invitations, fold(p.User))
}

// CollaboratorInvitationRemoved is a repository admin cancelling a pending
// invitation, or the invitee declining it, expired or not (believed: GitHub's
// DELETE /repos/{o}/{r}/invitations/{id} and DELETE
// /user/repository_invitations/{id}; neither was captured on a pending
// invitation).
type CollaboratorInvitationRemoved struct {
	Repo string `json:"repo"`
	User string `json:"user"`
}

// EventType implements eventlog.Payload.
func (CollaboratorInvitationRemoved) EventType() eventlog.Type {
	return TypeCollaboratorInvitationRemoved
}

func (p CollaboratorInvitationRemoved) check(d *Domain, ev eventlog.Event) error {
	r, _, err := d.pendingInvitation(p.Repo, p.User, ev)
	if err != nil {
		return err
	}
	if fold(ev.Actor) != fold(p.User) && !d.effective(ev.Actor, r).AtLeast(Admin) {
		return fmt.Errorf("%w: %q can't remove %q's invitation to %s", eventlog.ErrNotAllowed, ev.Actor, p.User, r.fullName())
	}
	return nil
}

func (p CollaboratorInvitationRemoved) apply(d *Domain, _ eventlog.Event) {
	delete(d.repos[fold(p.Repo)].invitations, fold(p.User))
}

// pendingInvitation finds a user's invitation to a repository.
func (d *Domain) pendingInvitation(repoName, login string, ev eventlog.Event) (*repo, invitation, error) {
	if err := d.requireActor(ev); err != nil {
		return nil, invitation{}, err
	}
	r, err := d.repo(repoName)
	if err != nil {
		return nil, invitation{}, err
	}
	in, ok := r.invitations[fold(login)]
	if !ok {
		return nil, invitation{}, fmt.Errorf("%w: no invitation for %q to %s", eventlog.ErrReference, login, r.fullName())
	}
	return r, in, nil
}
