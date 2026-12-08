package rest

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog/orgdomain"
	"github.com/jay-aye-see-kay/digital-twins/internal/github/auth"
	"github.com/jay-aye-see-kay/digital-twins/internal/github/rest/oas"
)

// Repository create and delete (card 072), the twin's first writes, as
// command handlers (write.go). docs/rest-organisation.md#writes says what
// each answers and what of it was observed.

// GitHub's messages for the repository writes. Believed, from GitHub's
// answers outside the captures (no capture was refused one of these writes):
// each would be confirmed by org-writes.sh's denied viewers.
const (
	// A member creating in an organisation that doesn't let them, or a
	// non-member.
	msgNeedOrgAdmin = "You need admin access to the organization before adding a repository to it."
	// A viewer who can see a repository but isn't its admin, or whose
	// token lacks delete_repo, deleting it.
	msgNeedRepoAdmin = "Must have admin rights to Repository."
	// A name already taken in the account, case folded: GitHub's 422
	// message and its one errors[] entry.
	msgCreateFailed = "Repository creation failed."
	msgNameTaken    = "name already exists on this account"
)

// createRepo is a create body, the organisation's or the viewer's, as one
// request: what RepoCreated records, and what the twin doesn't model yet.
type createRepo struct {
	owner      string
	payload    orgdomain.RepoCreated
	unmodelled []string // the fields sent that the twin can't honour
}

// visibilityOf is the visibility a create body asks for: visibility, else
// private, else public (GitHub's default). believed: visibility wins over
// private when both are sent, as GitHub's description has private only for
// the older clients.
func visibilityOf(visibility string, private oas.OptBool) orgdomain.Visibility {
	switch {
	case visibility != "":
		return orgdomain.Visibility(visibility)
	case private.Or(false):
		return orgdomain.Private
	}
	return orgdomain.Public
}

// asked is what a body's flag asks for beyond GitHub's default, or nil:
// the generated decoder fills a flag that wasn't sent with the default from
// GitHub's description, so sent-as-the-default and not sent are the same
// request, and the event records neither.
func asked(o oas.OptBool, def bool) *bool {
	if v, ok := o.Get(); ok && v != def {
		return &v
	}
	return nil
}

// changes reports whether a flag the twin doesn't model asks for other than
// its default (see asked).
func changes(o oas.OptBool, def bool) bool { return asked(o, def) != nil }

// field is a body field the twin doesn't model, and whether it was sent.
type field struct {
	name string
	set  bool
}

// sentIf is the field name, sent if set.
func sentIf(name string, set bool) field { return field{name: name, set: set} }

// sent names the fields that were sent.
func sent(fields ...field) []string {
	var out []string
	for _, f := range fields {
		if f.set {
			out = append(out, f.name)
		}
	}
	return out
}

func orgCreate(org string, req *oas.ReposCreateInOrgReq) createRepo {
	return createRepo{
		owner: org,
		payload: orgdomain.RepoCreated{
			Owner: org, Name: req.Name, Visibility: visibilityOf(string(req.Visibility.Or("")), req.Private),
			AutoInit: req.AutoInit.Or(false), Description: req.Description.Or(""), Homepage: req.Homepage.Or(""),
			HasIssues: asked(req.HasIssues, true), HasProjects: asked(req.HasProjects, true),
			HasWiki: asked(req.HasWiki, true), IsTemplate: req.IsTemplate.Or(false),
		},
		unmodelled: sent(
			sentIf("has_downloads", changes(req.HasDownloads, true)), sentIf("team_id", req.TeamID.Set),
			sentIf("gitignore_template", req.GitignoreTemplate.Set), sentIf("license_template", req.LicenseTemplate.Set),
			sentIf("allow_squash_merge", changes(req.AllowSquashMerge, true)), sentIf("allow_merge_commit", changes(req.AllowMergeCommit, true)),
			sentIf("allow_rebase_merge", changes(req.AllowRebaseMerge, true)), sentIf("allow_auto_merge", changes(req.AllowAutoMerge, false)),
			sentIf("delete_branch_on_merge", changes(req.DeleteBranchOnMerge, false)),
			//nolint:staticcheck // deprecated in the description, still taken: off its default it isn't modelled
			sentIf("use_squash_pr_title_as_default", changes(req.UseSquashPrTitleAsDefault, false)),
			sentIf("squash_merge_commit_title", req.SquashMergeCommitTitle.Set),
			sentIf("squash_merge_commit_message", req.SquashMergeCommitMessage.Set),
			sentIf("merge_commit_title", req.MergeCommitTitle.Set), sentIf("merge_commit_message", req.MergeCommitMessage.Set),
			sentIf("custom_properties", req.CustomProperties.Set),
		),
	}
}

