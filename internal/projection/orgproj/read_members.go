package orgproj

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog/orgdomain"
	"github.com/jay-aye-see-kay/digital-twins/internal/projection"
)

// Member is an active member of an organisation.
type Member struct {
	Account
	Role orgdomain.Role
	// TwoFactor is the member's two-factor method; who may see it is the
	// caller's rule (an owner's, on GitHub).
	TwoFactor orgdomain.TwoFactor
}

// TwoFactorFilter keeps people by their two-factor method: REST's
// filter=2fa_disabled and filter=2fa_insecure. The zero value keeps
// everyone. Who may use it is the caller's rule.
type TwoFactorFilter string

// Two-factor filters. Insecure is SMS (believed, from GitHub's docs: "members
// with insecure 2FA methods"; SMS is the method GitHub calls less secure).
const (
	TwoFactorAll      TwoFactorFilter = ""
	TwoFactorDisabled TwoFactorFilter = "2fa_disabled"
	TwoFactorInsecure TwoFactorFilter = "2fa_insecure"
)

// twoFactorOf is a user's two-factor method; a.id is the user.
const twoFactorOf = `COALESCE((SELECT t.method FROM two_factor t WHERE t.user_id = a.id), 'off')`

// cond is the filter as a condition on a.id, or "" for none.
func (f TwoFactorFilter) cond() string {
	switch f {
	case TwoFactorAll:
		return ""
	case TwoFactorDisabled:
		return twoFactorOf + ` = 'off'`
	case TwoFactorInsecure:
		return twoFactorOf + ` = 'sms'`
	}
	return ""
}

// activeMembership keeps the active memberships m: not pending invitations.
const activeMembership = `m.state = 'active'`

// orgByLogin is an organisation's account ID by login, or NULL.
const orgByLogin = `(SELECT id FROM actors WHERE login_key = ? AND kind = 'Organization')`

// Members lists an organisation's active members, ordered by user ID (which
// is the order they joined the twin; observed 2026-11-29 that GitHub orders
// by user ID, with ID-only cursors). A member sees everyone, concealed
// memberships included (observed for a member without admin rights); anyone
// else sees only the public ones (believed: the only non-member observed saw
// an empty list, and no membership of the test org is public), and so does an
// App's bot unless its installation has the members permission (believed).
// An unknown organisation is ErrNotFound.
func (r *Reader) Members(ctx context.Context, v Viewer, org string, page projection.PageArgs) (projection.Paged[Member], error) {
	return r.MembersWithRole(ctx, v, org, "", page)
}

// MembersWithRole is Members keeping only members with the role, or all of
// them if it is empty (REST's role=admin and role=member).
func (r *Reader) MembersWithRole(ctx context.Context, v Viewer, org string, role orgdomain.Role, page projection.PageArgs) (projection.Paged[Member], error) {
	if err := r.requireOrg(ctx, org); err != nil {
		return projection.Paged[Member]{}, err
	}
	seeAll, err := r.seesConcealedMembers(ctx, v, org)
	if err != nil {
		return projection.Paged[Member]{}, err
	}
	return r.members(ctx, org, seeAll, role, TwoFactorAll, page)
}

// MembersFiltered is MembersWithRole keeping only the members the two-factor
// filter keeps.
func (r *Reader) MembersFiltered(ctx context.Context, v Viewer, org string, role orgdomain.Role, tf TwoFactorFilter, page projection.PageArgs) (projection.Paged[Member], error) {
	if err := r.requireOrg(ctx, org); err != nil {
		return projection.Paged[Member]{}, err
	}
	seeAll, err := r.seesConcealedMembers(ctx, v, org)
	if err != nil {
		return projection.Paged[Member]{}, err
	}
	return r.members(ctx, org, seeAll, role, tf, page)
}

// PublicMembers lists the members who made their membership public, whoever
// asks: an owner included (observed 2026-11-29: REST's public_members is
// empty for the owner of an organisation with only concealed members).
func (r *Reader) PublicMembers(ctx context.Context, org string, page projection.PageArgs) (projection.Paged[Member], error) {
	if err := r.requireOrg(ctx, org); err != nil {
		return projection.Paged[Member]{}, err
	}
	return r.members(ctx, org, false, "", TwoFactorAll, page)
}

