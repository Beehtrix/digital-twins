package orgproj

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog/orgdomain"
	"github.com/jay-aye-see-kay/digital-twins/internal/ids"
	"github.com/jay-aye-see-kay/digital-twins/internal/projection"
)

// Reads the APIs build on: a viewer-aware repository lookup and a keyset
// paginated listing. They show how the schema serves both GraphQL and REST,
// and cards 010 and 011 add the rest (members, collaborators, actors) in the
// same style. Call Log.Visible before reading, so a wall clock's due events
// have been applied.

// Sentinel errors.
var (
	// ErrNotFound means there is no such thing, or the viewer can't see it:
	// the two are the same answer (a 404 on REST, NOT_FOUND on GraphQL).
	ErrNotFound = errors.New("not found")
	// ErrPageSize means a page size below one.
	ErrPageSize = errors.New("page size must be at least 1")
	// ErrSort means an unknown sort field.
	ErrSort = errors.New("unknown sort")
)

// Viewer is who is reading, as a login: a user, or an App's bot
// ("slug[bot]"). The empty Viewer is anonymous, and so is a login the
// projection doesn't know: they see what any viewer sees of public
// repositories.
type Viewer string

// Repo is a repository as a viewer sees it.
type Repo struct {
	ID            int64
	Owner         Actor
	Name          string
	Visibility    orgdomain.Visibility
	Description   *string
	Homepage      *string
	DefaultBranch string
	// IsEmpty is true until the first push; defaultBranchRef is null then.
	IsEmpty    bool
	Archived   bool
	Disabled   bool
	Fork       bool
	ParentID   *int64
	IsTemplate bool

	HasIssues, HasWiki, HasProjects, HasDiscussions, HasPullRequests bool

	CreatedAt, UpdatedAt time.Time
	PushedAt             *time.Time

	// Permission is the viewer's effective permission: never None, as a
	// repository the viewer can't read is not returned. It is Read for a
	// public repository the viewer has no other grant on, and for an
	// anonymous viewer.
	Permission orgdomain.Permission
}

// FullName is "owner/name".
func (r Repo) FullName() string { return r.Owner.Login + "/" + r.Name }

// Private is true unless the repository is public.
func (r Repo) Private() bool { return r.Visibility != orgdomain.Public }

// NodeID is the repository's node ID, derived from its database ID.
func (r Repo) NodeID() string { return ids.Node(ids.Repository, r.ID) }

// Actor is a repository's owner.
type Actor struct {
	ID int64
	// Kind is "User", "Organization" or "Bot".
	Kind  string
	Login string
}

// NodeID is the actor's node ID, derived from its kind and database ID.
func (a Actor) NodeID() string {
	switch a.Kind {
	case "Organization":
		return ids.Node(ids.Organization, a.ID)
	case "Bot":
		return ids.Node(ids.Bot, a.ID)
	default:
		return ids.Node(ids.User, a.ID)
	}
}

// Reader reads the organisation domain from a projection.
type Reader struct{ p *projection.Projection }

// NewReader returns a reader of p.
func NewReader(p *projection.Projection) *Reader { return &Reader{p: p} }

// viewerJoin joins the viewer's permission row on a repository r, and
// repoVisible keeps the rows the viewer can see: public, or with a row.
// The viewer is one bind argument, the lowercase login.
const (
	repoColumns = `r.id, o.id, o.kind, o.login, r.name, r.visibility, r.description, r.homepage, r.default_branch,
		r.is_empty, r.archived, r.disabled, r.fork, r.parent_id, r.is_template,
		r.has_issues, r.has_wiki, r.has_projects, r.has_discussions, r.has_pull_requests,
		r.created_at, r.updated_at, r.pushed_at,
		COALESCE(rp.permission, 'read')`
	repoFrom = ` FROM repos r JOIN actors o ON o.id = r.owner_id
		LEFT JOIN repo_permissions rp ON rp.repo_id = r.id
			AND rp.actor_id = (SELECT id FROM actors WHERE login_key = ? AND kind IN ('User', 'Bot'))`
	repoVisible = ` (r.visibility = 'public' OR rp.repo_id IS NOT NULL)`
)

// Repo returns the repository "owner/name" as the viewer sees it, or
// ErrNotFound if there is none or the viewer can't read it.
func (r *Reader) Repo(ctx context.Context, v Viewer, fullName string) (Repo, error) {
	rows, err := queryAll(ctx, r.p.DB(), scanRepo, `SELECT `+repoColumns+repoFrom+
		` WHERE r.full_name_key = ? AND`+repoVisible, key(string(v)), key(fullName))
	if err != nil {
		return Repo{}, err
	}
	if len(rows) == 0 {
		return Repo{}, fmt.Errorf("%w: repository %q", ErrNotFound, fullName)
	}
	return rows[0], nil
}

// Permission is the viewer's effective permission on a repository, or
// ErrNotFound if the viewer can't read it.
func (r *Reader) Permission(ctx context.Context, v Viewer, fullName string) (orgdomain.Permission, error) {
	repo, err := r.Repo(ctx, v, fullName)
	if err != nil {
		return orgdomain.None, err
	}
	return repo.Permission, nil
}

// Sort is a repository listing's order, as REST's sort and GraphQL's
// RepositoryOrderField (docs/domain.md "Ordering").
type Sort string

// Sorts. Each is a sort key followed by the ID tie-break (believed: ties
// break by ID in the sort's direction, so same-second repositories keep
// creation order; the tie-break is open in docs/domain.md).
const (
	SortCreated  Sort = "created"
	SortUpdated  Sort = "updated"
	SortPushed   Sort = "pushed"
	SortFullName Sort = "full_name"
)