func userCreate(login string, req *oas.ReposCreateForAuthenticatedUserReq) createRepo {
	return createRepo{
		owner: login,
		payload: orgdomain.RepoCreated{
			Owner: login, Name: req.Name, Visibility: visibilityOf("", req.Private),
			AutoInit: req.AutoInit.Or(false), Description: req.Description.Or(""), Homepage: req.Homepage.Or(""),
			HasIssues: asked(req.HasIssues, true), HasProjects: asked(req.HasProjects, true),
			HasWiki: asked(req.HasWiki, true), HasDiscussions: asked(req.HasDiscussions, false),
			IsTemplate: req.IsTemplate.Or(false),
		},
		unmodelled: sent(
			sentIf("has_downloads", changes(req.HasDownloads, true)), sentIf("team_id", req.TeamID.Set),
			sentIf("gitignore_template", req.GitignoreTemplate.Set), sentIf("license_template", req.LicenseTemplate.Set),
			sentIf("allow_squash_merge", changes(req.AllowSquashMerge, true)), sentIf("allow_merge_commit", changes(req.AllowMergeCommit, true)),
			sentIf("allow_rebase_merge", changes(req.AllowRebaseMerge, true)), sentIf("allow_auto_merge", changes(req.AllowAutoMerge, false)),
			sentIf("delete_branch_on_merge", changes(req.DeleteBranchOnMerge, false)),
			sentIf("squash_merge_commit_title", req.SquashMergeCommitTitle.Set),
			sentIf("squash_merge_commit_message", req.SquashMergeCommitMessage.Set),
			sentIf("merge_commit_title", req.MergeCommitTitle.Set), sentIf("merge_commit_message", req.MergeCommitMessage.Set),
		),
	}
}

// ReposCreateInOrg is POST /orgs/{org}/repos (captured: new-repos, git-rest,
// issues-rest and issues-graphql, admin creating; the refusals are believed).
func (s *service) ReposCreateInOrg(ctx context.Context, req *oas.ReposCreateInOrgReq, params oas.ReposCreateInOrgParams) (oas.ReposCreateInOrgRes, error) {
	x, v := exchangeFrom(ctx), auth.ViewerFrom(ctx)
	if err := x.requireAuth(v, genericDocs); err != nil {
		return nil, err
	}
	if err := s.userWriter(x, v); err != nil {
		return nil, err
	}
	o, err := s.org(ctx, x, v, params.Org)
	if err != nil {
		return nil, err
	}
	out, err := s.createRepo(ctx, x, v, orgCreate(o.Login, req))
	if err != nil {
		return nil, err
	}
	return out, nil
}

// ReposCreateForAuthenticatedUser is POST /user/repos: the same create, in
// the viewer's own account (believed: not captured; org-writes.sh has it).
func (s *service) ReposCreateForAuthenticatedUser(ctx context.Context, req *oas.ReposCreateForAuthenticatedUserReq) (oas.ReposCreateForAuthenticatedUserRes, error) {
	x, v := exchangeFrom(ctx), auth.ViewerFrom(ctx)
	a, err := s.user(ctx, x, v, genericDocs)
	if err != nil {
		return nil, err
	}
	out, err := s.createRepo(ctx, x, v, userCreate(a.Login, req))
	if err != nil {
		return nil, err
	}
	return out, nil
}

