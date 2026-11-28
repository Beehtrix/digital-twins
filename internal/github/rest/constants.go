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

// The guard on the constants is a list of the event types reviewed and known
// not to change them, and TestConstantsNameTheirLimit fails on any event type
// that isn't on it: a new cause (commits pushed, a pull request opened, a
// comment posted, a review submitted, a file written) could silently make
// language, size, open_issues or a count wrong, and an unknown name can't be
// judged by a keyword. Whoever adds an event type reads this file, decides
// whether it changes a constant (then the field must read the projection) and
// adds it to the group it is safe for.

// accountSafe are the event types known not to change the account constants.
// A user's profile is a name and an email, an organisation's adds a description
// and location, so nothing here sets a company, blog, Twitter name, bio,
// hireable flag or notification email, follows, makes a gist, verifies an
// organisation or makes a site administrator.
func accountSafe() []string {
	return []string{
		"user_created", "user_profile_changed", "org_created", "org_profile_changed", "org_setting_changed", "org_plan_set",
		"member_invited", "invitation_accepted", "member_role_changed", "membership_publicised", "membership_concealed", "member_removed",
		"repo_created", "repo_settings_changed", "repo_visibility_changed", "repo_archived", "repo_unarchived", "repo_forked",
		"collaborator_added", "collaborator_permission_changed", "collaborator_removed",
		"app_registered", "app_installed", "app_installation_changed", "app_uninstalled", "token_issued",
	}
}

// repoSafe are the event types known not to change the repository constants
// (stars, watchers and issue counts, language, topics, pages, mirror): none
// of them stars, watches, opens an issue or pull request, sets a topic or
// pushes content. repo_forked changes forks_count, which is modelled, not a
// constant. An auto-initialised repository stands in for a push without
// content, so language stays null.
func repoSafe() []string { return accountSafe() }

const (
	// gravatarID is "" on every account (observed 2026-11-29 on the
	// personas and the test organisation): GitHub stopped setting it.
	gravatarID = ""
	// userViewType is "public", as observed for every account, the viewer's
	// own included (a token without the user scope, which is every token
	// the twin has: it models no scopes).
	userViewType = "public"
	// userBlog is the blog of a user, and of an organisation read through
	// /users/{user}: "" (observed 2026-11-29). An organisation read through
	// /orgs/{org} has a null blog, which orgFull sets itself.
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
