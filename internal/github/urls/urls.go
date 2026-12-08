// Package urls is the one rule for the URLs in the twin's responses, shared by
// REST and GraphQL so a consumer (and the agreement tests of card 012) sees
// the same URL for the same thing whichever API it asks.
//
//   - API URLs (REST's url fields and every template, and the Link header)
//     are rooted at the twin's own origin: the -api-url flag if set, else the
//     origin the request reached (honouring X-Forwarded-Proto). GitHub puts
//     api.github.com in them, and a client that follows one (octokit follows
//     rel="next" verbatim) must come back to the twin. GraphQL has no API-URL
//     fields today; anything that adds one uses Origin.
//   - Web, avatar and git URLs are GitHub's, because the twin serves no
//     website or avatars. A consumer that follows one leaves the twin, as it
//     would with a real GitHub's CDN. Clones are served at github.com's paths
//     on the twin's own host (docs/git.md), and git's url.<twin>.insteadOf
//     points clone_url there without changing what the APIs say.
package urls

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// GitHub's web, avatar and git URLs.
const (
	Web    = "https://github.com/"
	avatar = "https://avatars.githubusercontent.com/u/"
	// appAvatar is where an App's (and so its bot's) avatar is.
	appAvatar = "https://avatars.githubusercontent.com/in/"
	// teamAvatar is where a team's avatar is (believed, card 085).
	teamAvatar = "https://avatars.githubusercontent.com/t/"
	Git        = "git://github.com/"
	SSH        = "git@github.com:"
)

// Origin is the origin API URLs are rooted at: override if it isn't empty
// (the -api-url flag, without a trailing slash), else the one the request
// reached.
func Origin(r *http.Request, override string) string {
	if override != "" {
		return strings.TrimRight(override, "/")
	}
	scheme := "http"
	if r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") {
		scheme = "https"
	}
	return (&url.URL{Scheme: scheme, Host: r.Host}).String()
}

// Avatar is GitHub's avatar URL, with the requested size when there is one
// (observed 2026-11-29: "?v=4", and "?s=64&v=4" for size 64).
func Avatar(id int64, size *int) string {
	u := avatar + strconv.FormatInt(id, 10) + "?"
	if size != nil {
		u += "s=" + strconv.Itoa(*size) + "&"
	}
	return u + "v=4"
}

// TeamAvatar is a team's avatar URL at the size, which GraphQL's
// Team.avatarUrl always gives (its default is 400). Believed: the /t/ path
// and the query are Avatar's, with the team's ID; no capture has a team's.
func TeamAvatar(teamID int64, size int) string {
	return teamAvatar + strconv.FormatInt(teamID, 10) + "?s=" + strconv.Itoa(size) + "&v=4"
}

// AppAvatar is the avatar URL of an App's bot: the App's, by the App's ID,
// with the requested size as Avatar's (observed 2026-11-29 on
// copilot-pull-request-reviewer[bot] and kubernetes-prow[bot], REST and
// GraphQL: "https://avatars.githubusercontent.com/in/<app id>?v=4", and
// "?s=64&v=4" for size 64).
func AppAvatar(appID int64, size *int) string {
	u := appAvatar + strconv.FormatInt(appID, 10) + "?"
	if size != nil {
		u += "s=" + strconv.Itoa(*size) + "&"
	}
	return u + "v=4"
}