func (r *Reader) members(ctx context.Context, org string, seeAll bool, role orgdomain.Role, tf TwoFactorFilter, page projection.PageArgs) (projection.Paged[Member], error) {
	conds := []string{`m.org_id = ` + orgByLogin, activeMembership}
	args := []any{key(org)}
	if !seeAll {
		conds = append(conds, `m.public = 1`)
	}
	if role != "" {
		conds, args = append(conds, `m.role = ?`), append(args, string(role))
	}
	if c := tf.cond(); c != "" {
		conds = append(conds, c)
	}
	spec := projection.Spec[Member]{
		Select: accountColumns + `, m.role, ` + twoFactorOf, From: fromMemberUsers,
		Where: conds, Args: args, ID: "m.user_id", Page: page,
		Scan: func(scan func(dest ...any) error) (Member, error) {
			var role, tf string
			a, err := scanAccount(scan, &role, &tf)
			return Member{Account: a, Role: orgdomain.Role(role), TwoFactor: orgdomain.TwoFactor(tf)}, err
		},
	}
	db, err := r.p.Read(ctx)
	if err != nil {
		return projection.Paged[Member]{}, fmt.Errorf("read members: %w", err)
	}
	out, err := projection.Paginate(ctx, db, spec)
	if err != nil {
		return projection.Paged[Member]{}, fmt.Errorf("list members: %w", err)
	}
	return out, nil
}

// PendingMembers lists the users invited to an organisation who haven't
// accepted, ordered by user ID. A user who isn't an owner is not refused:
// behind a fragment that skips the token-scope check, a member got a
// connection, not an error (captured 2026-12-01). That it holds what an owner
// sees is believed: both saw none there, as GitHub hides flagged charlie's
// invitation. An App's bot that isn't an owner is still refused (ErrForbidden;
// believed, never observed: card 081). An unknown organisation
// is ErrNotFound.
func (r *Reader) PendingMembers(ctx context.Context, v Viewer, org string, page projection.PageArgs) (projection.Paged[Account], error) {
	o, err := r.Org(ctx, v, org)
	if err != nil {
		return projection.Paged[Account]{}, err
	}
	kind, err := r.ViewerKind(ctx, v)
	if err != nil {
		return projection.Paged[Account]{}, err
	}
	if kind == KindBot && !o.ViewerIsOwner {
		return projection.Paged[Account]{}, fmt.Errorf("%w: pending members of %q", ErrForbidden, org)
	}
	spec := projection.Spec[Account]{
		Select: accountColumns, From: fromMemberUsers,
		Where: []string{`m.org_id = ` + orgByLogin, `m.state = 'pending'`, liveMembership}, Args: []any{key(org)},
		ID: "m.user_id", Page: page,
		Scan: func(scan func(dest ...any) error) (Account, error) { return scanAccount(scan) },
	}
	db, err := r.p.Read(ctx)
	if err != nil {
		return projection.Paged[Account]{}, fmt.Errorf("read pending members: %w", err)
	}
	out, err := projection.Paginate(ctx, db, spec)
	if err != nil {
		return projection.Paged[Account]{}, fmt.Errorf("list pending members: %w", err)
	}
	return out, nil
}

// requireOrg is ErrNotFound unless the organisation exists.
func (r *Reader) requireOrg(ctx context.Context, org string) error {
	db, err := r.p.Read(ctx)
	if err != nil {
		return fmt.Errorf("read organization: %w", err)
	}
	n, err := queryAll(ctx, db, func(rows *sql.Rows) (int64, error) {
		var id int64
		return id, scanErr(rows.Scan(&id))
	}, `SELECT id FROM actors WHERE login_key = ? AND kind = 'Organization'`, key(org))
	if err != nil {
		return err
	}
	if len(n) == 0 {
		return fmt.Errorf("%w: organization %q", ErrNotFound, org)
	}
	return nil
}

// seesConcealedMembers is true for an active member of the organisation, and
// for a bot whose installation on it has the members permission.
func (r *Reader) seesConcealedMembers(ctx context.Context, v Viewer, org string) (bool, error) {
	db, err := r.p.Read(ctx)
	if err != nil {
		return false, fmt.Errorf("read members: %w", err)
	}
	n, err := queryAll(ctx, db, func(rows *sql.Rows) (int, error) {
		var n int
		return n, scanErr(rows.Scan(&n))
	}, `SELECT
		EXISTS (SELECT 1 FROM memberships m JOIN actors u ON u.id = m.user_id
			WHERE m.org_id = `+orgByLogin+` AND m.state = 'active' AND u.login_key = ? AND u.kind = 'User')
		OR EXISTS (SELECT 1 FROM installations i
			JOIN installation_permissions p ON p.installation_id = i.id AND p.name = 'members'
			JOIN actors b ON b.id = i.app_id AND b.kind = 'Bot'
			WHERE i.org_id = `+orgByLogin+` AND b.login_key = ?)`,
		key(org), key(string(v)), key(org), key(string(v)))
	if err != nil {
		return false, err
	}
	return n[0] != 0, nil
}
