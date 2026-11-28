package orgdomain

import (
	"fmt"
	"strings"

	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog"
)

// Domain is the organisation domain: it implements eventlog.Domain and keeps
// the index its rules read. Create one with New. Later domains hold a *Domain
// and use its read methods.
type Domain struct {
	users         map[string]*user
	orgs          map[string]*org
	repos         map[string]*repo // by lowercase "owner/name"
	apps          map[string]*app
	installations map[string]*installation // by lowercase "org/slug"
}

type user struct {
	login string
}

type member struct {
	role    Role
	pending bool
	public  bool
}

type org struct {
	login   string
	members map[string]*member

	orgSettings
}

// orgSettings are the settings that the rules read.
type orgSettings struct {
	basePermission                 Permission
	membersCanCreateRepos          bool
	membersCanChangeRepoVisibility bool
}

// defaultOrgSettings are a new organisation's settings.
//
// believed: the defaults GitHub gives a new organisation (base permission
// read, members can create repositories, repository admins can't change
// visibility), from GitHub's organisation settings docs; the test org turned
// member repository creation off. Not recorded.
func defaultOrgSettings() orgSettings {
	return orgSettings{basePermission: Read, membersCanCreateRepos: true, membersCanChangeRepoVisibility: false}
}

type repo struct {
	owner         string
	ownerIsOrg    bool
	name          string
	visibility    Visibility
	archived      bool
	collaborators map[string]Permission
	parent        string // the source's full name, for a fork
}

type app struct {
	slug  string
	owner string
}

type installation struct {
	selection   Selection
	repos       map[string]bool // lowercase names, when selected
	permissions map[string]string
}

// New returns an empty organisation domain.
func New() *Domain {
	return &Domain{
		users:         map[string]*user{},
		orgs:          map[string]*org{},
		repos:         map[string]*repo{},
		apps:          map[string]*app{},
		installations: map[string]*installation{},
	}
}

var _ eventlog.Domain = (*Domain)(nil)

// payload is an organisation-domain payload: an event type that validates
// and applies itself.
type payload interface {
	eventlog.Payload
	check(d *Domain, ev eventlog.Event) error
	apply(d *Domain, ev eventlog.Event)
}

// Payloads implements eventlog.Domain.
func (*Domain) Payloads() []eventlog.Payload {
	return []eventlog.Payload{
		UserCreated{}, UserProfileChanged{},
		OrgCreated{}, OrgProfileChanged{}, OrgSettingChanged{}, OrgPlanSet{},
		MemberInvited{}, InvitationAccepted{}, MemberRoleChanged{},
		MembershipPublicised{}, MembershipConcealed{}, MemberRemoved{},
		RepoCreated{}, RepoSettingsChanged{}, RepoVisibilityChanged{},
		RepoArchived{}, RepoUnarchived{}, RepoForked{},
		CollaboratorAdded{}, CollaboratorPermissionChanged{}, CollaboratorRemoved{},
		AppRegistered{}, AppInstalled{}, AppInstallationChanged{}, AppUninstalled{},
	}
}

// Check implements eventlog.Domain.
func (d *Domain) Check(ev eventlog.Event) error {
	p, ok := ev.Payload.(payload)
	if !ok {
		return fmt.Errorf("%w: %T is not an organisation event", eventlog.ErrInvalid, ev.Payload)
	}
	return p.check(d, ev)
}

// Apply implements eventlog.Domain.
func (d *Domain) Apply(ev eventlog.Event) {
	if p, ok := ev.Payload.(payload); ok {
		p.apply(d, ev)
	}
}

// ActorExists reports whether login is something that can act: a user, an
// App's bot, or the harness.
func (d *Domain) ActorExists(login string) bool {
	if login == HarnessActor {
		return true
	}
	if slug, ok := strings.CutSuffix(login, BotSuffix); ok {
		_, found := d.apps[fold(slug)]
		return found
	}
	_, found := d.users[fold(login)]
	return found
}

// RepoExists reports whether the repository "owner/name" exists.
func (d *Domain) RepoExists(fullName string) bool {
	_, ok := d.repos[fold(fullName)]
	return ok
}

// Permission is the actor's effective permission on a repository, by the rule
// in docs/domain.md: the highest of organisation ownership, base permission
// for members, a direct collaboration, and read on a public repository. An
// App's bot gets what its installation gives (believed: a coarse
// approximation of GitHub's per-resource permissions, invented for the twin:
// write if any permission is write or admin, else read; see the backlog card
// app-bot-permissions). The result is None when the
// actor can't see the repository, and ok is false if there is no such
// repository. Teams are not modelled.
func (d *Domain) Permission(actor, fullName string) (p Permission, ok bool) {
	r, ok := d.repos[fold(fullName)]
	if !ok {
		return None, false
	}
	return d.effective(actor, r), true
}

// Parent returns the full name of the repository this one was forked from.
func (d *Domain) Parent(fullName string) (parent string, ok bool) {
	r, found := d.repos[fold(fullName)]
	if !found || r.parent == "" {
		return "", false
	}
	return r.parent, true
}

// CanRead reports whether the actor can see the repository, which is the rule
// behind a 404 on REST and NOT_FOUND on GraphQL for private repositories.
func (d *Domain) CanRead(actor, fullName string) bool {
	p, ok := d.Permission(actor, fullName)
	return ok && p.AtLeast(Read)
}

