// Package faults writes GitHub's failure responses: the rate limits, gateway
// errors and timeouts a scripted fault answers with (card 021), and the
// anonymous GraphQL rate limit, which GitHub sends to every call without a
// token. Each shape names its source: a capture in captures/, or GitHub's
// docs, marked believed until it is recorded. docs/faults.md has the table.
package faults

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog/faultdomain"
)

// Caller is who a fault answers, as far as its message needs.
type Caller struct {
	// Kind is KindAnonymous, KindUser or KindBot.
	Kind string
	// ID is the user's or bot's database ID.
	ID int64
	// IP is the client's address, for an anonymous caller's message.
	IP string
}

// Caller kinds.
const (
	KindAnonymous = "anonymous"
	KindUser      = "user"
	KindBot       = "bot"
)

// Request is the call a fault answers.
type Request struct {
	GraphQL bool
	Caller  Caller
	// Now is the twin's clock, for X-RateLimit-Reset.
	Now time.Time
	// RequestID is the X-GitHub-Request-Id the response will carry, which
	// GitHub quotes in some messages.
	RequestID string
}

// Documentation URLs GitHub's rate-limit bodies point at.
const (
	// docsRateLimitAnonymous is captured: captures/20261129T034940Z-reads/006.
	docsRateLimitAnonymous = "https://docs.github.com/rest/overview/resources-in-the-rest-api#rate-limiting"
	// believed: the URLs GitHub's authenticated limits link to, as seen in
	// public client issues; not recorded.
	docsRateLimit          = "https://docs.github.com/rest/overview/rate-limits-for-the-rest-api"
	docsSecondaryRateLimit = "https://docs.github.com/free-pro-team@latest/rest/overview/rate-limits-for-the-rest-api#about-secondary-rate-limits"
)

// Rate-limit budgets the headers report. The twin doesn't model a budget
// (backlog: rate-limit-modelling), so a primary limit reports the documented
// size of the one that ran out, all used.
const (
	// limitAuthenticated is a personal access token's hourly budget, REST's
	// and GraphQL's: X-RateLimit-Limit 5000 is captured on every
	// authenticated read in captures/. An App installation's is believed.
	limitAuthenticated = 5000
	// limitAnonymousREST is believed: GitHub's docs give unauthenticated
	// REST 60 requests an hour.
	limitAnonymousREST = 60
)

// Write answers req with the rule's effect.
func Write(w http.ResponseWriter, rule faultdomain.Rule, req Request) {
	switch rule.Effect {
	case faultdomain.PrimaryRateLimit:
		writePrimary(w, rule, req)
	case faultdomain.SecondaryRateLimit:
		writeSecondary(w, rule, req)
	case faultdomain.Timeout:
		// believed: GitHub's docs say a request that runs over 10 seconds is
		// terminated with a "Server Error" message on REST, and on GraphQL
		// with a 502 or 504 saying "We couldn't respond to your request in
		// time"; the rest of that sentence is from GitHub's own error pages.
		// Answered at once: the twin never waits on the wall clock.
		if req.GraphQL {
			writeBody(w, rule.StatusOr(), body{Message: "We couldn't respond to your request in time. Sorry about that. Please try resubmitting your request and contact us if the problem persists."})
			return
		}
		writeBody(w, rule.StatusOr(), body{Message: "Server Error"})
	case faultdomain.BadGateway:
		// believed: the "Server Error" GitHub's docs name for a failed
		// request; a 502 has not been recorded.
		writeBody(w, http.StatusBadGateway, body{Message: "Server Error"})
	case faultdomain.ServiceUnavailable:
		// believed: GitHub's edge's wording for a 503; not recorded.
		writeBody(w, http.StatusServiceUnavailable, body{Message: "No server is currently available to service your request. Sorry about that. Please try resubmitting your request and contact us if the problem persists."})
	}
}