// RepoQuery is one page of a repository listing.
type RepoQuery struct {
	Sort Sort
	// Descending reverses the order (REST's direction, GraphQL's direction).
	Descending bool
	// First is the page size; the API layer caps it (100).
	First int
	// After continues after a cursor from an earlier page, or starts from the
	// beginning if empty.
	After string
}

// RepoPage is a page of repositories.
type RepoPage struct {
	Repos []Repo
	// EndCursor continues after the last repository; empty for an empty page.
	EndCursor string
	// HasNext is true if more repositories follow.
	HasNext bool
}

// sortKey is each sort's key expression, and false for an unknown sort. A
// repository never pushed sorts as the empty string, before any push.
func sortKey(s Sort) (string, bool) {
	switch s {
	case SortCreated:
		return "r.created_at", true
	case SortUpdated:
		return "r.updated_at", true
	case SortPushed:
		return "COALESCE(r.pushed_at, '')", true
	case SortFullName:
		return "r.full_name_key", true
	}
	return "", false
}

// OrgRepos lists the repositories an account (organisation or user) owns that
// the viewer can see, in keyset order: (sort key, ID) after the cursor. A
// repository created or changed while the consumer pages moves in and out of
// the pages not yet read, as on GitHub.
func (r *Reader) OrgRepos(ctx context.Context, v Viewer, owner string, q RepoQuery) (RepoPage, error) {
	keyExpr, ok := sortKey(q.Sort)
	if !ok {
		return RepoPage{}, fmt.Errorf("%w: %q", ErrSort, q.Sort)
	}
	if q.First < 1 {
		return RepoPage{}, fmt.Errorf("%w: %d", ErrPageSize, q.First)
	}
	cmp, dir := ">", "ASC"
	if q.Descending {
		cmp, dir = "<", "DESC"
	}
	args := []any{key(string(v)), key(owner)}
	where := ` WHERE o.login_key = ? AND` + repoVisible
	if q.After != "" {
		c, err := projection.DecodeCursor(q.After)
		if err != nil {
			return RepoPage{}, fmt.Errorf("after: %w", err)
		}
		where += ` AND (` + keyExpr + `, r.id) ` + cmp + ` (?, ?)`
		args = append(args, c.Key, c.ID)
	}
	// keyExpr, cmp and dir come from fixed sets above, never from the caller's text.
	query := `SELECT ` + repoColumns + repoFrom + where +
		` ORDER BY ` + keyExpr + ` ` + dir + `, r.id ` + dir + ` LIMIT ?`
	rows, err := queryAll(ctx, r.p.DB(), scanRepo, query, append(args, q.First+1)...)
	if err != nil {
		return RepoPage{}, err
	}
	page := RepoPage{Repos: rows}
	if len(rows) > q.First {
		page.HasNext, page.Repos = true, rows[:q.First]
	}
	if n := len(page.Repos); n > 0 {
		last := page.Repos[n-1]
		page.EndCursor = projection.Cursor{Key: sortKeyValue(q.Sort, last), ID: last.ID}.Encode()
	}
	return page, nil
}

// sortKeyValue is the value of the sort key on a repository, as the SQL
// expression in sortKeys computes it.
func sortKeyValue(s Sort, r Repo) string {
	switch s {
	case SortCreated:
		return projection.FormatTime(r.CreatedAt)
	case SortUpdated:
		return projection.FormatTime(r.UpdatedAt)
	case SortPushed:
		if r.PushedAt == nil {
			return ""
		}
		return projection.FormatTime(*r.PushedAt)
	case SortFullName:
		return key(r.FullName())
	}
	return ""
}

func scanRepo(rows *sql.Rows) (Repo, error) {
	var (
		r                                                 Repo
		vis, perm, created, updated                       string
		desc, home, pushed                                sql.NullString
		parent                                            sql.NullInt64
		empty, archived, disabled, fork, tmpl             int
		issues, wiki, projects, discussions, pullRequests int
	)
	if err := rows.Scan(&r.ID, &r.Owner.ID, &r.Owner.Kind, &r.Owner.Login, &r.Name, &vis, &desc, &home, &r.DefaultBranch,
		&empty, &archived, &disabled, &fork, &parent, &tmpl,
		&issues, &wiki, &projects, &discussions, &pullRequests,
		&created, &updated, &pushed, &perm); err != nil {
		return Repo{}, fmt.Errorf("scan repository: %w", err)
	}
	r.Visibility, r.Permission = orgdomain.Visibility(vis), orgdomain.Permission(perm)
	r.Description, r.Homepage = nullable(desc), nullable(home)
	r.IsEmpty, r.Archived, r.Disabled, r.Fork, r.IsTemplate = empty != 0, archived != 0, disabled != 0, fork != 0, tmpl != 0
	r.HasIssues, r.HasWiki, r.HasProjects, r.HasDiscussions, r.HasPullRequests =
		issues != 0, wiki != 0, projects != 0, discussions != 0, pullRequests != 0
	if parent.Valid {
		r.ParentID = &parent.Int64
	}
	var err error
	if r.CreatedAt, err = projection.ParseTime(created); err != nil {
		return Repo{}, fmt.Errorf("repository %d created_at: %w", r.ID, err)
	}
	if r.UpdatedAt, err = projection.ParseTime(updated); err != nil {
		return Repo{}, fmt.Errorf("repository %d updated_at: %w", r.ID, err)
	}
	if pushed.Valid {
		t, err := projection.ParseTime(pushed.String)
		if err != nil {
			return Repo{}, fmt.Errorf("repository %d pushed_at: %w", r.ID, err)
		}
		r.PushedAt = &t
	}
	return r, nil
}

func nullable(s sql.NullString) *string {
	if !s.Valid {
		return nil
	}
	return &s.String
}
