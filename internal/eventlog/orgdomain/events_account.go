package orgdomain

import (
	"fmt"

	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog"
)

// Event types for accounts: users, and organisations with their profile,
// settings and plan.
const (
	TypeUserCreated        eventlog.Type = "user_created"
	TypeUserProfileChanged eventlog.Type = "user_profile_changed"
	TypeUserTwoFactorSet   eventlog.Type = "user_two_factor_set"
	TypeOrgCreated         eventlog.Type = "org_created"
	TypeOrgProfileChanged  eventlog.Type = "org_profile_changed"
	TypeOrgSettingChanged  eventlog.Type = "org_setting_changed"
	TypeOrgPlanSet         eventlog.Type = "org_plan_set"
)

// UserCreated is a user signing up. The actor is the new user. The user's
// database ID is the event's.
type UserCreated struct {
	Login string `json:"login"`
	Name  string `json:"name,omitempty"`
	// Email is the public email, empty if private.
	Email string `json:"email,omitempty"`
	Bio   string `json:"bio,omitempty"`
}

// EventType implements eventlog.Payload.
func (UserCreated) EventType() eventlog.Type { return TypeUserCreated }

func (p UserCreated) check(d *Domain, ev eventlog.Event) error {
	if err := validLogin(p.Login); err != nil {
		return err
	}
	if ev.Actor != p.Login {
		return fmt.Errorf("%w: a user is created by themselves, not %q", eventlog.ErrNotAllowed, ev.Actor)
	}
	if d.accountTaken(p.Login) {
		return fmt.Errorf("%w: login %q", eventlog.ErrExists, p.Login)
	}
	return nil
}

func (p UserCreated) apply(d *Domain, ev eventlog.Event) {
	d.users[fold(p.Login)] = &user{login: p.Login, id: ev.Seq}
}

// UserProfileChanged is a user editing their own profile. Only the fields
// that are set change; an empty string clears one (card 067: the fields
// GET /users/{username} and GraphQL's User show).
type UserProfileChanged struct {
	Login string  `json:"login"`
	Name  *string `json:"name,omitempty"`
	Email *string `json:"email,omitempty"`
	Bio   *string `json:"bio,omitempty"`
	// The rest of the profile (card 067). Blog is the website, REST's blog
	// and GraphQL's websiteUrl. Hireable is "Available for hire", null on
	// REST until set. Pronouns are GraphQL's alone.
	Company         *string `json:"company,omitempty"`
	Location        *string `json:"location,omitempty"`
	Blog            *string `json:"blog,omitempty"`
	TwitterUsername *string `json:"twitter_username,omitempty"`
	Hireable        *bool   `json:"hireable,omitempty"`
	Pronouns        *string `json:"pronouns,omitempty"`
}

// changesNothing says whether the event sets no field.
func (p UserProfileChanged) changesNothing() bool {
	return p.Name == nil && p.Email == nil && p.Bio == nil && p.Company == nil && p.Location == nil &&
		p.Blog == nil && p.TwitterUsername == nil && p.Hireable == nil && p.Pronouns == nil
}

// EventType implements eventlog.Payload.
func (UserProfileChanged) EventType() eventlog.Type { return TypeUserProfileChanged }

func (p UserProfileChanged) check(d *Domain, ev eventlog.Event) error {
	if _, err := d.user(p.Login); err != nil {
		return err
	}
	if fold(ev.Actor) != fold(p.Login) {
		return fmt.Errorf("%w: only %q can edit their profile, not %q", eventlog.ErrNotAllowed, p.Login, ev.Actor)
	}
	if p.changesNothing() {
		return fmt.Errorf("%w: changes nothing", eventlog.ErrInvalid)
	}
	return nil
}

func (UserProfileChanged) apply(*Domain, eventlog.Event) {}

