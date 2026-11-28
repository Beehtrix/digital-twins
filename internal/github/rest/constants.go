package rest

import "github.com/jay-aye-see-kay/digital-twins/internal/projection/orgproj"

// The documented constants of the REST representations: fields GitHub always
// sends whose true value, for every account and repository the model can
// produce, is a fixed one, because the model has no cause that could change
// it. Each is derived here and nowhere else, as GraphQL's isSiteAdmin and
// archivedAt are, and TestConstantsNameTheirLimit fails when a cause that
// could change one is added to a domain, so whoever adds the cause makes it
// read the projection. Every other field is modelled, derived from identity
// (a URL), or not served at all: see fields.txt.

// accountLimits are the words of an event type (its underscore-separated
// tokens) that could change the account constants: an event type with one of
// them makes TestConstantsNameTheirLimit fail. Nothing sets a company, blog,
// Twitter name, bio, hireable flag or notification email (a profile has a
// name, an email and, for an organisation, a description and location),
// nothing follows or makes a gist, and nothing verifies an organisation or
// makes anyone a site administrator.
func accountLimits() []string {
	return []string{
		"company", "blog", "twitter", "bio", "hireable", "notification", "follow", "followed", "gist", "gists",
		"verified", "site_admin", "org_archived", "org_unarchived",
	}
}

// repoLimits are the same for the repository constants: no issues, pull
// requests, stars, watches, topics, pages, languages, licences or mirrors
// exist yet, so their counts are zero and their values empty. The pull request
// domain (card 016) breaks the issue and pull request rows; whoever adds it
// makes them count.
func repoLimits() []string {
	return []string{
		"issue", "issues", "pull", "pulls", "star", "starred", "watch", "watched", "topic", "topics", "pages",
		"language", "license", "licence", "mirror", "mirrored", "download", "downloads",
	}
}

const (
	// gravatarID is "" on every account (observed 2026-11-29 on the
	// personas, the organisation and octocat): GitHub stopped setting it.
	gravatarID = ""
	// userViewType is "public", as observed for every account, the viewer's
	// own included (a token without the user scope, which is every token
	// the twin has: it models no scopes).
	userViewType = "public"
	// blog is "" for a user or an organisation read as a user, and null for
	// an organisation read as one (observed 2026-11-29).
	userBlog = ""
)

func siteAdmin(orgproj.Actor) bool { return false }

// accountCount is followers, following and public_gists: nothing follows
// and nothing makes a gist.
func accountCount(orgproj.Actor) int { return 0 }

// verified is an organisation's is_verified: nothing verifies one.
func verified(orgproj.Account) bool { return false }

// repoCount is a repository's stargazers, watchers and open issues: none
// exists yet. open_issues counts pull requests too on GitHub, so the pull
// request domain changes this row (and the base world's expectations).
func repoCount(orgproj.Repo) int { return 0 }

// hasPages is false: nothing publishes pages.
func hasPages(orgproj.Repo) bool { return false }

// hasDownloads is the deprecated downloads feature, false for every new
// repository (observed 2026-11-29). It is in the 2022-11-28 version only:
// 2026-03-10 removes the field (REST API versions in docs/domain.md).
func hasDownloads(orgproj.Repo) bool { return false }

// topics is empty: nothing sets one.
func topics(orgproj.Repo) []string { return []string{} }
