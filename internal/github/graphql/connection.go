package graphql

import (
	"context"
	"errors"

	gqlgen "github.com/99designs/gqlgen/graphql"

	"github.com/jay-aye-see-kay/digital-twins/internal/github/graphql/model"
	"github.com/jay-aye-see-kay/digital-twins/internal/projection"
)

// maxPage is the most nodes GitHub returns for one `first` or `last`.
const maxPage = 100

// connArgs are the pagination arguments of a connection field.
type connArgs struct {
	first, last   *int
	after, before *string
	// field is the connection's name as GitHub words it in some errors, and
	// named says whether the "excessive" and "invalid" errors include it:
	// observed 2026-11-29, Organization.repositories and Repository.
	// collaborators say "on the connection", and the others (User.repositories,
	// Organization.membersWithRole, User.organizations) say "on the `name`
	// connection". The two other errors name it everywhere.
	field string
	named bool
}

// page validates the arguments as GitHub does and returns the window to read.
//
// Observed 2026-11-29 on Organization.repositories, Organization.
// membersWithRole, User.repositories, User.organizations and Repository.
// collaborators:
//   - first and last together: an error with no type;
//   - below zero: INVALID_PAGINATION; above 100: EXCESSIVE_PAGINATION;
//   - none of the two, when a page of nodes is selected (edges, nodes or
//     pageInfo): MISSING_PAGINATION_BOUNDARIES. totalCount alone needs no page;
//   - a cursor that doesn't decode, or that doesn't suit the ordering:
//     INVALID_CURSOR_ARGUMENTS; an empty or null cursor means none.
//
// The order those checks run in is believed, as only single faults were tried.
func (a connArgs) page(ctx context.Context) (projection.PageArgs, error) {
	var p projection.PageArgs
	if a.first != nil && a.last != nil {
		return p, newError(ErrPagination, "", "Passing both `first` and `last` to paginate the connection is not supported.")
	}
	for _, arg := range []struct {
		name string
		n    *int
	}{{"first", a.first}, {"last", a.last}} {
		if arg.n == nil {
			continue
		}
		if *arg.n < 0 {
			return p, newError(ErrPagination, typeInvalidPagination, "`%s` on the `%s` connection cannot be less than zero.", arg.name, a.field)
		}
		if *arg.n > maxPage {
			if a.named {
				return p, newError(ErrPagination, typeExcessivePagination, "Requesting %d records on the `%s` connection exceeds the `%s` limit of %d records.", *arg.n, a.field, arg.name, maxPage)
			}
			return p, newError(ErrPagination, typeExcessivePagination, "Requesting %d records on the connection exceeds the `%s` limit of %d records.", *arg.n, arg.name, maxPage)
		}
	}
	switch {
	case a.first != nil:
		p.Size = *a.first
	case a.last != nil:
		p.Size, p.Backward = *a.last, true
	case selectsPage(ctx):
		return p, newError(ErrPagination, typeMissingPaginationBounds, "You must provide a `first` or `last` value to properly paginate the `%s` connection.", a.field)
	}
	if a.after != nil {
		p.After = *a.after
	}
	if a.before != nil {
		p.Before = *a.before
	}
	return p, nil
}

// selectsPage is true if the query selects any of the parts of a connection
// that hold a page of its nodes.
func selectsPage(ctx context.Context) bool {
	for _, f := range gqlgen.CollectAllFields(ctx) {
		if f == "edges" || f == "nodes" || f == "pageInfo" {
			return true
		}
	}
	return false
}

// cursorError turns a failed read of a page into GitHub's error for a cursor
// it can't use: its own wording for one that isn't a cursor at all, and
// another for one that is a cursor but not of this ordering (both observed
// 2026-11-29). Any other error is returned as it is.
func cursorError(err error, p projection.PageArgs) error {
	if !errors.Is(err, projection.ErrCursor) {
		return err
	}
	for _, c := range []string{p.After, p.Before} {
		if c == "" {
			continue
		}
		if _, derr := projection.DecodeCursor(c); derr != nil {
			return newError(ErrPagination, typeInvalidCursorArguments, "`%s` does not appear to be a valid cursor.", c)
		}
	}
	return newError(ErrPagination, typeInvalidCursorArguments, "The cursor does not appear to be a valid cursor.")
}

func pageInfo[T any](p projection.Paged[T]) *model.PageInfo {
	info := &model.PageInfo{HasNextPage: p.HasNext, HasPreviousPage: p.HasPrevious}
	if p.StartCursor != "" {
		info.StartCursor, info.EndCursor = &p.StartCursor, &p.EndCursor
	}
	return info
}

// mapPage converts a page's items and cursors to model nodes and edges.
func mapPage[T, N, E any](p projection.Paged[T], node func(T) *N, edge func(cursor string, n *N) *E) ([]*N, []*E) {
	nodes := make([]*N, len(p.Items))
	edges := make([]*E, len(p.Items))
	for i, it := range p.Items {
		nodes[i] = node(it)
		edges[i] = edge(p.Cursors[i], nodes[i])
	}
	return nodes, edges
}