func (d *Domain) effective(actor string, r *repo) Permission {
	best := None
	raise := func(p Permission) {
		if p.Rank() > best.Rank() {
			best = p
		}
	}
	if r.visibility == Public {
		raise(Read)
	}
	if p, ok := r.collaborators[fold(actor)]; ok {
		raise(p)
	}
	if !r.ownerIsOrg {
		if fold(actor) == fold(r.owner) {
			raise(Admin)
		}
		return best
	}
	o := d.orgs[fold(r.owner)]
	raise(o.memberPermission(actor))
	raise(d.botPermission(actor, o, r))
	return best
}

// memberPermission is what an active member gets from the organisation
// itself: admin for an owner, else the base permission.
func (o *org) memberPermission(login string) Permission {
	m := o.members[fold(login)]
	switch {
	case m == nil || m.pending:
		return None
	case m.role == RoleAdmin:
		return Admin
	default:
		return o.basePermission
	}
}

// mayCreateRepos reports whether login can create repositories in the org.
func (o *org) mayCreateRepos(login string) bool {
	if o.isOwner(login) {
		return true
	}
	m := o.members[fold(login)]
	return o.membersCanCreateRepos && m != nil && !m.pending
}

// believed: invented, as the doc on Permission says.
func (d *Domain) botPermission(actor string, o *org, r *repo) Permission {
	slug, ok := strings.CutSuffix(actor, BotSuffix)
	if !ok {
		return None
	}
	inst := d.installations[installKey(o.login, slug)]
	if inst == nil || (inst.selection == SelectionSelected && !inst.repos[fold(r.name)]) {
		return None
	}
	for _, level := range inst.permissions {
		if level == string(Write) || level == string(Admin) {
			return Write
		}
	}
	return Read
}

func installKey(orgLogin, slug string) string { return fold(orgLogin) + "/" + fold(slug) }

// accountTaken reports whether a login is in use by a user or organisation.
func (d *Domain) accountTaken(login string) bool {
	return d.users[fold(login)] != nil || d.orgs[fold(login)] != nil || login == HarnessActor
}

// requireActor returns an error unless ev's actor can act.
func (d *Domain) requireActor(ev eventlog.Event) error {
	if !d.ActorExists(ev.Actor) {
		return fmt.Errorf("%w: actor %q", eventlog.ErrReference, ev.Actor)
	}
	return nil
}

// requireUserActor returns an error unless ev's actor is a user (not a bot or
// the harness).
func (d *Domain) requireUserActor(ev eventlog.Event) error {
	if d.users[fold(ev.Actor)] == nil {
		return fmt.Errorf("%w: user actor %q", eventlog.ErrReference, ev.Actor)
	}
	return nil
}

func (d *Domain) org(login string) (*org, error) {
	o := d.orgs[fold(login)]
	if o == nil {
		return nil, fmt.Errorf("%w: organisation %q", eventlog.ErrReference, login)
	}
	return o, nil
}

func (d *Domain) user(login string) (*user, error) {
	u := d.users[fold(login)]
	if u == nil {
		return nil, fmt.Errorf("%w: user %q", eventlog.ErrReference, login)
	}
	return u, nil
}

func (d *Domain) repo(fullName string) (*repo, error) {
	r := d.repos[fold(fullName)]
	if r == nil {
		return nil, fmt.Errorf("%w: repository %q", eventlog.ErrReference, fullName)
	}
	return r, nil
}

// requireOwner returns the organisation, if ev's actor is an active owner.
func (d *Domain) requireOwner(orgLogin string, ev eventlog.Event) (*org, error) {
	if err := d.requireActor(ev); err != nil {
		return nil, err
	}
	o, err := d.org(orgLogin)
	if err != nil {
		return nil, err
	}
	if !o.isOwner(ev.Actor) {
		return nil, fmt.Errorf("%w: %q is not an owner of %s", eventlog.ErrNotAllowed, ev.Actor, o.login)
	}
	return o, nil
}

// requireRepoAdmin returns the repository, if ev's actor has admin on it.
func (d *Domain) requireRepoAdmin(fullName string, ev eventlog.Event) (*repo, error) {
	if err := d.requireActor(ev); err != nil {
		return nil, err
	}
	r, err := d.repo(fullName)
	if err != nil {
		return nil, err
	}
	if !d.effective(ev.Actor, r).AtLeast(Admin) {
		return nil, fmt.Errorf("%w: %q is not an admin of %s/%s", eventlog.ErrNotAllowed, ev.Actor, r.owner, r.name)
	}
	return r, nil
}

func (o *org) isOwner(login string) bool {
	m := o.members[fold(login)]
	return m != nil && !m.pending && m.role == RoleAdmin
}

// ownerCount counts active owners. believed: GitHub requires an organisation
// to keep at least one owner (its docs on removing owners), so callers refuse
// to remove or demote the last.
func (o *org) ownerCount() int {
	n := 0
	for _, m := range o.members {
		if !m.pending && m.role == RoleAdmin {
			n++
		}
	}
	return n
}

func (r *repo) fullName() string { return r.owner + "/" + r.name }
