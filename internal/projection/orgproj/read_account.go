package orgproj

import (
	"context"
	"database/sql"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog/orgdomain"
	"github.com/jay-aye-see-kay/digital-twins/internal/projection"
)

// Account is a user, organisation or bot as an API shows it: the profile
// fields every viewer sees. Actor carries the identity.
type Account struct {
	Actor
	// Name, Description, Email and Location are NULL until set. Email is the
	// public email. A user's Description is their bio.
	Name, Description, Email, Location *string
	CreatedAt, UpdatedAt               time.Time
}

// Account kinds, as Actor.Kind.
const (
	KindUser         = "User"
	KindOrganization = "Organization"
	KindBot          = "Bot"
)

const accountColumns = `a.id, a.kind, a.login, a.name, a.description, a.email, a.location, a.created_at, a.updated_at`

func scanAccount(scan func(dest ...any) error, extra ...any) (Account, error) {
	var (
		a                      Account
		name, desc, email, loc sql.NullString
		created, updated       string
	)
	dest := append([]any{&a.ID, &a.Kind, &a.Login, &name, &desc, &email, &loc, &created, &updated}, extra...)
	if err := scan(dest...); err != nil {
		return Account{}, scanErr(err)
	}
	a.Name, a.Description, a.Email, a.Location = nullable(name), nullable(desc), nullable(email), nullable(loc)
	var err error
	if a.CreatedAt, err = projection.ParseTime(created); err != nil {
		return Account{}, fmt.Errorf("%w: account %d created_at: %w", projection.ErrDatabase, a.ID, err)
	}
	if a.UpdatedAt, err = projection.ParseTime(updated); err != nil {
		return Account{}, fmt.Errorf("%w: account %d updated_at: %w", projection.ErrDatabase, a.ID, err)
	}
	return a, nil
}

// account runs one lookup of an account by a condition on actors a.
func (r *Reader) account(ctx context.Context, what, cond string, arg any) (Account, error) {
	db, err := r.p.Read(ctx)
	if err != nil {
		return Account{}, fmt.Errorf("read %s: %w", what, err)
	}
	rows, err := queryAll(ctx, db, func(rows *sql.Rows) (Account, error) { return scanAccount(rows.Scan) },
		`SELECT `+accountColumns+` FROM actors a WHERE `+cond, arg)
	if err != nil {
		return Account{}, err
	}
	if len(rows) == 0 {
		return Account{}, fmt.Errorf("%w: %s", ErrNotFound, what)
	}
	return rows[0], nil
}

// User returns the user with the login, or ErrNotFound: an organisation's
// login is not a user's. Profiles are the same for every viewer.
func (r *Reader) User(ctx context.Context, login string) (Account, error) {
	return r.account(ctx, fmt.Sprintf("user %q", login), `a.login_key = ? AND a.kind = 'User'`, key(login))
}

// Owner returns the user or organisation with the login: whoever can own
// repositories, as GraphQL's repositoryOwner and REST's owner see them.
func (r *Reader) Owner(ctx context.Context, login string) (Account, error) {
	return r.account(ctx, fmt.Sprintf("account %q", login), `a.login_key = ? AND a.kind IN ('User', 'Organization')`, key(login))
}

// AccountByID returns the account with the database ID if its kind is one of
// kinds, or ErrNotFound. Node IDs resolve through it.
func (r *Reader) AccountByID(ctx context.Context, id int64, kinds ...string) (Account, error) {
	db, err := r.p.Read(ctx)
	if err != nil {
		return Account{}, fmt.Errorf("read account: %w", err)
	}
	rows, err := queryAll(ctx, db, func(rows *sql.Rows) (Account, error) { return scanAccount(rows.Scan) },
		`SELECT `+accountColumns+` FROM actors a WHERE a.id = ?`, id)
	if err != nil {
		return Account{}, err
	}
	for _, a := range rows {
		if slices.Contains(kinds, a.Kind) {
			return a, nil
		}
	}
	return Account{}, fmt.Errorf("%w: account %d", ErrNotFound, id)
}

// Org is an organisation as a viewer sees it.
type Org struct {
	Account
	// ViewerIsMember is true if the viewer is an active member, an owner
	// included. ViewerIsOwner is true if they are an active owner (GraphQL's
	// viewerCanAdminister).
	ViewerIsMember, ViewerIsOwner bool
	// Settings is nil unless the viewer is an owner: GitHub answers FORBIDDEN
	// to anyone else (observed 2026-11-29 for GraphQL's
	// membersCanForkPrivateRepositories) and REST's field is null.
	Settings *OrgSettings
	// Member is nil unless the viewer is an active member (an owner is one).
	// REST shows these to members only (observed 2026-11-29: a plain member
	// gets the plan, the private repository count and the members_can_*
	// flags, which a non-member and an anonymous caller don't).
	Member *OrgMemberDetail
	// PublicRepos is how many public repositories the organisation owns,
	// whoever asks.
	PublicRepos int
}

