package prproj

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog/orgdomain"
)

// Unassignable is those of the logins who can't be assigned to the
// repository's issues, in the order given: prdomain's rule (checkAssignable),
// as a write needs it to answer before it appends (card 091: REST's 422
// names them). Someone can be assigned who is a user with
// orgdomain.AssignableAtLeast on the repository, or an active member of
// the organisation that owns it, and can read it. The repository's ID must come from a read the viewer was
// allowed (the issue or repository the write names), so this reads only the
// users named and binds no viewer.
func (r *Reader) Unassignable(ctx context.Context, repoID int64, logins []string) ([]string, error) {
	db, err := r.p.Read(ctx)
	if err != nil {
		return nil, fmt.Errorf("read assignable: %w", err)
	}
	var out []string
	for _, login := range logins {
		ok, err := queryAll(ctx, db, func(rows *sql.Rows) (bool, error) {
			var b bool
			return b, scanErr(rows.Scan(&b))
		}, `SELECT EXISTS (SELECT 1 FROM actors a JOIN repos r ON r.id = ?2 WHERE a.login_key = ?1 AND a.kind = 'User'
				AND (r.visibility = 'public' OR EXISTS (SELECT 1 FROM repo_permissions p WHERE p.repo_id = r.id AND p.actor_id = a.id))
				AND (EXISTS (SELECT 1 FROM repo_permissions p WHERE p.repo_id = r.id AND p.actor_id = a.id AND p.rank >= ?3)
					OR EXISTS (SELECT 1 FROM memberships m WHERE m.org_id = r.owner_id AND m.user_id = a.id AND m.state = 'active')))`,
			key(login), repoID, orgdomain.AssignableAtLeast.Rank())
		if err != nil {
			return nil, err
		}
		if !ok[0] {
			out = append(out, login)
		}
	}
	return out, nil
}
