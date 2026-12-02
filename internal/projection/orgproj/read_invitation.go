package orgproj

import (
	"context"
	"fmt"
	"time"

	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog/orgdomain"
	"github.com/jay-aye-see-kay/digital-twins/internal/projection"
)

// RepoInvitation is a pending invitation to collaborate on a repository
// (card 036).
type RepoInvitation struct {
	ID int64
	// Repo is the repository as the reader's viewer sees it; an invitee who
	// can't read it yet still gets its identity (captured: org-reads, charlie's
	// /user/repository_invitations names the private repository).
	Repo             Repo
	Invitee, Inviter Account
	Permission       orgdomain.Permission
	CreatedAt        time.Time
	// Expired is whether the read is made InvitationLifetime or more after
	// the invitation (believed: see orgdomain.InvitationLifetime).
	Expired bool
}

// RepoInvitations lists a repository's pending invitations, oldest first (by
// ID; believed beyond the one captured). ErrNotFound if the viewer can't read
// the repository, and ErrForbidden unless they administer it (captured:
// org-reads, a member with read gets a 403).
func (r *Reader) RepoInvitations(ctx context.Context, v Viewer, fullName string, page projection.PageArgs) (projection.Paged[RepoInvitation], error) {
	repo, err := r.Repo(ctx, v, fullName)
	if err != nil {
		return projection.Paged[RepoInvitation]{}, err
	}
	if !repo.Permission.AtLeast(orgdomain.Admin) {
		return projection.Paged[RepoInvitation]{}, fmt.Errorf("%w: invitations of %q", ErrForbidden, fullName)
	}
	return r.repoInvitations(ctx, v, `i.repo_id = ?`, repo.ID, page)
}

// ViewerRepoInvitations lists the viewer's own pending repository
// invitations, oldest first (believed beyond the one captured), expired ones
// included (believed: the representation has an expired flag).
func (r *Reader) ViewerRepoInvitations(ctx context.Context, v Viewer, page projection.PageArgs) (projection.Paged[RepoInvitation], error) {
	return r.repoInvitations(ctx, v, `i.invitee_id = (SELECT id FROM actors WHERE login_key = ? AND kind = 'User')`, key(string(v)), page)
}

func (r *Reader) repoInvitations(ctx context.Context, v Viewer, cond string, arg any, page projection.PageArgs) (projection.Paged[RepoInvitation], error) {
	type row struct {
		inv              RepoInvitation
		invitee, inviter int64
	}
	spec := projection.Spec[row]{
		Select: `i.id, i.invitee_id, i.inviter_id, i.permission, i.created_at, ` + projection.ReadNow + `, ` + repoColumns,
		From:   `FROM repo_invitations i JOIN repos r ON r.id = i.repo_id JOIN actors o ON o.id = r.owner_id` + ViewerJoin,
		Where:  []string{cond}, Args: []any{key(string(v)), arg}, ID: "i.id", Page: page,
		Scan: func(scan func(dest ...any) error) (row, error) {
			var (
				rw            row
				perm, at, now string
				err           error
			)
			rw.inv.Repo, err = scanRepo(func(dest ...any) error {
				return scan(append([]any{&rw.inv.ID, &rw.invitee, &rw.inviter, &perm, &at, &now}, dest...)...)
			})
			if err != nil {
				return row{}, err
			}
			rw.inv.Permission = orgdomain.Permission(perm)
			created, err := projection.ParseTime(at)
			if err != nil {
				return row{}, fmt.Errorf("%w: invitation %d created_at: %w", projection.ErrDatabase, rw.inv.ID, err)
			}
			readAt, err := projection.ParseTime(now)
			if err != nil {
				return row{}, fmt.Errorf("%w: the read clock: %w", projection.ErrDatabase, err)
			}
			rw.inv.CreatedAt = created
			rw.inv.Expired = !readAt.Before(created.Add(orgdomain.InvitationLifetime))
			return rw, nil
		},
	}
	db, err := r.p.Read(ctx)
	if err != nil {
		return projection.Paged[RepoInvitation]{}, fmt.Errorf("read repository invitations: %w", err)
	}
	raw, err := projection.Paginate(ctx, db, spec)
	if err != nil {
		return projection.Paged[RepoInvitation]{}, fmt.Errorf("list repository invitations: %w", err)
	}
	out := projection.Paged[RepoInvitation]{Cursors: raw.Cursors, Total: raw.Total, PageInfo: raw.PageInfo}
	for _, rw := range raw.Items {
		inv := rw.inv
		if inv.Invitee, err = r.AccountByID(ctx, rw.invitee, KindUser); err != nil {
			return projection.Paged[RepoInvitation]{}, err
		}
		if inv.Inviter, err = r.AccountByID(ctx, rw.inviter, KindUser); err != nil {
			return projection.Paged[RepoInvitation]{}, err
		}
		out.Items = append(out.Items, inv)
	}
	return out, nil
}
