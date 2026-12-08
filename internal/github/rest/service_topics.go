package rest

import (
	"context"
	"fmt"
	"net/http"

	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog/orgdomain"
	"github.com/jay-aye-see-kay/digital-twins/internal/github/auth"
	"github.com/jay-aye-see-kay/digital-twins/internal/github/rest/oas"
	"github.com/jay-aye-see-kay/digital-twins/internal/projection/orgproj"
)

// A repository's topics (card 074): GET and PUT /repos/{owner}/{repo}/topics.
// docs/rest-organisation.md#topics says what each answers and what of it was
// observed.

// GitHub's answers to a refused replace, believed (org-writes.sh records an
// invalid topic refused): the topic rule after each name GitHub refuses, and
// more than orgdomain.MaxTopics.
const (
	msgTopicRule     = " is not a valid topic. Topics must start with a lowercase letter or number, consist of 50 characters or less, and can include hyphens."
	msgTooManyTopics = "A repository cannot have more than 20 topics."
)

// ReposGetAllTopics is GET /repos/{owner}/{repo}/topics: the topics in the
// order they were given, to anyone who can read the repository (captured:
// org-users, both versions, {"names": []} for each lab repository, 404 for
// one the viewer can't see, no Last-Modified).
func (s *service) ReposGetAllTopics(ctx context.Context, params oas.ReposGetAllTopicsParams) (oas.ReposGetAllTopicsRes, error) {
	x, v := exchangeFrom(ctx), auth.ViewerFrom(ctx)
	r, err := s.repo(ctx, x, v, params.Owner, params.Repo)
	if err != nil {
		return nil, err
	}
	return &oas.Topic{Names: r.TopicNames()}, nil
}

// ReposReplaceAllTopics is PUT /repos/{owner}/{repo}/topics: the topics
// become the names sent, lowercased and each once (orgdomain.TopicNames), and
// the answer is the list as a GET would give it. Believed throughout (not
// captured; org-writes.sh has it): maintain is needed (orgdomain's
// RepoTopicsReplaced), a viewer below it is refused as for the other
// repository writes, a token needs repo (public_repo for a public
// repository), and an invalid name or too many is GitHub's 422.
func (s *service) ReposReplaceAllTopics(ctx context.Context, req *oas.ReposReplaceAllTopicsReq, params oas.ReposReplaceAllTopicsParams) (oas.ReposReplaceAllTopicsRes, error) {
	x, v := exchangeFrom(ctx), auth.ViewerFrom(ctx)
	if err := s.writeGate(x, v); err != nil {
		return nil, err
	}
	r, err := s.repo(ctx, x, v, params.Owner, params.Repo)
	if err != nil {
		return nil, err
	}
	needMaintain := func() error { return x.fail(http.StatusForbidden, msgNeedRepoAdmin) }
	if !r.Permission.AtLeast(orgdomain.Maintain) {
		return nil, needMaintain()
	}
	if err := x.requireScope(x.notFound, repoScopes(r)...); err != nil {
		return nil, err
	}
	if r.Archived {
		return nil, x.fail(http.StatusForbidden, msgArchived)
	}
	p := orgdomain.RepoTopicsReplaced{Repo: r.FullName(), Names: orgdomain.TopicNames(req.Names)}
	if err := s.command(x, v, p, refusals{
		// Maintain and archiving are checked above, so the domain refusing
		// beyond them is a twin bug answered as the permission.
		notAllowed: needMaintain,
		invalid:    func() error { return x.topicsInvalid(req.Names) },
	}); err != nil {
		return nil, err
	}
	after, err := s.reader.Repo(ctx, v, r.FullName())
	if err != nil {
		return nil, fmt.Errorf("the repository just given topics: %w", err)
	}
	return &oas.Topic{Names: after.TopicNames()}, nil
}

// repoScopes are the classic token scopes a write to the repository needs:
// repo, or public_repo for a public one (believed, as for a create), with a
// 404 without (requireScope's answer the callers give).
func repoScopes(r orgproj.Repo) []orgdomain.Scope {
	if r.Visibility == orgdomain.Public {
		return []orgdomain.Scope{scopeRepo, "public_repo"}
	}
	return []orgdomain.Scope{scopeRepo}
}

// topicsInvalid is the 422 for names the domain refused: one error for each
// name that isn't a topic, else the count.
func (x *exchange) topicsInvalid(names []string) error {
	bad := orgdomain.InvalidTopicNames(names)
	if len(bad) == 0 {
		return x.validationFailed(msgValidationFailed, topicsError(msgTooManyTopics))
	}
	errs := make([]fieldError, len(bad))
	for i, n := range bad {
		errs[i] = topicsError(fmt.Sprintf("%q", n) + msgTopicRule)
	}
	return x.validationFailed(msgValidationFailed, errs...)
}

// topicsError is the 422's error for the topics.
func topicsError(message string) fieldError {
	return fieldError{Resource: resourceRepository, Code: codeInvalid, Field: "names", Message: message}
}
