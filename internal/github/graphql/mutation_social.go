package graphql

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog"
	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog/orgdomain"
	"github.com/jay-aye-see-kay/digital-twins/internal/github/graphql/model"
	"github.com/jay-aye-see-kay/digital-twins/internal/ids"
	"github.com/jay-aye-see-kay/digital-twins/internal/projection/orgproj"
)

// The stars, watching and follows mutations (card 079): addStar, removeStar,
// updateSubscription, followUser, unfollowUser, followOrganization and
// unfollowOrganization, the command handlers REST's PUT and DELETE
// /user/starred/{owner}/{repo}, /repos/{owner}/{repo}/subscription and
// /user/following/{username} are (rest/service_social_write.go). Believed,
// none recorded (org-writes.sh's "stars, subscription and follows" block
// would): a node the viewer can't see is NOT_FOUND as node(id:) words it; a
// write that changes nothing (a second star, a follow twice, the state a
// subscription has) is the payload with nothing appended, as REST's 204; a
// block refuses as FORBIDDEN (msgBlockedSocial); following yourself is
// UNPROCESSABLE. Only a repository is starred or subscribed to: a topic's
// star (card 074's topics have no stars), and an issue's, a pull request's,
// a commit's or a team's subscription are NOT_IMPLEMENTED.

// msgBlockedSocial is GitHub's refusal of a star, a watch or a follow a
// block forbids (believed: GitHub's wording for a blocked user's action on
// the web; the API's isn't recorded).
const msgBlockedSocial = "You can't perform that action at this time."

// msgFollowSelf is the refusal to follow yourself (believed, as REST's).
const msgFollowSelf = "You can't follow yourself."

func blockedSocial() error { return forbidden(msgBlockedSocial) }

// unchanged is a refusal answered as success: nothing to append.
func unchanged() error { return nil }

// unresolvable is node(id:)'s NOT_FOUND for an ID.
func unresolvable(id string) error {
	return notFound("Could not resolve to a node with the global id of '%s'.", id)
}

// socialRepo is the repository a star or subscription mutation's ID names,
// after the write gate: NOT_FOUND if the viewer can't see it, and
// NOT_IMPLEMENTED for a kind of node the twin can't star or subscribe to
// (unmodelled: what the input field allows that isn't a repository).
func (r *Resolver) socialRepo(ctx context.Context, id string, unmodelled map[ids.Kind]string) (orgproj.Repo, error) {
	if err := r.writeGate(ctx); err != nil {
		return orgproj.Repo{}, err
	}
	// A team's, a pull request's and a commit's IDs aren't [0, id] (ParseNode
	// refuses them), so the kind is the prefix.
	if prefix, _, _ := strings.Cut(id, "_"); unmodelled[ids.Kind(prefix)] != "" {
		return orgproj.Repo{}, notImplementedArg(unmodelled[ids.Kind(prefix)])
	}
	kind, n, err := ids.ParseNode(id)
	if err != nil || kind != ids.Repository {
		return orgproj.Repo{}, unresolvable(id)
	}
	repo, err := r.reader.RepoByID(ctx, viewerOf(ctx), n)
	switch {
	case errors.Is(err, orgproj.ErrNotFound):
		return orgproj.Repo{}, unresolvable(id)
	case err != nil:
		return orgproj.Repo{}, fmt.Errorf("twin: %w", err)
	}
	return repo, nil
}

// unstarrable are the Starrable kinds that aren't a repository.
var unstarrable = map[ids.Kind]string{ //nolint:gochecknoglobals // a constant table
	ids.Topic: "starring a Topic",
}

// unsubscribable are the Subscribable kinds that aren't a repository.
var unsubscribable = map[ids.Kind]string{ //nolint:gochecknoglobals // a constant table
	ids.PullRequest: "a PullRequest's subscription",
	ids.Commit:      "a Commit's subscription",
	ids.Team:        "a Team's subscription",
}

// writeRepoRelation appends a star or subscription event (refusals as given)
// and reads the repository back for the payload.
func (r *Resolver) writeRepoRelation(ctx context.Context, field string, repo orgproj.Repo, p eventlog.Payload, rf refusals) (*model.Repository, error) {
	if err := r.command(ctx, field, p, rf); err != nil {
		return nil, err
	}
	v := viewerOf(ctx)
	repo, err := r.reader.RepoByID(ctx, v, repo.ID)
	if err != nil {
		return nil, fmt.Errorf("twin: the repository just written: %w", err)
	}
	return repoModel(repo, v)
}

// AddStar stars a repository.
func (m mutationResolver) AddStar(ctx context.Context, input model.AddStarInput) (*model.AddStarPayload, error) {
	repo, err := m.r.socialRepo(ctx, input.StarrableID, unstarrable)
	if err != nil {
		return nil, err
	}
	out, err := m.r.writeRepoRelation(ctx, "Mutation.addStar", repo, orgdomain.RepoStarred{Repo: repo.FullName()},
		refusals{exists: unchanged, blocked: blockedSocial})
	if err != nil {
		return nil, err
	}
	return &model.AddStarPayload{ClientMutationID: input.ClientMutationID, Starrable: out}, nil
}

// RemoveStar takes the viewer's star from a repository.
func (m mutationResolver) RemoveStar(ctx context.Context, input model.RemoveStarInput) (*model.RemoveStarPayload, error) {
	repo, err := m.r.socialRepo(ctx, input.StarrableID, unstarrable)
	if err != nil {
		return nil, err
	}
	out, err := m.r.writeRepoRelation(ctx, "Mutation.removeStar", repo, orgdomain.RepoUnstarred{Repo: repo.FullName()},
		refusals{reference: unchanged})
	if err != nil {
		return nil, err
	}
	return &model.RemoveStarPayload{ClientMutationID: input.ClientMutationID, Starrable: out}, nil
}