// OrgSettings are the organisation settings only an owner may read.
type OrgSettings struct {
	TwoFactorRequired, MembersCanForkPrivateRepos bool
	// BasePermission is the permission every member has on every repository
	// (REST's default_repository_permission): none, read, write or admin.
	BasePermission orgdomain.Permission
}

// OrgMemberDetail is what a member of the organisation sees beyond the
// profile.
type OrgMemberDetail struct {
	// PrivateRepos counts every private repository the organisation owns,
	// not only those the viewer can read (believed: the test org has two,
	// both visible to its members).
	PrivateRepos int
	// Plan is nil until the harness sets one (org_plan_set).
	Plan *Plan
	// FilledSeats is derived: members and pending invitations (captured).
	FilledSeats                                                                       int
	MembersCanCreateRepos, MembersCanForkPrivateRepos, MembersCanChangeRepoVisibility bool
}

// Plan is an organisation's billing plan, as the harness set it.
type Plan struct {
	Name                       string
	Space, PrivateRepos, Seats int
}

// orgColumns is an organisation's account columns and, for the viewer bound
// twice in front of it, whether they are a member and an owner, then the
// settings. A bot is no member.
const (
	orgColumns = accountColumns + `,
		EXISTS (SELECT 1 FROM memberships vm WHERE vm.org_id = a.id AND vm.state = 'active'
			AND vm.user_id = (SELECT id FROM actors WHERE login_key = ? AND kind = 'User')),
		EXISTS (SELECT 1 FROM memberships vm WHERE vm.org_id = a.id AND vm.state = 'active' AND vm.role = 'admin'
			AND vm.user_id = (SELECT id FROM actors WHERE login_key = ? AND kind = 'User')),
		o.two_factor_required, o.members_can_fork_private_repos, o.base_permission,
		o.members_can_create_repos, o.members_can_change_repo_visibility,
		o.plan_name, o.plan_space, o.plan_private_repos, o.plan_seats,
		o.public_repos, o.private_repos, o.filled_seats`
	orgFrom = ` FROM actors a JOIN orgs o ON o.actor_id = a.id`
)

func scanOrg(scan func(dest ...any) error) (Org, error) {
	var o Org
	var (
		member, owner, twoFactor, canFork, canCreate, canChangeVis int
		base                                                       string
		planName                                                   sql.NullString
		planSpace, planRepos, planSeats                            sql.NullInt64
		public, private, seats                                     int
	)
	a, err := scanAccount(scan, &member, &owner, &twoFactor, &canFork, &base, &canCreate, &canChangeVis,
		&planName, &planSpace, &planRepos, &planSeats, &public, &private, &seats)
	if err != nil {
		return Org{}, err
	}
	o.Account, o.ViewerIsMember, o.ViewerIsOwner, o.PublicRepos = a, member != 0, owner != 0, public
	if o.ViewerIsOwner {
		o.Settings = &OrgSettings{
			TwoFactorRequired: twoFactor != 0, MembersCanForkPrivateRepos: canFork != 0,
			BasePermission: orgdomain.Permission(base),
		}
	}
	if o.ViewerIsMember {
		d := &OrgMemberDetail{
			PrivateRepos: private, FilledSeats: seats, MembersCanCreateRepos: canCreate != 0,
			MembersCanForkPrivateRepos: canFork != 0, MembersCanChangeRepoVisibility: canChangeVis != 0,
		}
		if planName.Valid {
			d.Plan = &Plan{Name: planName.String, Space: int(planSpace.Int64), PrivateRepos: int(planRepos.Int64), Seats: int(planSeats.Int64)}
		}
		o.Member = d
	}
	return o, nil
}

func (r *Reader) org(ctx context.Context, v Viewer, what, cond string, arg any) (Org, error) {
	db, err := r.p.Read(ctx)
	if err != nil {
		return Org{}, fmt.Errorf("read organisation: %w", err)
	}
	rows, err := queryAll(ctx, db, func(rows *sql.Rows) (Org, error) { return scanOrg(rows.Scan) },
		`SELECT `+orgColumns+orgFrom+` WHERE `+cond, key(string(v)), key(string(v)), arg)
	if err != nil {
		return Org{}, err
	}
	if len(rows) == 0 {
		return Org{}, fmt.Errorf("%w: %s", ErrNotFound, what)
	}
	return rows[0], nil
}

