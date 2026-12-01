package prproj

import (
	"context"
	"database/sql"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/jay-aye-see-kay/digital-twins/internal/gitmodel"
)

// Association is how an author relates to the repository a pull request, a
// comment or a review is in: GitHub's authorAssociation, the same string on
// both APIs.
type Association string

// The associations the twin can produce. FIRST_TIMER (no commit anywhere on
// GitHub) and MANNEQUIN have no cause in the model.
const (
	AssociationOwner                Association = "OWNER"
	AssociationMember               Association = "MEMBER"
	AssociationCollaborator         Association = "COLLABORATOR"
	AssociationContributor          Association = "CONTRIBUTOR"
	AssociationFirstTimeContributor Association = "FIRST_TIME_CONTRIBUTOR"
	AssociationNone                 Association = "NONE"
)

var noReply = regexp.MustCompile(`^(\d+)\+(.+)@users\.noreply\.github\.com$`)

// parseNoReply reads an account's noreply address back (gitmodel.NoReplyEmail).
func parseNoReply(email string) (id int64, login string, ok bool) {
	m := noReply.FindStringSubmatch(email)
	if m == nil {
		return 0, "", false
	}
	n, err := strconv.ParseInt(m[1], 10, 64)
	if err != nil {
		return 0, "", false
	}
	return n, m[2], true
}

// associations works out the association of each author with a repository,
// from the rows the permissions are made of, so it is live: a comment's
// association changes when its author joins the organisation (believed,
// docs/domain-pull-requests.md "authorAssociation"). The first rule that
// matches wins:
//
//  1. OWNER: the account owns the repository (a user-owned one: whether an
//     organisation's owners read OWNER or MEMBER is open, and MEMBER is what
//     was observed for its staff);
//  2. MEMBER: an active member of the organisation that owns it, if the
//     viewer can see the membership (public, their own, or the viewer is a
//     member too);
//  3. COLLABORATOR: a direct grant;
//  4. CONTRIBUTOR: the author of a commit in the default branch's history
//     (identified by the account's noreply address);
//  5. FIRST_TIME_CONTRIBUTOR: has opened a pull request here;
//  6. NONE.
func (e *env) associations(ctx context.Context, repoID int64, authors []int64) (map[int64]Association, error) {
	out := make(map[int64]Association, len(authors))
	if len(authors) == 0 {
		return out, nil
	}
	owner, ownerIsUser, err := e.owner(ctx, repoID)
	if err != nil {
		return nil, err
	}
	// A membership the viewer can't see doesn't make MEMBER: a concealed
	// member with a grant reads COLLABORATOR to an anonymous viewer
	// (observed, captures/20261201T083900Z-limits). Visible as everywhere
	// else: public, the member themself, or the viewer a member too.
	const viewer = `(SELECT id FROM actors WHERE login_key = ? AND kind = 'User')`
	members, err := e.idSet(ctx, `SELECT m.user_id FROM memberships m WHERE m.org_id = ? AND m.state = 'active'
		AND (m.public = 1 OR m.user_id = `+viewer+` OR EXISTS (SELECT 1 FROM memberships vm
			WHERE vm.org_id = m.org_id AND vm.user_id = `+viewer+` AND vm.state = 'active'))`,
		owner, key(string(e.v)), key(string(e.v)))
	if err != nil {
		return nil, err
	}
	collaborators, err := e.idSet(ctx, `SELECT user_id FROM collaborations WHERE repo_id = ?`, repoID)
	if err != nil {
		return nil, err
	}
	openers, err := e.idSet(ctx, `SELECT DISTINCT author_id FROM pulls WHERE repo_id = ?`, repoID)
	if err != nil {
		return nil, err
	}
	committers, err := e.committerEmails(ctx, repoID)
	if err != nil {
		return nil, err
	}
	for _, id := range authors {
		if _, done := out[id]; done {
			continue
		}
		a, err := e.account(ctx, id)
		if err != nil {
			return nil, err
		}
		switch {
		case ownerIsUser && id == owner:
			out[id] = AssociationOwner
		case members[id]:
			out[id] = AssociationMember
		case collaborators[id]:
			out[id] = AssociationCollaborator
		case committers[strings.ToLower(gitmodel.NoReplyEmail(id, a.Login))]:
			out[id] = AssociationContributor
		case openers[id]:
			out[id] = AssociationFirstTimeContributor
		default:
			out[id] = AssociationNone
		}
	}
	return out, nil
}

// owner is the ID of the account that owns a repository, and whether it is a
// user.
func (e *env) owner(ctx context.Context, repoID int64) (id int64, isUser bool, err error) {
	type row struct {
		id   int64
		kind string
	}
	rows, err := queryAll(ctx, e.db, func(rows *sql.Rows) (row, error) {
		var x row
		return x, scanErr(rows.Scan(&x.id, &x.kind))
	}, `SELECT o.id, o.kind FROM repos r JOIN actors o ON o.id = r.owner_id WHERE r.id = ?`, repoID)
	if err != nil {
		return 0, false, err
	}
	if len(rows) == 0 {
		return 0, false, fmt.Errorf("%w: repository %d", ErrInconsistent, repoID)
	}
	return rows[0].id, rows[0].kind == "User", nil
}

func (e *env) idSet(ctx context.Context, query string, args ...any) (map[int64]bool, error) {
	ids, err := queryAll(ctx, e.db, func(rows *sql.Rows) (int64, error) {
		var id int64
		return id, scanErr(rows.Scan(&id))
	}, query, args...)
	if err != nil {
		return nil, err
	}
	set := make(map[int64]bool, len(ids))
	for _, id := range ids {
		set[id] = true
	}
	return set, nil
}

// committerEmails are the author emails of every commit reachable from the
// repository's default branch, lower case.
func (e *env) committerEmails(ctx context.Context, repoID int64) (map[string]bool, error) {
	emails, err := queryAll(ctx, e.db, func(rows *sql.Rows) (string, error) {
		var s string
		return s, scanErr(rows.Scan(&s))
	}, `WITH RECURSIVE reach(sha) AS (
			SELECT b.tip_sha FROM git_branches b JOIN repos r ON r.id = b.repo_id AND b.name = r.default_branch WHERE b.repo_id = ?
			UNION
			SELECT p.parent_sha FROM git_parents p JOIN reach ON p.sha = reach.sha WHERE p.repo_id = ?
		)
		SELECT DISTINCT lower(c.author_email) FROM git_commits c JOIN reach ON reach.sha = c.sha WHERE c.repo_id = ?`, repoID, repoID, repoID)
	if err != nil {
		return nil, err
	}
	set := make(map[string]bool, len(emails))
	for _, s := range emails {
		set[s] = true
	}
	return set, nil
}
