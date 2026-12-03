package rest

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jay-aye-see-kay/digital-twins/internal/world"
)

// rootExample is GitHub's example of GET / in the 2022-11-28 description
// (components/examples/root), byte for byte but for api.github.com, which is
// ORIGIN here. The twin's body is believed to be it (card 040).
const rootExample = `{"current_user_url":"ORIGIN/user","current_user_authorizations_html_url":"https://github.com/settings/connections/applications{/client_id}","authorizations_url":"ORIGIN/authorizations","code_search_url":"ORIGIN/search/code?q={query}{&page,per_page,sort,order}","commit_search_url":"ORIGIN/search/commits?q={query}{&page,per_page,sort,order}","emails_url":"ORIGIN/user/emails","emojis_url":"ORIGIN/emojis","events_url":"ORIGIN/events","feeds_url":"ORIGIN/feeds","followers_url":"ORIGIN/user/followers","following_url":"ORIGIN/user/following{/target}","gists_url":"ORIGIN/gists{/gist_id}","hub_url":"ORIGIN/hub","issue_search_url":"ORIGIN/search/issues?q={query}{&page,per_page,sort,order}","issues_url":"ORIGIN/issues","keys_url":"ORIGIN/user/keys","label_search_url":"ORIGIN/search/labels?q={query}&repository_id={repository_id}{&page,per_page}","notifications_url":"ORIGIN/notifications","organization_url":"ORIGIN/orgs/{org}","organization_repositories_url":"ORIGIN/orgs/{org}/repos{?type,page,per_page,sort}","organization_teams_url":"ORIGIN/orgs/{org}/teams","public_gists_url":"ORIGIN/gists/public","rate_limit_url":"ORIGIN/rate_limit","repository_url":"ORIGIN/repos/{owner}/{repo}","repository_search_url":"ORIGIN/search/repositories?q={query}{&page,per_page,sort,order}","current_user_repositories_url":"ORIGIN/user/repos{?type,page,per_page,sort}","starred_url":"ORIGIN/user/starred{/owner}{/repo}","starred_gists_url":"ORIGIN/gists/starred","topic_search_url":"ORIGIN/search/topics?q={query}{&page,per_page}","user_url":"ORIGIN/users/{user}","user_organizations_url":"ORIGIN/user/orgs","user_repositories_url":"ORIGIN/users/{user}/repos{?type,page,per_page,sort}","user_search_url":"ORIGIN/search/users?q={query}{&page,per_page,sort,order}"}`

// rootExample20260310 is the 2026-03-10 example: the same without
// authorizations_url and hub_url.
func rootExample20260310() string {
	return strings.NewReplacer(
		`"authorizations_url":"ORIGIN/authorizations",`, "",
		`"hub_url":"ORIGIN/hub",`, "",
	).Replace(rootExample)
}

func TestAPIRoot(t *testing.T) {
	t.Parallel()
	f := newBase(t)
	origin := strings.NewReplacer("ORIGIN", "http://twin.test")
	for _, tc := range []struct {
		viewer, version, want string
	}{
		{"alice", "", rootExample},
		{"", "", rootExample},
		{world.AppBot, "", rootExample},
		{"alice", "2026-03-10", rootExample20260310()},
		// Observed: an anonymous call is answered as 2022-11-28.
		{"", "2026-03-10", rootExample},
	} {
		r := f.get(tc.viewer, "/", "X-GitHub-Api-Version", tc.version)
		if r.Status != http.StatusOK {
			t.Fatalf("%q %s: status %d, %s", tc.viewer, tc.version, r.Status, r.Raw)
		}
		if want := origin.Replace(tc.want); r.Raw != want {
			t.Errorf("%q %s: body\n%s\nwant\n%s", tc.viewer, tc.version, r.Raw, want)
		}
		if got := header(r, "X-RateLimit-Resource"); got != "core" {
			t.Errorf("%q: X-RateLimit-Resource %s", tc.viewer, got)
		}
		if header(r, "ETag") == "<none>" || header(r, omittedHeader) != "<none>" {
			t.Errorf("%q: ETag %s, %s %s", tc.viewer, header(r, "ETag"), omittedHeader, header(r, omittedHeader))
		}
	}

	// What gh auth status reads: the token's scopes. Nothing is needed.
	r := f.get("alice", "/")
	if got := header(r, "X-OAuth-Scopes"); got != "gist, read:org, repo, user" {
		t.Errorf("X-OAuth-Scopes %q", got)
	}
	if got := header(r, "X-Accepted-OAuth-Scopes"); got != "" {
		t.Errorf("X-Accepted-OAuth-Scopes %q", got)
	}
	if got := header(f.get("", "/"), "X-OAuth-Scopes"); got != "<none>" {
		t.Errorf("anonymous X-OAuth-Scopes %q", got)
	}

}

// HEAD is the GET's headers (observed), here with its ETag.
func TestAPIRootHead(t *testing.T) {
	t.Parallel()
	f := newBase(t)
	get := f.get("alice", "/")
	hr := httptest.NewRequestWithContext(t.Context(), http.MethodHead, "/", nil)
	hr.Host = "twin.test"
	hr.Header.Set("Authorization", "Bearer "+token("alice"))
	hw := httptest.NewRecorder()
	if err := f.tw.Exclusive(func() error { f.h.ServeHTTP(hw, hr); return nil }); err != nil {
		t.Fatal(err)
	}
	if hw.Code != http.StatusOK || hw.Header().Get("ETag") != header(get, "ETag") || hw.Header().Get("X-Oauth-Scopes") != header(get, "X-OAuth-Scopes") {
		t.Errorf("HEAD: status %d, headers %v", hw.Code, hw.Header())
	}
}

func TestAPIRootErrors(t *testing.T) {
	t.Parallel()
	f := newBase(t)

	// A bad token is the usual 401, before the operation.
	if r := f.get("token:not-a-token", "/"); r.Status != http.StatusUnauthorized {
		t.Errorf("bad token: status %d, %s", r.Status, r.Raw)
	}

	// Rooted at -api-url like every other API URL.
	h, err := New(f.tw.Clock(), f.h.authn, f.h.meters, f.tw.Reader(), f.tw.Pulls(), "https://ghe.example/api/v3")
	if err != nil {
		t.Fatal(err)
	}
	g := &fixture{t: t, tw: f.tw, h: h}
	if r := g.get("alice", "/"); !strings.HasPrefix(r.Raw, `{"current_user_url":"https://ghe.example/api/v3/user",`) {
		t.Errorf("-api-url: %s", r.Raw)
	}
}
