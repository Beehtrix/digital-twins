package graphql

import (
	"context"
	"fmt"
	"strconv"

	gqlgen "github.com/99designs/gqlgen/graphql"

	"github.com/jay-aye-see-kay/digital-twins/internal/github/auth"
	"github.com/jay-aye-see-kay/digital-twins/internal/github/graphql/model"
	"github.com/jay-aye-see-kay/digital-twins/internal/github/urls"
	"github.com/jay-aye-see-kay/digital-twins/internal/ids"
	"github.com/jay-aye-see-kay/digital-twins/internal/projection/orgproj"
)

// What an App's installation token may resolve over GraphQL (card 081,
// docs/graphql-organisation.md "Apps"). Believed, all of it: no capture has
// an installation token.

// Installation permission names and levels.
const (
	levelRead   = "read"
	levelWrite  = "write"
	permMembers = "members"
)

// fieldPermissions are the installation permissions a field needs, any one
// set of which will do, as REST's accepted_permissions.txt has them for the
// operations that read the same: a field not listed needs none beyond
// metadata, which every App has.
func fieldPermissions(coord string) auth.Permissions {
	switch coord {
	case "Repository.pullRequests", "Repository.pullRequest":
		return auth.Permissions{{"pull_requests": levelRead}}
	case "Repository.labels":
		return auth.Permissions{{"issues": levelRead}, {"pull_requests": levelRead}}
	case "Organization.membersWithRole", "Organization.pendingMembers", "Organization.teams", "Organization.team":
		return auth.Permissions{{permMembers: levelRead}}
	}
	return nil
}

// acrossRepositories are the fields that reach repositories other than one
// named, which a token narrowed to some repositories would see too many of:
// "not implemented" for such a token, as on REST.
func acrossRepositories(coord string) bool {
	switch coord {
	case "Organization.repositories", "User.repositories", "Repository.forks", "Query.node", "Query.nodes",
		"User.starredRepositories", "User.watching", "Team.repositories":
		return true
	}
	return false
}

// installationGate decides a field for an installation token before it
// resolves: GitHub's FORBIDDEN (with the rest of the data, as for any field
// error) for one its permissions don't cover, and "not implemented" for a
// list across repositories with a token narrowed to some. It returns nil to
// let the field resolve, then reachable checks what it resolved to.
func installationGate(ctx context.Context, coord string) error {
	g := auth.CredentialFrom(ctx).Installation
	if g == nil {
		return nil
	}
	if sets := fieldPermissions(coord); !sets.Permits(g.Permissions) {
		return forbidden("Resource not accessible by integration")
	}
	if g.Narrowed() && acrossRepositories(coord) {
		return notImplementedArg(coord + " with an installation token narrowed to repositories")
	}
	return nil
}

// reachable is a resolved value as a narrowed token may have it: a private
// repository outside its repositories is NOT_FOUND, as one it can't see.
func reachable(ctx context.Context, v any) (any, error) {
	g := auth.CredentialFrom(ctx).Installation
	repo, ok := v.(*model.Repository)
	if !g.Narrowed() || !ok || repo == nil || !repo.IsPrivate || repo.DatabaseID == nil || g.Reaches(int64(*repo.DatabaseID)) {
		return v, nil
	}
	fc := gqlgen.GetFieldContext(ctx)
	if fc.Args != nil {
		if owner, ok := fc.Args["owner"].(string); ok {
			if name, ok := fc.Args["name"].(string); ok {
				return nil, notFound("Could not resolve to a Repository with the name '%s/%s'.", owner, name)
			}
		}
	}
	return nil, notFound("Could not resolve to a Repository.")
}

// appNode is node(id:) of an App ("A_"): seen by the App's bot and its
// owner (orgproj.Reader.SeesApp), not found by anyone else.
func (r *Resolver) appNode(ctx context.Context, id int64) (*model.App, error) {
	a, err := r.reader.AppByIssuer(ctx, strconv.FormatInt(id, 10))
	if err != nil {
		return nil, fmt.Errorf("app: %w", err)
	}
	sees, err := r.reader.SeesApp(ctx, viewerOf(ctx), a)
	if err != nil {
		return nil, fmt.Errorf("app: %w", err)
	}
	if !sees {
		return nil, orgproj.ErrNotFound
	}
	if a.URL == nil {
		return nil, notImplementedArg("App.url of an App registered without its homepage")
	}
	return &model.App{
		ID: ids.Node(ids.App, a.ID), DatabaseID: intp(a.ID), Slug: a.Slug, Name: a.Name,
		Description: a.Description, URL: *a.URL, ClientID: &a.ClientID,
		LogoURL: urls.AppAvatar(a.ID, nil),
		// believed: an App that hasn't chosen one has a white badge.
		LogoBackgroundColor: "ffffff",
		CreatedAt:           timestamp(a.CreatedAt), UpdatedAt: timestamp(a.UpdatedAt),
	}, nil
}