// TwoFactor is how a user signs in with a second factor, as far as GitHub's
// member filters tell them apart: not at all, by SMS (which GitHub calls
// insecure: GET /orgs/{org}/members?filter=2fa_insecure), or by a method it
// doesn't (an authenticator app, a security key or a passkey).
type TwoFactor string

// Two-factor states. A new user has TwoFactorOff.
const (
	TwoFactorOff    TwoFactor = "off"
	TwoFactorSMS    TwoFactor = "sms"
	TwoFactorSecure TwoFactor = "secure"
)

// UserTwoFactorSet is a user turning two-factor authentication on or off, or
// changing its method.
//
// Not modelled: what an organisation that requires two-factor
// authentication does about it (GitHub removes a member or outside
// collaborator who turns it off, and refuses to let anyone in without it).
// The story keeps such an organisation's people enabled.
type UserTwoFactorSet struct {
	Login  string    `json:"login"`
	Method TwoFactor `json:"method"`
}

// EventType implements eventlog.Payload.
func (UserTwoFactorSet) EventType() eventlog.Type { return TypeUserTwoFactorSet }

func (p UserTwoFactorSet) check(d *Domain, ev eventlog.Event) error {
	if _, err := d.user(p.Login); err != nil {
		return err
	}
	if fold(ev.Actor) != fold(p.Login) {
		return fmt.Errorf("%w: only %q can set their two-factor authentication, not %q", eventlog.ErrNotAllowed, p.Login, ev.Actor)
	}
	switch p.Method {
	case TwoFactorOff, TwoFactorSMS, TwoFactorSecure:
		return nil
	default:
		return fmt.Errorf("%w: two-factor method %q", eventlog.ErrInvalid, p.Method)
	}
}

func (UserTwoFactorSet) apply(*Domain, eventlog.Event) {}

// OrgCreated is a user creating an organisation, and becoming its first
// owner. A new organisation has DefaultSettings.
//
// The harness may create one too: an organisation the world holds only as
// GitHub's record of it, with no members, such as GitHub's first
// organisations that GET /organizations pages through (the fidelity lab
// tells them). Nobody owns it, so nobody can change it.
type OrgCreated struct {
	Login string `json:"login"`
	Name  string `json:"name,omitempty"`
	// Description is the profile's description: nil for none, which GitHub
	// shows as null, and "" for an empty one, which it shows as "" (observed
	// 2026-12-03, org-users: both among its first organisations).
	Description *string `json:"description,omitempty"`
	Email       string  `json:"email,omitempty"`
	Location    string  `json:"location,omitempty"`
}

// EventType implements eventlog.Payload.
func (OrgCreated) EventType() eventlog.Type { return TypeOrgCreated }

func (p OrgCreated) check(d *Domain, ev eventlog.Event) error {
	if err := validLogin(p.Login); err != nil {
		return err
	}
	if ev.Actor != HarnessActor {
		if err := d.requireUserActor(ev); err != nil {
			return err
		}
	}
	if d.accountTaken(p.Login) {
		return fmt.Errorf("%w: login %q", eventlog.ErrExists, p.Login)
	}
	return nil
}

func (p OrgCreated) apply(d *Domain, ev eventlog.Event) {
	members := map[string]*member{}
	if ev.Actor != HarnessActor {
		members[fold(ev.Actor)] = &member{role: RoleAdmin}
	}
	d.orgs[fold(p.Login)] = &org{
		login:    p.Login,
		id:       ev.Seq,
		members:  members,
		Settings: DefaultSettings(),
	}
}

// OrgProfileChanged is an owner editing the profile. Only set fields change.
type OrgProfileChanged struct {
	Org         string  `json:"org"`
	Name        *string `json:"name,omitempty"`
	Description *string `json:"description,omitempty"`
	Email       *string `json:"email,omitempty"`
	Location    *string `json:"location,omitempty"`
}

// EventType implements eventlog.Payload.
func (OrgProfileChanged) EventType() eventlog.Type { return TypeOrgProfileChanged }

