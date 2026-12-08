package graphql

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog"
	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog/orgdomain"
	"github.com/jay-aye-see-kay/digital-twins/internal/github/graphql/exec"
	"github.com/jay-aye-see-kay/digital-twins/internal/github/graphql/model"
	"github.com/jay-aye-see-kay/digital-twins/internal/ids"
	"github.com/jay-aye-see-kay/digital-twins/internal/projection/orgproj"
)

// A mutation is a command handler, as a REST write is
// (docs/event-log.md#writes, internal/github/rest/write.go): the viewer, its
// permission against the projection (NOT_FOUND for what it can't see), the
// input, one event through the one append function (Writer) with the
// domain's refusals mapped to GitHub's error types, and the payload read
// back from the projection. A mutation's error is an execution error at the
// mutation's path, beside "data": {"createRepository": null} (gqlgen nulls
// the nullable payload). Scopes are checked before the operation runs, as
// for any field (fieldScopes).
//
// gqlgen runs a mutation's root fields one after the other, in document
// order, as the spec says, so two writes in one operation append in order.

// Writer is the one append function as a mutation reaches it (twin.Writer).
type Writer interface {
	Append(actor string, p eventlog.Payload) (eventlog.Event, error)
}

// typeUnprocessable is GitHub's error type for a mutation whose input the
// state refuses (believed: GitHub's createRepository with a taken name).
const typeUnprocessable = "UNPROCESSABLE"

// errUnprocessable is wrapped by UNPROCESSABLE errors.
var errUnprocessable = errors.New("unprocessable")

func unprocessable(format string, args ...any) error {
	return newError(errUnprocessable, typeUnprocessable, format, args...)
}

// errUnmapped means the domain refused a mutation in a way the resolver has
// no GitHub answer for: a twin bug, never a guess.
var errUnmapped = errors.New("the domain refused a mutation its resolver doesn't map")

// errNoWriter means the resolver was built without a writer, so it serves
// reads only: a mutation is a twin wiring bug, not a domain refusal.
var errNoWriter = errors.New("the resolver has no writer")

// refusals map the domain's refusal of a mutation to GitHub's error. A nil
// one leaves that refusal unmapped.
type refusals struct {
	notAllowed func() error // eventlog.ErrNotAllowed
	exists     func() error // eventlog.ErrExists
	invalid    func() error // eventlog.ErrInvalid
	reference  func() error // eventlog.ErrReference
}

// command appends a mutation's one event, caused by the viewer and stamped
// with the clock's now. The projection has applied it when command returns.
func (r *Resolver) command(ctx context.Context, field string, p eventlog.Payload, rf refusals) error {
	if r.writer == nil {
		return fmt.Errorf("%w: %s", errNoWriter, field)
	}
	_, err := r.writer.Append(string(viewerOf(ctx)), p)
	if err == nil {
		return nil
	}
	for _, m := range []struct {
		sentinel error
		answer   func() error
	}{
		{eventlog.ErrNotAllowed, rf.notAllowed},
		{eventlog.ErrExists, rf.exists},
		{eventlog.ErrInvalid, rf.invalid},
		{eventlog.ErrReference, rf.reference},
	} {
		if errors.Is(err, m.sentinel) {
			if m.answer == nil {
				return fmt.Errorf("%w: %s: %w", errUnmapped, field, err)
			}
			return m.answer()
		}
	}
	return fmt.Errorf("twin: %w", err)
}

// noPermission is GitHub's FORBIDDEN for a user who may not run a mutation
// (believed: GitHub's wording for other mutations' refusals; org-writes.sh's
// GraphQL block records createRepository's).
func noPermission(login orgproj.Viewer, mutation string) error {
	return forbidden("%s does not have the correct permissions to execute `%s`", login, mutation)
}

// integrationForbidden is GitHub's FORBIDDEN for an App's installation
// token on what its permissions don't reach (believed; the twin's Apps have
// no permissions yet, card 081).
func integrationForbidden() error { return forbidden("Resource not accessible by integration") }

// Mutation implements exec.ResolverRoot.
func (r *Resolver) Mutation() exec.MutationResolver { return mutationResolver{r: r} }

type mutationResolver struct {
	UnimplementedMutation
	r *Resolver
}