// writePrimary is the hourly budget run out. X-RateLimit-Remaining 0 and a
// Reset to wait for are GitHub's documented signal, on 403 or 429 for REST.
func writePrimary(w http.ResponseWriter, rule faultdomain.Rule, req Request) {
	reset := req.Now.Add(time.Duration(rule.ResetAfterOr()) * time.Second)
	if req.Caller.Kind == KindAnonymous {
		if req.GraphQL {
			// captured: the anonymous GraphQL 403.
			WriteAnonymousGraphQL(w, req.Caller.IP, reset)
			return
		}
		// believed: REST's anonymous limit, with the captured GraphQL
		// message and documentation URL and REST's documented budget.
		rateLimitHeaders(w.Header(), limitAnonymousREST, "core", reset)
		writeBody(w, rule.StatusOr(), body{Message: anonymousMessage(req.Caller.IP), DocumentationURL: docsRateLimitAnonymous})
		return
	}
	who := fmt.Sprintf("user ID %d", req.Caller.ID)
	if req.Caller.Kind == KindBot {
		who = fmt.Sprintf("installation ID %d", req.Caller.ID)
	}
	if req.GraphQL {
		// believed: GitHub's GraphQL docs say a primary limit is still a 200,
		// with an error and X-RateLimit-Remaining 0; the RATE_LIMITED type is
		// GraphQL's documented error type. No data: the query didn't run.
		rateLimitHeaders(w.Header(), limitAuthenticated, "graphql", reset)
		type gqlError struct {
			Type    string `json:"type"`
			Message string `json:"message"`
		}
		type gqlBody struct {
			Errors []gqlError `json:"errors"`
		}
		writeJSON(w, http.StatusOK, gqlBody{Errors: []gqlError{{Type: "RATE_LIMITED", Message: "API rate limit exceeded for " + who + "."}}})
		return
	}
	// believed: REST's authenticated primary limit, as public client issues
	// quote it.
	rateLimitHeaders(w.Header(), limitAuthenticated, "core", reset)
	status := rule.StatusOr()
	writeBody(w, status, body{
		Message:          fmt.Sprintf("API rate limit exceeded for %s. If you reach out to GitHub Support for help, please include the request ID %s.", who, req.RequestID),
		DocumentationURL: docsRateLimit, Status: strconv.Itoa(status),
	})
}

// writeSecondary is an abuse limit: 403 or 429 with a message that names the
// secondary limit, and Retry-After (GitHub's docs). Both APIs answer the same
// way (believed: GraphQL's docs allow 200 or 403). No X-RateLimit-* headers:
// on GitHub they report the primary budget, which the twin doesn't model.
func writeSecondary(w http.ResponseWriter, rule faultdomain.Rule, req Request) {
	w.Header().Set("Retry-After", strconv.Itoa(rule.RetryAfterOr()))
	status := rule.StatusOr()
	// believed: the message as public client issues quote it; clients such
	// as Octokit's throttling plugin look for "secondary rate" in it.
	writeBody(w, status, body{
		Message:          "You have exceeded a secondary rate limit. Please wait a few minutes before you try again. If you reach out to GitHub Support for help, please include the request ID " + req.RequestID + ".",
		DocumentationURL: docsSecondaryRateLimit, Status: strconv.Itoa(status),
	})
}

// WriteAnonymousGraphQL is GitHub's answer to a GraphQL call with no token,
// captured on the test org (captures/20261129T034940Z-reads/006 and 065):
// 403, a message naming the caller's address, no "status" key, and
// X-RateLimit-Limit, Remaining and Used all 0 with resource graphql.
func WriteAnonymousGraphQL(w http.ResponseWriter, ip string, reset time.Time) {
	h := w.Header()
	rateLimitHeaders(h, 0, "graphql", reset)
	h.Set("X-Ratelimit-Used", "0")
	writeBody(w, http.StatusForbidden, body{Message: anonymousMessage(ip), DocumentationURL: docsRateLimitAnonymous})
}

func anonymousMessage(ip string) string {
	return fmt.Sprintf("API rate limit exceeded for %s. (But here's the good news: Authenticated requests get a higher rate limit. Check out the documentation for more details.)", ip)
}

// rateLimitHeaders reports a budget of limit, all used. GitHub writes these as
// X-RateLimit-*; Go canonicalises header names, so they go out as
// X-Ratelimit-*, which clients read the same.
func rateLimitHeaders(h http.Header, limit int, resource string, reset time.Time) {
	h.Set("X-Ratelimit-Limit", strconv.Itoa(limit))
	h.Set("X-Ratelimit-Remaining", "0")
	h.Set("X-Ratelimit-Used", strconv.Itoa(limit))
	h.Set("X-Ratelimit-Resource", resource)
	h.Set("X-Ratelimit-Reset", strconv.FormatInt(reset.Unix(), 10))
}

// body is GitHub's REST error shape, in its key order.
type body struct {
	Message          string `json:"message"`
	DocumentationURL string `json:"documentation_url,omitempty"`
	Status           string `json:"status,omitempty"`
}

func writeBody(w http.ResponseWriter, status int, b body) { writeJSON(w, status, b) }

func writeJSON(w http.ResponseWriter, status int, v any) {
	data, err := json.Marshal(v)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write(data)
}
