package orgproj

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"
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

// Reader reads the organisation domain from a projection. Every read goes
// through Projection.Read, which first makes the projection current with the
// log, so a read can't see state that is behind the clock.
type Reader struct{ p *projection.Projection }

// NewReader returns a reader of p, which must be bound to its log
// (Projection.Bind) or every read fails with projection.ErrUnbound.
func NewReader(p *projection.Projection) *Reader { return &Reader{p: p} }

// repoFrom joins the viewer's permission row on a repository r, and
// repoVisible keeps the rows the viewer can see: public, or with a row. The
// viewer is one bind argument, the lowercase login.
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
	db, err := r.p.Read(ctx)
	if err != nil {
		return Repo{}, fmt.Errorf("read repository: %w", err)
	}
	rows, err := queryAll(ctx, db, func(rows *sql.Rows) (Repo, error) { return scanRepo(rows, nil) },
		`SELECT `+repoColumns+repoFrom+` WHERE r.full_name_key = ? AND`+repoVisible, key(string(v)), key(fullName))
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
//
// SortName (GraphQL NAME) orders by the repository's name and SortFullName
// (REST full_name) by "owner/name". Within one owner they agree; across owners
// (a cross-owner listing, left to cards 010 and 011) they differ.
const (
	SortCreated  Sort = "created"
	SortUpdated  Sort = "updated"
	SortPushed   Sort = "pushed"
	SortName     Sort = "name"
	SortFullName Sort = "full_name"
)

// RepoQuery is one page of a repository listing, in GraphQL's terms: forward
// paging is First and After, backward paging is Last and Before, and exactly
// one of First and Last is set. After and Before may both bound the window.
// Cursors are tied to the Sort they were made under.
type RepoQuery struct {
	Sort Sort
	// Descending reverses the order (REST's direction, GraphQL's direction).
	Descending bool
	// First is the page size for forward paging; the API layer caps it (100).
	First int
	// After keeps only repositories after the cursor in the listing's order.
	After string
	// Last is the page size for backward paging: the last Last repositories
	// of the window, still returned in the listing's order.
	Last int
	// Before keeps only repositories before the cursor in the listing's order.
	Before string
}

// RepoEdge is a repository with its own cursor, which a client can pass back
// as After or Before (GraphQL's edge cursor).
type RepoEdge struct {
	Repo   Repo
	Cursor string
}

// RepoPage is a page of repositories, in the listing's order.
type RepoPage struct {
	Edges []RepoEdge
	// StartCursor and EndCursor are the first and last edges' cursors; empty
	// for an empty page.
	StartCursor, EndCursor string
	// HasNext is true if forward paging has more after the page. HasPrevious is
	// true if backward paging has more before it. Each is false for the other
	// direction, as GraphQL allows.
	HasNext, HasPrevious bool
}

// Repos are the page's repositories without their cursors.
func (p RepoPage) Repos() []Repo {
	out := make([]Repo, len(p.Edges))
	for i, e := range p.Edges {
		out[i] = e.Repo
	}
	return out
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
	case SortName:
		return "lower(r.name)", true
	case SortFullName:
		return "r.full_name_key", true
	}
	return "", false
}

// edgeRow is a repository and the value of its sort key, read from SQL by the
// same expression that orders the listing.
type edgeRow struct {
	repo Repo
	key  string
}

// OrgRepos lists the repositories an account (organisation or user) owns that
// the viewer can see, in keyset order: (sort key, ID) inside the window the
// cursors bound. A repository created or changed while the consumer pages
// moves in and out of the pages not yet read, as on GitHub.
func (r *Reader) OrgRepos(ctx context.Context, v Viewer, owner string, q RepoQuery) (RepoPage, error) {
	keyExpr, ok := sortKey(q.Sort)
	if !ok {
		return RepoPage{}, fmt.Errorf("%w: %q", ErrSort, q.Sort)
	}
	if q.First < 0 || q.Last < 0 || (q.First > 0) == (q.Last > 0) {
		return RepoPage{}, fmt.Errorf("%w: first %d, last %d", ErrPageSize, q.First, q.Last)
	}
	// forward and back are the comparison and order that run with and against
	// the listing's order.
	forward, back, fwdDir, backDir := ">", "<", "ASC", "DESC"
	if q.Descending {
		forward, back, fwdDir, backDir = "<", ">", "DESC", "ASC"
	}
	args := []any{key(string(v)), key(owner)}
	conds := []string{`o.login_key = ?`, repoVisible}
	for _, b := range []struct{ cursor, cmp string }{{q.After, forward}, {q.Before, back}} {
		if b.cursor == "" {
			continue
		}
		c, err := decodeCursor(q.Sort, b.cursor)
		if err != nil {
			return RepoPage{}, err
		}
		conds = append(conds, `(`+keyExpr+`, r.id) `+b.cmp+` (?, ?)`)
		args = append(args, c.Key, c.ID)
	}
	where := ` WHERE ` + strings.Join(conds, ` AND `)
	size, dir := q.First, fwdDir
	if q.Last > 0 {
		size, dir = q.Last, backDir // fetch from the far end, then put it back in order
	}
	// keyExpr and dir come from fixed sets above, never from the caller's text.
	query := `SELECT ` + repoColumns + `, ` + keyExpr + repoFrom + where +
		` ORDER BY ` + keyExpr + ` ` + dir + `, r.id ` + dir + ` LIMIT ?`
	db, err := r.p.Read(ctx)
	if err != nil {
		return RepoPage{}, fmt.Errorf("read repositories: %w", err)
	}
	rows, err := queryAll(ctx, db, func(rows *sql.Rows) (edgeRow, error) {
		var e edgeRow
		repo, err := scanRepo(rows, &e.key)
		e.repo = repo
		return e, err
	}, query, append(args, size+1)...)
	if err != nil {
		return RepoPage{}, err
	}
	return newPage(q, rows, size), nil
}