func (p OrgProfileChanged) check(d *Domain, ev eventlog.Event) error {
	if _, err := d.requireOwner(p.Org, ev); err != nil {
		return err
	}
	if p.Name == nil && p.Description == nil && p.Email == nil && p.Location == nil {
		return fmt.Errorf("%w: changes nothing", eventlog.ErrInvalid)
	}
	return nil
}

func (OrgProfileChanged) apply(*Domain, eventlog.Event) {}

// OrgSettingChanged is an owner changing settings that affect reads. Only set
// fields change.
type OrgSettingChanged struct {
	Org                            string      `json:"org"`
	DefaultRepositoryPermission    *Permission `json:"default_repository_permission,omitempty"`
	TwoFactorRequired              *bool       `json:"two_factor_required,omitempty"`
	MembersCanCreateRepositories   *bool       `json:"members_can_create_repositories,omitempty"`
	MembersCanForkPrivateRepos     *bool       `json:"members_can_fork_private_repositories,omitempty"`
	MembersCanChangeRepoVisibility *bool       `json:"members_can_change_repo_visibility,omitempty"`
}

// EventType implements eventlog.Payload.
func (OrgSettingChanged) EventType() eventlog.Type { return TypeOrgSettingChanged }

func (p OrgSettingChanged) check(d *Domain, ev eventlog.Event) error {
	if _, err := d.requireOwner(p.Org, ev); err != nil {
		return err
	}
	if p.DefaultRepositoryPermission == nil && p.TwoFactorRequired == nil &&
		p.MembersCanCreateRepositories == nil && p.MembersCanForkPrivateRepos == nil &&
		p.MembersCanChangeRepoVisibility == nil {
		return fmt.Errorf("%w: changes nothing", eventlog.ErrInvalid)
	}
	if bp := p.DefaultRepositoryPermission; bp != nil && !bp.validBase() {
		return fmt.Errorf("%w: base permission %q (want none, read, write or admin)", eventlog.ErrInvalid, *bp)
	}
	return nil
}

func (p OrgSettingChanged) apply(d *Domain, _ eventlog.Event) {
	o := d.orgs[fold(p.Org)]
	if p.DefaultRepositoryPermission != nil {
		o.BasePermission = *p.DefaultRepositoryPermission
	}
	if p.MembersCanCreateRepositories != nil {
		o.MembersCanCreateRepos = *p.MembersCanCreateRepositories
	}
	if p.MembersCanChangeRepoVisibility != nil {
		o.MembersCanChangeRepoVisibility = *p.MembersCanChangeRepoVisibility
	}
	if p.TwoFactorRequired != nil {
		o.TwoFactorRequired = *p.TwoFactorRequired
	}
	if p.MembersCanForkPrivateRepos != nil {
		o.MembersCanForkPrivateRepos = *p.MembersCanForkPrivateRepos
	}
}

// OrgPlanSet is the harness setting an organisation's plan, which GitHub's
// billing does in reality. Seats filled are derived by the projection.
type OrgPlanSet struct {
	Org          string `json:"org"`
	Name         string `json:"name"`
	Space        int    `json:"space"`
	PrivateRepos int    `json:"private_repos"`
	Seats        int    `json:"seats"`
}

// EventType implements eventlog.Payload.
func (OrgPlanSet) EventType() eventlog.Type { return TypeOrgPlanSet }

func (p OrgPlanSet) check(d *Domain, ev eventlog.Event) error {
	if ev.Actor != HarnessActor {
		return fmt.Errorf("%w: only the harness sets a plan, not %q", eventlog.ErrNotAllowed, ev.Actor)
	}
	if _, err := d.org(p.Org); err != nil {
		return err
	}
	if p.Name == "" || p.Space < 0 || p.PrivateRepos < 0 || p.Seats < 0 {
		return fmt.Errorf("%w: plan needs a name and non-negative numbers", eventlog.ErrInvalid)
	}
	return nil
}

func (OrgPlanSet) apply(*Domain, eventlog.Event) {}
