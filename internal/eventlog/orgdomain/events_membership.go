package orgdomain

import (
	"fmt"

	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog"
)

// Event types for membership.
const (
	TypeMemberInvited        eventlog.Type = "member_invited"
	TypeInvitationAccepted   eventlog.Type = "invitation_accepted"
	TypeMemberRoleChanged    eventlog.Type = "member_role_changed"
	TypeMembershipPublicised eventlog.Type = "membership_publicised"
	TypeMembershipConcealed  eventlog.Type = "membership_concealed"
	TypeMemberRemoved        eventlog.Type = "member_removed"
)

// MemberInvited is an owner inviting a user, creating a pending membership.
type MemberInvited struct {
	Org     string `json:"org"`
	Invitee string `json:"invitee"`
	Role    Role   `json:"role"`
}

// EventType implements eventlog.Payload.
func (MemberInvited) EventType() eventlog.Type { return TypeMemberInvited }

func (p MemberInvited) check(d *Domain, ev eventlog.Event) error {
	o, err := d.requireOwner(p.Org, ev)
	if err != nil {
		return err
	}
	if _, err := d.user(p.Invitee); err != nil {
		return err
	}
	if !p.Role.valid() {
		return fmt.Errorf("%w: role %q (want member or admin)", eventlog.ErrInvalid, p.Role)
	}
	if m := o.members[fold(p.Invitee)]; m != nil {
		return fmt.Errorf("%w: %q is already a member or invited to %s", eventlog.ErrExists, p.Invitee, o.login)
	}
	return d.blockedFromOrg(o, p.Invitee) // card 078
}

func (p MemberInvited) apply(d *Domain, _ eventlog.Event) {
	d.orgs[fold(p.Org)].members[fold(p.Invitee)] = &member{role: p.Role, pending: true}
}

// InvitationAccepted is the invitee accepting, making the membership active.
// The twin seeds this directly.
type InvitationAccepted struct {
	Org     string `json:"org"`
	Invitee string `json:"invitee"`
}

// EventType implements eventlog.Payload.
func (InvitationAccepted) EventType() eventlog.Type { return TypeInvitationAccepted }

func (p InvitationAccepted) check(d *Domain, ev eventlog.Event) error {
	if err := d.requireActor(ev); err != nil {
		return err
	}
	o, err := d.org(p.Org)
	if err != nil {
		return err
	}
	if fold(ev.Actor) != fold(p.Invitee) {
		return fmt.Errorf("%w: only %q can accept their invitation, not %q", eventlog.ErrNotAllowed, p.Invitee, ev.Actor)
	}
	if m := o.members[fold(p.Invitee)]; m == nil || !m.pending {
		return fmt.Errorf("%w: no pending invitation for %q to %s", eventlog.ErrReference, p.Invitee, o.login)
	}
	return d.blockedFromOrg(o, p.Invitee) // card 078: an owner's block since the invitation
}

func (p InvitationAccepted) apply(d *Domain, _ eventlog.Event) {
	d.orgs[fold(p.Org)].members[fold(p.Invitee)].pending = false
}

// MemberRoleChanged is an owner setting an active member's role. An
// organisation always keeps at least one owner.
type MemberRoleChanged struct {
	Org    string `json:"org"`
	Member string `json:"member"`
	Role   Role   `json:"role"`
}

// EventType implements eventlog.Payload.
func (MemberRoleChanged) EventType() eventlog.Type { return TypeMemberRoleChanged }

func (p MemberRoleChanged) check(d *Domain, ev eventlog.Event) error {
	o, err := d.requireOwner(p.Org, ev)
	if err != nil {
		return err
	}
	if !p.Role.valid() {
		return fmt.Errorf("%w: role %q (want member or admin)", eventlog.ErrInvalid, p.Role)
	}
	m, err := o.activeMember(p.Member)
	if err != nil {
		return err
	}
	if m.role == RoleAdmin && p.Role != RoleAdmin && o.ownerCount() == 1 { // believed: see ownerCount
		return fmt.Errorf("%w: %q is the last owner of %s", eventlog.ErrNotAllowed, p.Member, o.login)
	}
	return nil
}

