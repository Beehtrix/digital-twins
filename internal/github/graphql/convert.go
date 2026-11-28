package graphql

import (
	"fmt"
	"strconv"
	"time"

	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog/orgdomain"
	"github.com/jay-aye-see-kay/digital-twins/internal/github/graphql/model"
	"github.com/jay-aye-see-kay/digital-twins/internal/projection"
	"github.com/jay-aye-see-kay/digital-twins/internal/projection/orgproj"
)

// Conversions from what the projection's reader returns to the models gqlgen
// serves. Only the fields in fields.txt are ever read from a model, so a
// converter sets exactly those (the gate answers "not implemented" for the
// rest, before the struct is looked at).

// The URLs are GitHub's: the twin doesn't serve a website or avatars, and
// consumers that follow a link would go to the real one.
const (
	webURL    = "https://github.com/"
	avatarURL = "https://avatars.githubusercontent.com/u/"
	sshHost   = "git@github.com:"
)

func timestamp(t time.Time) string { return projection.FormatTime(t) }

func intp(n int64) *int {
	i := int(n)
	return &i
}

// avatar is GitHub's avatar URL, with the requested size when there is one
// (observed 2026-11-29: "?v=4", and "?s=64&v=4" for size 64).
func avatar(id int64, size *int) string {
	u := avatarURL + strconv.FormatInt(id, 10) + "?"
	if size != nil {
		u += "s=" + strconv.Itoa(*size) + "&"
	}
	return u + "v=4"
}

// isSiteAdmin is GitHub's site-admin flag, which only a GitHub Enterprise Server
// administrator has. The twin has no site-admin cause (TestNoSiteAdminOrArchiveCause),
// so it is the true value for every account the model can produce: false. A
// card that adds the cause makes this read the projection.
func isSiteAdmin(orgproj.Account) bool { return false }

// archivedAt is when an organisation was archived. The twin has no cause that
// archives an organisation (docs/domain.md: "always null"), so null is the true
// value for every organisation the model can produce. A card that adds the
// cause makes this read the projection.
func archivedAt(orgproj.Org) *string { return nil }

func userModel(a orgproj.Account) *model.User {
	email := ""
	if a.Email != nil {
		email = *a.Email // GraphQL's email is non-null: empty when private
	}
	return &model.User{
		ID: a.NodeID(), DatabaseID: intp(a.ID), Login: a.Login, Name: a.Name, Email: email,
		URL: webURL + a.Login, ResourcePath: "/" + a.Login, IsSiteAdmin: isSiteAdmin(a),
		CreatedAt: timestamp(a.CreatedAt), UpdatedAt: timestamp(a.UpdatedAt),
	}
}

func orgModel(o orgproj.Org) *model.Organization {
	return &model.Organization{
		ID: o.NodeID(), DatabaseID: intp(o.ID), Login: o.Login, Name: o.Name, Description: o.Description,
		Email: o.Email, Location: o.Location, URL: webURL + o.Login, ResourcePath: "/" + o.Login,
		CreatedAt: timestamp(o.CreatedAt), UpdatedAt: timestamp(o.UpdatedAt),
		ArchivedAt: archivedAt(o), ViewerIsAMember: o.ViewerIsMember, ViewerCanAdminister: o.ViewerIsOwner,
	}
}

func botModel(a orgproj.Account) *model.Bot {
	return &model.Bot{
		ID: a.NodeID(), DatabaseID: intp(a.ID), Login: a.Login,
		URL: webURL + a.Login, ResourcePath: "/" + a.Login,
		CreatedAt: timestamp(a.CreatedAt), UpdatedAt: timestamp(a.UpdatedAt),
	}
}

// visibilityOf maps a visibility the projection holds to GraphQL's enum. The
// twin has no internal repositories, so anything else is a bug, not a default.
func visibilityOf(v orgdomain.Visibility) (model.RepositoryVisibility, error) {
	switch v {
	case orgdomain.Public:
		return model.RepositoryVisibilityPublic, nil
	case orgdomain.Private:
		return model.RepositoryVisibilityPrivate, nil
	}
	return "", fmt.Errorf("%w: repository visibility %q", ErrUnexpected, v)
}

// permissionOf maps a permission the projection holds to GraphQL's enum. None
// is an error: a viewer without access can't read the repository, so no
// converted repository or collaborator has it.
func permissionOf(p orgdomain.Permission) (model.RepositoryPermission, error) {
	switch p {
	case orgdomain.Admin:
		return model.RepositoryPermissionAdmin, nil
	case orgdomain.Maintain:
		return model.RepositoryPermissionMaintain, nil
	case orgdomain.Write:
		return model.RepositoryPermissionWrite, nil
	case orgdomain.Triage:
		return model.RepositoryPermissionTriage, nil
	case orgdomain.Read:
		return model.RepositoryPermissionRead, nil
	case orgdomain.None:
	}
	return "", fmt.Errorf("%w: permission %q", ErrUnexpected, p)
}

// repoModel converts a repository as the viewer sees it. viewerPermission is
// null for an App's bot, which the schema allows and GitHub does (believed:
// the schema says so, and nothing observed contradicts it).
func repoModel(r orgproj.Repo, viewerIsBot bool) (*model.Repository, error) {
	vis, err := visibilityOf(r.Visibility)
	if err != nil {
		return nil, err
	}
	m := &model.Repository{
		ID: r.NodeID(), DatabaseID: intp(r.ID), FullDatabaseID: new(strconv.FormatInt(r.ID, 10)),
		Name: r.Name, NameWithOwner: r.FullName(), Visibility: vis, IsPrivate: r.Private(),
		Description: r.Description, HomepageURL: r.Homepage,
		IsFork: r.Fork, IsArchived: r.Archived, IsDisabled: r.Disabled, IsTemplate: r.IsTemplate, IsEmpty: r.IsEmpty,
		HasIssuesEnabled: r.HasIssues, HasWikiEnabled: r.HasWiki, HasProjectsEnabled: r.HasProjects,
		HasDiscussionsEnabled: r.HasDiscussions, HasPullRequestsEnabled: r.HasPullRequests,
		CreatedAt: timestamp(r.CreatedAt), UpdatedAt: timestamp(r.UpdatedAt),
		URL: webURL + r.FullName(), ResourcePath: "/" + r.FullName(), SSHURL: sshHost + r.FullName() + ".git",
		ViewerCanAdminister: r.CanAdminister(),
	}
	if r.PushedAt != nil {
		m.PushedAt = new(timestamp(*r.PushedAt))
	}
	if !r.IsEmpty {
		m.DefaultBranchRef = &model.Ref{Name: r.DefaultBranch}
	}
	if !viewerIsBot {
		p, err := permissionOf(r.Permission)
		if err != nil {
			return nil, err
		}
		m.ViewerPermission = &p
	}
	return m, nil
}