// createRepo is what both creates do once the account is found: the token's
// scope, the body, one RepoCreated (whose check decides who may create in
// the account, and that the name is free), and the 201 with the repository
// as GET /repos/{owner}/{repo} would show it a moment later (less
// temp_clone_token and security_and_analysis) and its URL in Location (captured: the 201's body and Location, new-repos 002 and 015).
func (s *service) createRepo(ctx context.Context, x *exchange, v auth.Viewer, c createRepo) (*oas.FullRepositoryHeaders, error) {
	p := c.payload
	// believed: a classic token needs repo, or public_repo for a public
	// repository (X-Accepted-OAuth-Scopes: public_repo, repo, captured), and
	// GitHub hides the operation from one without, as it does other writes
	// a token's scopes don't reach.
	need := []orgdomain.Scope{"repo"}
	if p.Visibility == orgdomain.Public {
		need = append(need, "public_repo")
	}
	if err := x.requireScope(x.notFound, need...); err != nil {
		return nil, err
	}
	if len(c.unmodelled) > 0 {
		return nil, x.notImplemented("repository creation with " + strings.Join(c.unmodelled, ", "))
	}
	if err := x.checkRepoName(p.Name); err != nil {
		return nil, err
	}
	if err := s.command(x, v, p, refusals{
		notAllowed: func() error { return x.fail(http.StatusForbidden, msgNeedOrgAdmin) },
		exists: func() error {
			return x.validationFailed(msgCreateFailed, nameError(msgNameTaken))
		},
	}); err != nil {
		return nil, err
	}
	r, err := s.reader.Repo(ctx, v, c.owner+"/"+p.Name)
	if err != nil {
		return nil, fmt.Errorf("the repository just created: %w", err)
	}
	o, err := s.fullRepoObj(ctx, x, v, r)
	if err != nil {
		return nil, err
	}
	// The 201 is the read without the two fields GitHub adds only on a
	// later GET (captured: new-repos 002 and 015 have neither, 003 and 016
	// have temp_clone_token, 003 security_and_analysis).
	o.without("temp_clone_token", "security_and_analysis")
	var body oas.FullRepository
	if err := decodeInto(o, &body); err != nil {
		return nil, err
	}
	return &oas.FullRepositoryHeaders{Location: oas.NewOptString(x.repoAPI(r.FullName())), Response: body}, nil
}

// checkRepoName answers for a name the twin won't create as asked. An empty
// one is GitHub's 422 (believed: the message GitHub gives for a too-short
// name). Any other name GitHub doesn't keep as sent (characters outside
// letters, digits, '-', '_' and '.', or "." and "..") GitHub rewrites
// ("my repo" becomes "my-repo") rather than refuses; its exact rule wasn't
// captured, so the twin answers "not implemented" rather than guess.
func (x *exchange) checkRepoName(name string) error {
	if name == "" {
		return x.validationFailed(msgCreateFailed, nameError("name is too short (minimum is 1 character)"))
	}
	if _, _, err := orgdomain.SplitRepo("x/" + name); err != nil {
		return x.notImplemented("a repository name GitHub would rewrite")
	}
	return nil
}

// ReposDelete is DELETE /repos/{owner}/{repo} (captured: new-repos 077 and
// 078, forks 046, admin deleting; the refusals are believed). The
// repository is gone from every read, list and clone, and its name is free;
// deleting it again is a 404, as for any repository that doesn't exist
// (captured: new-repos 079 on).
func (s *service) ReposDelete(ctx context.Context, params oas.ReposDeleteParams) (oas.ReposDeleteRes, error) {
	x, v := exchangeFrom(ctx), auth.ViewerFrom(ctx)
	if err := x.requireAuth(v, genericDocs); err != nil {
		return nil, err
	}
	if err := s.userWriter(x, v); err != nil {
		return nil, err
	}
	r, err := s.repo(ctx, x, v, params.Owner, params.Repo)
	if err != nil {
		return nil, err
	}
	needAdmin := func() error { return x.fail(http.StatusForbidden, msgNeedRepoAdmin) }
	if !r.Permission.AtLeast(orgdomain.Admin) {
		return nil, needAdmin()
	}
	// believed: without delete_repo (X-Accepted-OAuth-Scopes, captured)
	// GitHub answers as for a viewer who isn't an admin.
	if err := x.requireScope(needAdmin, "delete_repo"); err != nil {
		return nil, err
	}
	forks, err := s.reader.ForkCount(ctx, r.ID)
	if err != nil {
		return nil, fmt.Errorf("fork count: %w", err)
	}
	if forks > 0 {
		// What becomes of the forks isn't modelled (orgdomain.RepoDeleted).
		return nil, x.notImplemented("deleting a repository with forks")
	}
	// The domain's rule beyond the admin: an organisation that doesn't let
	// members delete repositories (card 066).
	if err := s.command(x, v, orgdomain.RepoDeleted{Repo: r.FullName()}, refusals{notAllowed: needAdmin}); err != nil {
		return nil, err
	}
	return &oas.ReposDeleteNoContent{}, nil
}

// nameError is the 422's error for a repository's name.
func nameError(message string) fieldError {
	const name = "name"
	return fieldError{Resource: "Repository", Code: "custom", Field: name, Message: message}
}