func (p MemberRoleChanged) apply(d *Domain, _ eventlog.Event) {
	d.orgs[fold(p.Org)].members[fold(p.Member)].role = p.Role
}

// MembershipPublicised is a member making their own membership public.
type MembershipPublicised struct {
	Org    string `json:"org"`
	Member string `json:"member"`
}

// EventType implements eventlog.Payload.
func (MembershipPublicised) EventType() eventlog.Type { return TypeMembershipPublicised }

func (p MembershipPublicised) check(d *Domain, ev eventlog.Event) error {
	return checkOwnMembership(d, ev, p.Org, p.Member)
}

func (p MembershipPublicised) apply(d *Domain, _ eventlog.Event) {
	d.orgs[fold(p.Org)].members[fold(p.Member)].public = true
}

// MembershipConcealed is a member making their own membership private again.
type MembershipConcealed struct {
	Org    string `json:"org"`
	Member string `json:"member"`
}

// EventType implements eventlog.Payload.
func (MembershipConcealed) EventType() eventlog.Type { return TypeMembershipConcealed }

func (p MembershipConcealed) check(d *Domain, ev eventlog.Event) error {
	return checkOwnMembership(d, ev, p.Org, p.Member)
}

func (p MembershipConcealed) apply(d *Domain, _ eventlog.Event) {
	d.orgs[fold(p.Org)].members[fold(p.Member)].public = false
}

// checkOwnMembership allows only an active member to change their own
// membership's visibility. believed: GitHub lets owners conceal but not
// publicise other people's, and the twin allows neither (domain.md, Membership
// causes); the org docs on publicising membership.
func checkOwnMembership(d *Domain, ev eventlog.Event, orgLogin, memberLogin string) error {
	if err := d.requireActor(ev); err != nil {
		return err
	}
	o, err := d.org(orgLogin)
	if err != nil {
		return err
	}
	if _, err := o.activeMember(memberLogin); err != nil {
		return err
	}
	if fold(ev.Actor) != fold(memberLogin) {
		return fmt.Errorf("%w: only %q can change their membership's visibility, not %q", eventlog.ErrNotAllowed, memberLogin, ev.Actor)
	}
	return nil
}

// MemberRemoved is an owner removing a member or cancelling an invitation, or
// the member leaving or declining.
//
// believed (open in docs/domain.md): the member's direct repository grants
// survive, which makes them an outside collaborator. GitHub may instead remove
// them; a recording settles it. Their base-permission access ends either way.
type MemberRemoved struct {
	Org    string `json:"org"`
	Member string `json:"member"`
}

// EventType implements eventlog.Payload.
func (MemberRemoved) EventType() eventlog.Type { return TypeMemberRemoved }

func (p MemberRemoved) check(d *Domain, ev eventlog.Event) error {
	if err := d.requireActor(ev); err != nil {
		return err
	}
	o, err := d.org(p.Org)
	if err != nil {
		return err
	}
	m := o.members[fold(p.Member)]
	if m == nil {
		return fmt.Errorf("%w: %q is not a member of %s", eventlog.ErrReference, p.Member, o.login)
	}
	if fold(ev.Actor) != fold(p.Member) && !o.isOwner(ev.Actor) {
		return fmt.Errorf("%w: %q can't remove %q from %s", eventlog.ErrNotAllowed, ev.Actor, p.Member, o.login)
	}
	if !m.pending && m.role == RoleAdmin && o.ownerCount() == 1 { // believed: see ownerCount
		return fmt.Errorf("%w: %q is the last owner of %s", eventlog.ErrNotAllowed, p.Member, o.login)
	}
	return nil
}

func (p MemberRemoved) apply(d *Domain, _ eventlog.Event) {
	delete(d.orgs[fold(p.Org)].members, fold(p.Member))
	d.dropFromTeams(p.Org, p.Member)
}

func (o *org) activeMember(login string) (*member, error) {
	m := o.members[fold(login)]
	if m == nil || m.pending {
		return nil, fmt.Errorf("%w: %q is not an active member of %s", eventlog.ErrReference, login, o.login)
	}
	return m, nil
}
