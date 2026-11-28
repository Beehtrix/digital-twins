package orgproj

import (
	"context"
	"fmt"

	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog/orgdomain"
	"github.com/jay-aye-see-kay/digital-twins/internal/projection"
)

// CollaboratorAffiliation says which collaborators to list, as GraphQL's
// CollaboratorAffiliation and REST's affiliation.
type CollaboratorAffiliation string

// Affiliations. All lists everyone with access beyond reading a public
// repository: direct collaborators, and for an organisation's repository its
// owners and the members its base permission lets in (observed 2026-11-29: an
// owner is listed as admin under All and absent under Direct, and every
// member appears with at least their base permission). Direct lists
// the direct grants only. Outside lists the direct grants of users who aren't
// members of the owning organisation, so none for a user's repository
// (believed).
const (
	CollaboratorsAll     CollaboratorAffiliation = "all"
	CollaboratorsDirect  CollaboratorAffiliation = "direct"
	CollaboratorsOutside CollaboratorAffiliation = "outside"
)

// Collaborator is a user with access to a repository, at their effective
// permission on it.
type Collaborator struct {
	Account
	Permission orgdomain.Permission
}

// CollaboratorQuery is one page of a repository's collaborators.
type CollaboratorQuery struct {
	// Affiliation defaults to All.
	Affiliation CollaboratorAffiliation
	// Login keeps only the collaborator with this login, and Query only those
	// whose login or name contains it (case-insensitive).
	Login, Query string
	// MinPermission keeps only collaborators whose permission is at least
	// this (REST's permission filter, observed 2026-11-29 to include every
	// higher role: push lists writers, maintainers and admins). Empty keeps all.
	MinPermission orgdomain.Permission
	Page          projection.PageArgs
}

// Collaborators lists a repository's collaborators, ordered by user ID.
// ErrNotFound if the viewer can't read the repository, and ErrForbidden if
// they lack write access to it (observed 2026-11-29: GraphQL answers FORBIDDEN
// and a null connection to a member with read, and to a non-member on a
// public repository).
func (r *Reader) Collaborators(ctx context.Context, v Viewer, fullName string, q CollaboratorQuery) (projection.Paged[Collaborator], error) {
	repo, err := r.Repo(ctx, v, fullName)
	if err != nil {
		return projection.Paged[Collaborator]{}, err
	}
	if !repo.Permission.AtLeast(orgdomain.Write) {
		return projection.Paged[Collaborator]{}, fmt.Errorf("%w: collaborators of %q", ErrForbidden, fullName)
	}
	const (
		direct = `EXISTS (SELECT 1 FROM collaborations c WHERE c.repo_id = rp.repo_id AND c.user_id = a.id)`
		// A user's own repository, or an organisation's that the user owns or
		// is let into by the base permission.
		access = `EXISTS (SELECT 1 FROM repos r WHERE r.id = rp.repo_id AND r.owner_id = a.id)
			OR EXISTS (SELECT 1 FROM repos r JOIN orgs o ON o.actor_id = r.owner_id
				JOIN memberships m ON m.org_id = o.actor_id AND m.user_id = a.id AND m.state = 'active'
				WHERE r.id = rp.repo_id AND (m.role = 'admin' OR o.base_permission <> 'none'))`
		outside = direct + ` AND EXISTS (SELECT 1 FROM repos r JOIN actors o ON o.id = r.owner_id AND o.kind = 'Organization'
			WHERE r.id = rp.repo_id AND NOT EXISTS (SELECT 1 FROM memberships m
				WHERE m.org_id = o.id AND m.user_id = a.id AND m.state = 'active'))`
	)
	conds := []string{`a.kind = 'User'`}
	switch q.Affiliation {
	case CollaboratorsDirect:
		conds = append(conds, direct)
	case CollaboratorsOutside:
		conds = append(conds, outside)
	case CollaboratorsAll, "":
		conds = append(conds, direct+` OR `+access)
	default:
		return projection.Paged[Collaborator]{}, fmt.Errorf("%w: collaborator affiliation %q", ErrFilter, q.Affiliation)
	}
	args := []any{repo.ID}
	if q.Login != "" {
		conds, args = append(conds, `a.login_key = ?`), append(args, key(q.Login))
	}
	if q.MinPermission != "" {
		conds, args = append(conds, `rp.rank >= ?`), append(args, q.MinPermission.Rank())
	}
	if q.Query != "" {
		conds = append(conds, `instr(a.login_key, ?) > 0 OR instr(lower(COALESCE(a.name, '')), ?) > 0`)
		args = append(args, key(q.Query), key(q.Query))
	}
	spec := projection.Spec[Collaborator]{
		Select: accountColumns + `, rp.permission`,
		From:   `FROM actors a JOIN repo_permissions rp ON rp.actor_id = a.id AND rp.repo_id = ?`,
		Where:  conds, Args: args, ID: accountID, Page: q.Page,
		Scan: func(scan func(dest ...any) error) (Collaborator, error) {
			var perm string
			a, err := scanAccount(scan, &perm)
			return Collaborator{Account: a, Permission: orgdomain.Permission(perm)}, err
		},
	}
	db, err := r.p.Read(ctx)
	if err != nil {
		return projection.Paged[Collaborator]{}, fmt.Errorf("read collaborators: %w", err)
	}
	out, err := projection.Paginate(ctx, db, spec)
	if err != nil {
		return projection.Paged[Collaborator]{}, fmt.Errorf("list collaborators: %w", err)
	}
	return out, nil
}
