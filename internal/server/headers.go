package server

import (
	"fmt"
	"net/http"
)

// exposeHeaders is GitHub's Access-Control-Expose-Headers, the same on every
// API response (observed on 950 of 959 captured exchanges, 2026-11-29; the
// rest are edge and error cases).
const exposeHeaders = "ETag, Link, Location, Retry-After, X-GitHub-OTP, X-RateLimit-Limit, " +
	"X-RateLimit-Remaining, X-RateLimit-Used, X-RateLimit-Resource, X-RateLimit-Reset, " +
	"X-OAuth-Scopes, X-Accepted-OAuth-Scopes, X-Poll-Interval, X-GitHub-Media-Type, " +
	"X-GitHub-SSO, X-GitHub-Request-Id, Deprecation, Sunset, Warning"

// Vary, as GitHub sends it: a successful REST read varies on who asks; the
// rest (writes, errors, GraphQL) only on the encoding (observed, captures/).
const (
	varyRead  = "Accept, Authorization, Cookie, X-GitHub-OTP,Accept-Encoding, Accept, X-Requested-With"
	varyOther = "Accept-Encoding, Accept, X-Requested-With"
)

// githubHeaders sets the headers api.github.com sends on every API response
// that the twin can say truthfully: constants of GitHub's edge (security,
// CORS, Server), the media type, Vary, and a request ID. Each value is the
// one observed on the test org (docs/fidelity.md; captures/). The handlers'
// own headers win, except Access-Control-Expose-Headers, which the generated
// REST server sets to its operation's headers only and GitHub doesn't.
//
// Not here: rate-limit and conditional-request headers (ETag, Last-Modified,
// Cache-Control, and Vary on a REST read), which the handlers write from the
// budget and the representation (docs/rate-limits.md), and OAuth scope
// headers, which would need modelling rather than a constant (a declared
// divergence in internal/fidelity).
func githubHeaders(h http.Header, r *http.Request, status int, graphQL bool, n int64) {
	set := func(name, value string) {
		if h.Get(name) == "" {
			h.Set(name, value)
		}
	}
	set("Server", "github.com")
	set("Strict-Transport-Security", "max-age=31536000; includeSubdomains; preload")
	set("X-Frame-Options", "deny")
	set("X-Content-Type-Options", "nosniff")
	set("X-XSS-Protection", "0")
	set("Referrer-Policy", "origin-when-cross-origin, strict-origin-when-cross-origin")
	set("Content-Security-Policy", "default-src 'none'")
	set("Access-Control-Allow-Origin", "*")
	h.Set("Access-Control-Expose-Headers", exposeHeaders)
	media := "github.v3; format=json"
	// A 400 from the GraphQL endpoint (a body that isn't a query: captured in
	// validation) is still v4; its 401 and the rest come from the edge or the
	// REST layer, and are v3.
	if graphQL && (status < http.StatusBadRequest || status == http.StatusBadRequest) {
		media = "github.v4; format=json"
	}
	redirect := status >= http.StatusMultipleChoices && status < http.StatusBadRequest && status != http.StatusNotModified
	switch {
	case redirect:
		// A redirect (a non-member's 302 to public_members) is an empty
		// text/html body with no media type (captured).
		set("Content-Type", "text/html;charset=utf-8")
	case status != http.StatusNotModified || h.Get("Content-Type") != "":
		// A token's 304 has no body to type; an anonymous one, from
		// GitHub's cache, keeps the cached response's types (observed).
		// REST keeps Content-Type for exactly the 304s that keep the
		// media type.
		set("X-GitHub-Media-Type", media)
	}
	vary := varyOther
	// Only a read with a body varies on who asks: a 204 (a membership
	// check) doesn't (captured).
	if !graphQL && r.Method == http.MethodGet && status == http.StatusOK {
		vary = varyRead
	}
	set("Vary", vary)
	// GitHub's request IDs are five hex groups; the twin's count requests,
	// so they're unique and the same on every replay.
	set("X-GitHub-Request-Id", requestID(n))
}

// requestID is the nth request's X-GitHub-Request-Id.
func requestID(n int64) string { return fmt.Sprintf("0000:000000:0000000:0000000:%08X", n) }