// Org returns the organisation with the login, or ErrNotFound. Every viewer
// sees the profile; Settings is the owner's alone.
func (r *Reader) Org(ctx context.Context, v Viewer, login string) (Org, error) {
	return r.org(ctx, v, fmt.Sprintf("organization %q", login), `a.login_key = ?`, key(login))
}

// OrgByID returns the organisation with the database ID, or ErrNotFound.
func (r *Reader) OrgByID(ctx context.Context, v Viewer, id int64) (Org, error) {
	return r.org(ctx, v, fmt.Sprintf("organization %d", id), `a.id = ?`, id)
}

// UserOrgs lists the organisations a user is an active member of that the
// viewer may see them in, ordered by the organisation's ID. Observed
// 2026-11-29: a member sees the organisations of another member of theirs,
// whose membership is concealed, and a non-member sees none of them. So a
// membership shows to the user themself, to a member of the same
// organisation, and to anyone if it is public (believed for the rest).
func (r *Reader) UserOrgs(ctx context.Context, v Viewer, user string, page projection.PageArgs) (projection.Paged[Org], error) {
	const viewer = `(SELECT id FROM actors WHERE login_key = ? AND kind = 'User')`
	spec := projection.Spec[Org]{
		Select: orgColumns, From: strings.TrimSpace(orgFrom) + ` JOIN memberships m ON m.org_id = a.id`,
		Where: []string{
			`m.user_id = (SELECT id FROM actors WHERE login_key = ? AND kind = 'User')`,
			activeMembership,
			`m.public = 1 OR m.user_id = ` + viewer + ` OR EXISTS (SELECT 1 FROM memberships vm
				WHERE vm.org_id = m.org_id AND vm.user_id = ` + viewer + ` AND vm.state = 'active')`,
		},
		SelectArgs: []any{key(string(v)), key(string(v))},
		Args:       []any{key(user), key(string(v)), key(string(v))},
		ID:         accountID, Page: page, Scan: scanOrg,
	}
	db, err := r.p.Read(ctx)
	if err != nil {
		return projection.Paged[Org]{}, fmt.Errorf("read organisations: %w", err)
	}
	out, err := projection.Paginate(ctx, db, spec)
	if err != nil {
		return projection.Paged[Org]{}, fmt.Errorf("list organisations: %w", err)
	}
	return out, nil
}

// PublicOrgs lists the organisations a user is a public, active member of,
// ordered by the organisation's ID: what GET /users/{username}/orgs shows to
// everyone, the user themself included (captured 2026-12-03, org-users: each
// persona, whose membership is concealed, gets [] for their own). An unknown
// user is ErrNotFound.
func (r *Reader) PublicOrgs(ctx context.Context, v Viewer, user string, page projection.PageArgs) (projection.Paged[Org], error) {
	if _, err := r.User(ctx, user); err != nil {
		return projection.Paged[Org]{}, err
	}
	spec := projection.Spec[Org]{
		Select: orgColumns, From: strings.TrimSpace(orgFrom) + ` JOIN memberships m ON m.org_id = a.id`,
		Where: []string{
			`m.user_id = (SELECT id FROM actors WHERE login_key = ? AND kind = 'User')`,
			activeMembership, `m.public = 1`,
		},
		SelectArgs: []any{key(string(v)), key(string(v))},
		Args:       []any{key(user)},
		ID:         accountID, Page: page, Scan: scanOrg,
	}
	db, err := r.p.Read(ctx)
	if err != nil {
		return projection.Paged[Org]{}, fmt.Errorf("read organisations: %w", err)
	}
	out, err := projection.Paginate(ctx, db, spec)
	if err != nil {
		return projection.Paged[Org]{}, fmt.Errorf("list public organisations: %w", err)
	}
	return out, nil
}

// AllOrgs is GitHub's list of every organisation, in the order of their IDs,
// from the first with an ID above since: at most limit of them, and whether
// there are more.
func (r *Reader) AllOrgs(ctx context.Context, since int64, limit int) ([]Account, bool, error) {
	db, err := r.p.Read(ctx)
	if err != nil {
		return nil, false, fmt.Errorf("read organisations: %w", err)
	}
	rows, err := queryAll(ctx, db, func(rows *sql.Rows) (Account, error) { return scanAccount(rows.Scan) },
		`SELECT `+accountColumns+` FROM actors a WHERE a.kind = 'Organization' AND a.id > ? ORDER BY a.id LIMIT ?`,
		since, limit+1)
	if err != nil {
		return nil, false, fmt.Errorf("list all organisations: %w", err)
	}
	if len(rows) > limit {
		return rows[:limit], true, nil
	}
	return rows, false, nil
}