// CreateRepository creates a repository in the viewer's account or, with
// ownerId, an organisation's, as REST's creates do (the same RepoCreated,
// refused by the same rule). The input has no autoInit: the repository
// starts empty. All of its answers but success are believed until
// org-writes.sh's GraphQL block runs: a name taken is UNPROCESSABLE "Name
// already exists on this account", an organisation the viewer may not create
// in FORBIDDEN, an ownerId that finds nothing NOT_FOUND as node(id:) words it.
func (m mutationResolver) CreateRepository(ctx context.Context, input model.CreateRepositoryInput) (*model.CreateRepositoryPayload, error) {
	const mutation = "CreateRepository"
	v := viewerOf(ctx)
	if isBot(v) {
		return nil, integrationForbidden()
	}
	owner := string(v)
	if input.OwnerID != nil {
		o, err := m.r.ownerOf(ctx, *input.OwnerID)
		if err != nil {
			return nil, err
		}
		owner = o
	}
	var vis orgdomain.Visibility
	switch input.Visibility {
	case model.RepositoryVisibilityPublic:
		vis = orgdomain.Public
	case model.RepositoryVisibilityPrivate:
		vis = orgdomain.Private
	case model.RepositoryVisibilityInternal:
		return nil, notImplementedArg("Mutation.createRepository(input: {visibility: INTERNAL})")
	default:
		return nil, notImplementedArg("Mutation.createRepository(input: {visibility: " + string(input.Visibility) + "})")
	}
	if input.TeamID != nil {
		return nil, notImplementedArg("Mutation.createRepository(input: {teamId})")
	}
	// The rule REST's creates share (orgdomain.CheckNewRepoName). An empty
	// name is UNPROCESSABLE in REST's words, capitalised as for a taken
	// name (believed).
	if err := orgdomain.CheckNewRepoName(input.Name); errors.Is(err, orgdomain.ErrNameTooShort) {
		return nil, unprocessable("%s", capitalise(orgdomain.NameTooShort))
	} else if err != nil {
		return nil, notImplementedArg("Mutation.createRepository(input: {name}) with a name GitHub would rewrite")
	}
	p := orgdomain.RepoCreated{
		Owner: owner, Name: input.Name, Visibility: vis,
		Description: deref(input.Description), Homepage: deref(input.HomepageURL),
		// The schema's defaults (hasIssuesEnabled true, hasWikiEnabled
		// false) arrive filled in: the event records what differs from
		// REST's defaults, so a GraphQL create has no wiki unless asked.
		HasIssues: unlessDefault(input.HasIssuesEnabled, true), HasWiki: unlessDefault(input.HasWikiEnabled, true),
		IsTemplate: input.Template != nil && *input.Template,
	}
	if err := m.r.command(ctx, "Mutation.createRepository", p, refusals{
		notAllowed: func() error { return noPermission(v, mutation) },
		exists:     func() error { return unprocessable("Name already exists on this account") },
	}); err != nil {
		return nil, err
	}
	repo, err := m.r.reader.Repo(ctx, v, owner+"/"+input.Name)
	if err != nil {
		return nil, fmt.Errorf("twin: the repository just created: %w", err)
	}
	out, err := repoModel(repo, v)
	if err != nil {
		return nil, err
	}
	return &model.CreateRepositoryPayload{ClientMutationID: input.ClientMutationID, Repository: out}, nil
}

// ownerOf is the login of the user or organisation a node ID names, or
// node(id:)'s NOT_FOUND.
func (r *Resolver) ownerOf(ctx context.Context, id string) (string, error) {
	kind, n, err := ids.ParseNode(id)
	if err == nil && (kind == ids.User || kind == ids.Organization) {
		var a orgproj.Account
		if a, err = r.reader.AccountByID(ctx, n, orgproj.KindUser, orgproj.KindOrganization); err == nil {
			return a.Login, nil
		}
		if !errors.Is(err, orgproj.ErrNotFound) {
			return "", fmt.Errorf("twin: %w", err)
		}
	}
	return "", notFound("Could not resolve to a node with the global id of '%s'.", id)
}

// capitalise is s with its first letter upper case, as GraphQL's messages
// start where REST's errors[] messages don't (s is ASCII).
func capitalise(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// unlessDefault is p, or nil when it is def (or nil).
func unlessDefault(p *bool, def bool) *bool {
	if p == nil || *p == def {
		return nil
	}
	return p
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
