package rest

import (
	"context"
	"strings"

	"github.com/jay-aye-see-kay/digital-twins/internal/github/rest/oas"
	"github.com/jay-aye-see-kay/digital-twins/internal/github/urls"
)

// MetaRoot is GET /, the API root: the same object of URL templates for
// every caller (anonymous, a user's token, an App's bot), rooted at the
// twin's origin like every other API URL. gh reads X-OAuth-Scopes off it for
// `gh auth status`; other consumers call it as a cheap auth check. The body
// and the headers are believed, from GitHub's description and its example
// (card 040): no capture of GET / exists yet (scripts/capture/root.sh).
func (s *service) MetaRoot(ctx context.Context) (*oas.Root, error) {
	x := exchangeFrom(ctx)
	var out oas.Root
	if err := decodeInto(x.root(), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// rootTable is the API root's fields in GitHub's order, from the
// description's example: the field, its suffix of the API origin, and a flag:
// "web" for a suffix of GitHub's web origin instead, "2022" for a field only
// 2022-11-28 has (2026-03-10 removes authorizations_url and hub_url).
const rootTable = `
current_user_url                     /user
current_user_authorizations_html_url settings/connections/applications{/client_id} web
authorizations_url                   /authorizations 2022
code_search_url                      /search/code?q={query}{&page,per_page,sort,order}
commit_search_url                    /search/commits?q={query}{&page,per_page,sort,order}
emails_url                           /user/emails
emojis_url                           /emojis
events_url                           /events
feeds_url                            /feeds
followers_url                        /user/followers
following_url                        /user/following{/target}
gists_url                            /gists{/gist_id}
hub_url                              /hub 2022
issue_search_url                     /search/issues?q={query}{&page,per_page,sort,order}
issues_url                           /issues
keys_url                             /user/keys
label_search_url                     /search/labels?q={query}&repository_id={repository_id}{&page,per_page}
notifications_url                    /notifications
organization_url                     /orgs/{org}
organization_repositories_url        /orgs/{org}/repos{?type,page,per_page,sort}
organization_teams_url               /orgs/{org}/teams
public_gists_url                     /gists/public
rate_limit_url                       /rate_limit
repository_url                       /repos/{owner}/{repo}
repository_search_url                /search/repositories?q={query}{&page,per_page,sort,order}
current_user_repositories_url        /user/repos{?type,page,per_page,sort}
starred_url                          /user/starred{/owner}{/repo}
starred_gists_url                    /gists/starred
topic_search_url                     /search/topics?q={query}{&page,per_page}
user_url                             /users/{user}
user_organizations_url               /user/orgs
user_repositories_url                /users/{user}/repos{?type,page,per_page,sort}
user_search_url                      /search/users?q={query}{&page,per_page,sort,order}
`

// root is the API root's body for the exchange's origin and version.
func (x *exchange) root() *obj {
	o := newObj()
	for line := range strings.Lines(rootTable) {
		cols := strings.Fields(line)
		if len(cols) < 2 {
			continue
		}
		base, flag := x.api, ""
		if len(cols) > 2 {
			flag = cols[2]
		}
		if flag == "web" {
			base = urls.Web
		}
		o.setIf(flag != "2022" || x.version == Version20221128, cols[0], base+cols[1])
	}
	return o
}