// subscriptionStates are the twin's states for SubscriptionState.
var subscriptionStates = map[model.SubscriptionState]orgdomain.Subscription{ //nolint:gochecknoglobals // a constant table
	model.SubscriptionStateSubscribed:   orgdomain.Subscribed,
	model.SubscriptionStateIgnored:      orgdomain.Ignored,
	model.SubscriptionStateUnsubscribed: orgdomain.Unsubscribed,
}

// UpdateSubscription watches, ignores or stops watching a repository.
func (m mutationResolver) UpdateSubscription(ctx context.Context, input model.UpdateSubscriptionInput) (*model.UpdateSubscriptionPayload, error) {
	repo, err := m.r.socialRepo(ctx, input.SubscribableID, unsubscribable)
	if err != nil {
		return nil, err
	}
	state, ok := subscriptionStates[input.State]
	if !ok {
		return nil, notImplementedArg("UpdateSubscriptionInput.state " + string(input.State))
	}
	// The domain's only ErrInvalid for a state from the table is "already
	// so".
	out, err := m.r.writeRepoRelation(ctx, "Mutation.updateSubscription", repo, orgdomain.RepoSubscriptionSet{Repo: repo.FullName(), State: state},
		refusals{invalid: unchanged, blocked: blockedSocial})
	if err != nil {
		return nil, err
	}
	return &model.UpdateSubscriptionPayload{ClientMutationID: input.ClientMutationID, Subscribable: out}, nil
}

// follow appends a follow or an unfollow of target by the viewer.
func (r *Resolver) follow(ctx context.Context, field, target string, followed bool) error {
	v := string(viewerOf(ctx))
	if followed {
		return r.command(ctx, field, orgdomain.UserFollowed{Login: v, Target: target}, refusals{
			exists:  unchanged,
			invalid: func() error { return unprocessable(msgFollowSelf) },
			blocked: blockedSocial,
		})
	}
	// Unfollowing someone not followed, or yourself, changes nothing.
	return r.command(ctx, field, orgdomain.UserUnfollowed{Login: v, Target: target}, refusals{reference: unchanged, invalid: unchanged})
}

// followUser follows or unfollows the user an ID names, after the write
// gate, and reads them back.
func (r *Resolver) followUser(ctx context.Context, field, id string, followed bool) (*model.User, error) {
	if err := r.writeGate(ctx); err != nil {
		return nil, err
	}
	u, err := r.nodeUser(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := r.follow(ctx, field, u.Login, followed); err != nil {
		return nil, err
	}
	return userModel(u), nil
}

// FollowUser follows a user.
func (m mutationResolver) FollowUser(ctx context.Context, input model.FollowUserInput) (*model.FollowUserPayload, error) {
	u, err := m.r.followUser(ctx, "Mutation.followUser", input.UserID, true)
	if err != nil {
		return nil, err
	}
	return &model.FollowUserPayload{ClientMutationID: input.ClientMutationID, User: u}, nil
}

// UnfollowUser stops following a user.
func (m mutationResolver) UnfollowUser(ctx context.Context, input model.UnfollowUserInput) (*model.UnfollowUserPayload, error) {
	u, err := m.r.followUser(ctx, "Mutation.unfollowUser", input.UserID, false)
	if err != nil {
		return nil, err
	}
	return &model.UnfollowUserPayload{ClientMutationID: input.ClientMutationID, User: u}, nil
}

// followOrg follows or unfollows the organisation an ID names, after the
// write gate, and reads it back.
func (r *Resolver) followOrg(ctx context.Context, field, id string, followed bool) (*model.Organization, error) {
	if err := r.writeGate(ctx); err != nil {
		return nil, err
	}
	v := viewerOf(ctx)
	kind, n, err := ids.ParseNode(id)
	var o orgproj.Org
	if err == nil && kind == ids.Organization {
		o, err = r.reader.OrgByID(ctx, v, n)
	} else {
		err = orgproj.ErrNotFound
	}
	switch {
	case errors.Is(err, orgproj.ErrNotFound):
		return nil, unresolvable(id)
	case err != nil:
		return nil, fmt.Errorf("twin: %w", err)
	}
	if err := r.follow(ctx, field, o.Login, followed); err != nil {
		return nil, err
	}
	if o, err = r.reader.OrgByID(ctx, v, o.ID); err != nil {
		return nil, fmt.Errorf("twin: the organization just followed: %w", err)
	}
	return orgModel(o), nil
}

// FollowOrganization follows an organisation.
func (m mutationResolver) FollowOrganization(ctx context.Context, input model.FollowOrganizationInput) (*model.FollowOrganizationPayload, error) {
	o, err := m.r.followOrg(ctx, "Mutation.followOrganization", input.OrganizationID, true)
	if err != nil {
		return nil, err
	}
	return &model.FollowOrganizationPayload{ClientMutationID: input.ClientMutationID, Organization: o}, nil
}

// UnfollowOrganization stops following an organisation.
func (m mutationResolver) UnfollowOrganization(ctx context.Context, input model.UnfollowOrganizationInput) (*model.UnfollowOrganizationPayload, error) {
	o, err := m.r.followOrg(ctx, "Mutation.unfollowOrganization", input.OrganizationID, false)
	if err != nil {
		return nil, err
	}
	return &model.UnfollowOrganizationPayload{ClientMutationID: input.ClientMutationID, Organization: o}, nil
}