// newPage trims the extra row (which says there is more), restores the
// listing's order for backward paging and builds the edges and cursors.
func newPage(q RepoQuery, rows []edgeRow, size int) RepoPage {
	more := len(rows) > size
	if more {
		rows = rows[:size]
	}
	if q.Last > 0 {
		slices.Reverse(rows)
	}
	page := RepoPage{Edges: make([]RepoEdge, len(rows))}
	for i, e := range rows {
		page.Edges[i] = RepoEdge{Repo: e.repo, Cursor: projection.Cursor{Sort: string(q.Sort), Key: e.key, ID: e.repo.ID}.Encode()}
	}
	if n := len(page.Edges); n > 0 {
		page.StartCursor, page.EndCursor = page.Edges[0].Cursor, page.Edges[n-1].Cursor
	}
	page.HasNext, page.HasPrevious = more && q.First > 0, more && q.Last > 0
	return page
}

// decodeCursor parses a cursor and checks it belongs to the sort.
func decodeCursor(s Sort, cursor string) (projection.Cursor, error) {
	c, err := projection.DecodeCursor(cursor)
	if err != nil {
		return projection.Cursor{}, fmt.Errorf("cursor: %w", err)
	}
	if c.Sort != string(s) {
		return projection.Cursor{}, fmt.Errorf("%w: made for sort %q, used with %q", projection.ErrCursor, c.Sort, s)
	}
	return c, nil
}

// scanRepo reads a repository row; sortKey, if given, receives the extra
// trailing column a listing selects.
func scanRepo(rows *sql.Rows, sortKey *string) (Repo, error) {
	var (
		r                                                 Repo
		vis, perm, created, updated                       string
		desc, home, pushed                                sql.NullString
		parent                                            sql.NullInt64
		empty, archived, disabled, fork, tmpl             int
		issues, wiki, projects, discussions, pullRequests int
	)
	dest := []any{&r.ID, &r.Owner.ID, &r.Owner.Kind, &r.Owner.Login, &r.Name, &vis, &desc, &home, &r.DefaultBranch,
		&empty, &archived, &disabled, &fork, &parent, &tmpl,
		&issues, &wiki, &projects, &discussions, &pullRequests,
		&created, &updated, &pushed, &perm}
	if sortKey != nil {
		dest = append(dest, sortKey)
	}
	if err := rows.Scan(dest...); err != nil {
		return Repo{}, scanErr(err)
	}
	r.Visibility, r.Permission = orgdomain.Visibility(vis), orgdomain.Permission(perm)
	r.Description, r.Homepage = nullable(desc), nullable(home)
	r.IsEmpty, r.Archived, r.Disabled, r.Fork, r.IsTemplate = empty != 0, archived != 0, disabled != 0, fork != 0, tmpl != 0
	r.HasIssues, r.HasWiki, r.HasProjects, r.HasDiscussions, r.HasPullRequests = issues != 0, wiki != 0, projects != 0, discussions != 0, pullRequests != 0
	if parent.Valid {
		r.ParentID = &parent.Int64
	}
	var err error
	if r.CreatedAt, err = parseTime(created, r.ID, "created_at"); err != nil {
		return Repo{}, err
	}
	if r.UpdatedAt, err = parseTime(updated, r.ID, "updated_at"); err != nil {
		return Repo{}, err
	}
	if pushed.Valid {
		t, err := parseTime(pushed.String, r.ID, "pushed_at")
		if err != nil {
			return Repo{}, err
		}
		r.PushedAt = &t
	}
	return r, nil
}

func parseTime(s string, repoID int64, column string) (time.Time, error) {
	t, err := projection.ParseTime(s)
	if err != nil {
		return time.Time{}, fmt.Errorf("%w: repository %d %s: %w", projection.ErrDatabase, repoID, column, err)
	}
	return t, nil
}

func nullable(s sql.NullString) *string {
	if !s.Valid {
		return nil
	}
	return &s.String
}
