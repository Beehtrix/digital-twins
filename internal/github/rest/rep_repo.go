package rest

import (
	"context"
	"errors"
	"fmt"

	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog/orgdomain"
	"github.com/jay-aye-see-kay/digital-twins/internal/github/auth"
	"github.com/jay-aye-see-kay/digital-twins/internal/projection/orgproj"
)

// A repository is the same fields in three schemas (minimal-repository in an
// organisation's or a user's list, repository in the viewer's list and an
// installation's, full-repository on its own), which fields.txt lists
// separately and which the generated types keep apart. One function builds
// the shared fields; each operation decodes them into its type.

// repoObj builds a repository as the viewer sees it. permissions is the
// viewer's effective permission and is left out for an anonymous caller
// (observed 2026-11-29: no permissions key at all, where a non-member gets
// pull only), but in an organisation's list (ReposListForOrg). The fork count is
// every fork, visible or not.
func (s *service) repoObj(ctx context.Context, x *exchange, v auth.Viewer, r orgproj.Repo) (*obj, error) {
	forks, err := s.reader.ForkCount(ctx, r.ID)
	if err != nil {
		return nil, fmt.Errorf("fork count: %w", err)
	}
	o := x.simpleRepoObj(r)
	o.set("git_url", gitURL+r.FullName()+".git").set("ssh_url", sshURL+r.FullName()+".git").
		set("clone_url", webURL+r.FullName()+".git").set("svn_url", webURL+r.FullName()).
		set("mirror_url", nil).set("homepage", optString(r.Homepage)).set("language", nil).
		set("forks_count", forks).set("stargazers_count", repoCount(r)).set("watchers_count", repoCount(r)).
		set("default_branch", r.DefaultBranch).set("open_issues_count", r.OpenIssues).
		set("is_template", r.IsTemplate).set("topics", topics(r)).
		set("has_issues", r.HasIssues).set("has_projects", r.HasProjects).set("has_wiki", r.HasWiki).
		set("has_pages", hasPages(r)).
		setIf(x.version == Version20221128, "has_downloads", hasDownloads(r)).
		set("has_discussions", r.HasDiscussions).set("has_pull_requests", r.HasPullRequests).
		set("archived", r.Archived).set("disabled", r.Disabled).set("visibility", string(r.Visibility)).
		set("pushed_at", nil).set("created_at", timestamp(r.CreatedAt)).set("updated_at", timestamp(r.UpdatedAt)).
		set("forks", forks).set("open_issues", r.OpenIssues).set("watchers", repoCount(r))
	if r.PushedAt != nil {
		o.set("pushed_at", timestamp(*r.PushedAt))
	}
	return o.setIf(v != "", "permissions", permissions(r.Permission)), nil
}

// simpleRepoObj is the identity of a repository and its URL templates, the
// fields every repository representation starts with: all a repository
// invitation shows of it (captured: org-reads), and the fields
// minimal-repository requires.
func (x *exchange) simpleRepoObj(r orgproj.Repo) *obj {
	api := x.repoAPI(r.FullName())
	o := newObj().
		set("id", r.ID).set("node_id", r.NodeID()).set("name", r.Name).set("full_name", r.FullName()).
		set("owner", x.simpleUser(r.Owner)).set("private", r.Private()).
		set("html_url", webURL+r.FullName()).set("description", optString(r.Description)).
		set("fork", r.Fork).set("url", api)
	for _, t := range repoTemplates() {
		o.set(t.field, api+t.suffix)
	}
	return o
}

// fullRepoObj is a repository's own representation: the shared fields, the
// owning organisation, and for a fork its parent and the root of its fork
// network, without the viewer's permissions (captured 2026-12-02, forks: not
// even for an admin of the source). A parent or source the viewer can't read
// is left out (believed: not observed). A viewer with push also gets the merge
// methods (card 041; captured: alpha and admin got allow_merge_commit,
// allow_squash_merge and allow_rebase_merge, charlie with read and anonymous
// none). The rest of that group isn't served yet (card 066).
func (s *service) fullRepoObj(ctx context.Context, x *exchange, v auth.Viewer, r orgproj.Repo) (*obj, error) {
	o, err := s.repoObj(ctx, x, v, r)
	if err != nil {
		return nil, err
	}
	if v != "" && r.Permission.AtLeast(orgdomain.Write) {
		m := r.MergeMethods()
		o.set("allow_merge_commit", m.MergeCommit).set("allow_squash_merge", m.Squash).set("allow_rebase_merge", m.Rebase)
	}
	if r.Owner.Kind == orgproj.KindOrganization {
		o.set("organization", x.simpleUser(r.Owner))
	}
	if !r.Fork || r.ParentID == nil {
		return o, nil
	}
	parent, err := s.reader.RepoByID(ctx, v, *r.ParentID)
	if errors.Is(err, orgproj.ErrNotFound) {
		return o, nil
	}
	if err != nil {
		return nil, fmt.Errorf("parent: %w", err)
	}
	po, err := s.repoObj(ctx, x, "", parent)
	if err != nil {
		return nil, err
	}
	o.set("parent", po)
	source := parent
	for source.Fork && source.ParentID != nil {
		next, err := s.reader.RepoByID(ctx, v, *source.ParentID)
		if errors.Is(err, orgproj.ErrNotFound) {
			return o, nil
		}
		if err != nil {
			return nil, fmt.Errorf("source: %w", err)
		}
		source = next
	}
	so, err := s.repoObj(ctx, x, "", source)
	if err != nil {
		return nil, err
	}
	return o.set("source", so), nil
}
