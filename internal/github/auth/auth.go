// Package auth resolves who is calling the twin: the viewer of a request.
//
// The organisation domain answers differently for each kind of viewer
// (docs/domain.md "Viewers"), so both APIs ask here first. A bearer token maps
// to an actor declared in the event log (a user, or an App's bot) by a
// token_issued event; no Authorization header is the anonymous viewer; a token
// nobody issued is GitHub's 401. The viewer travels in the request context:
// handlers read it with ViewerFrom.
//
// What GitHub does, observed 2026-11-29 against api.github.com (not yet a
// recording; see "Callers" in docs/server.md):
//
//   - "Authorization: Bearer <t>" and "token <t>" (scheme case-insensitive)
//     are the same. An unknown or empty token is 401 {"message": "Bad
//     credentials", ...}, on any known route, public data included, and
//     before the API version is checked.
//   - Any other scheme (a bare word, Basic) is 401 "Requires authentication".
//     The twin doesn't implement Basic, though GitHub takes a token there.
//   - REST resolves the route first: a bad token on a path GitHub doesn't
//     have is a 404.
//   - /graphql answers a bad token the same REST-shaped 401, whatever the
//     body. With no token it answers 403 "API rate limit exceeded for <ip>",
//     with a graphql rate limit of 0.
package auth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/jay-aye-see-kay/digital-twins/internal/github/faults"
	"github.com/jay-aye-see-kay/digital-twins/internal/projection/orgproj"
)

// Sentinel errors.
var (
	// ErrBadCredentials means the request carried a token that nobody issued
	// (or no token after a Bearer or token scheme).
	ErrBadCredentials = errors.New("bad credentials")
	// ErrRequiresAuthentication means the Authorization header is in a form
	// the twin doesn't accept.
	ErrRequiresAuthentication = errors.New("requires authentication")
)

// Viewer is who is calling: a login, or empty for anonymous. It is the type
// the projection's reads take.
type Viewer = orgproj.Viewer

// Tokens looks a bearer token up. *orgproj.Reader implements it. It returns
// an error wrapping orgproj.ErrNotFound for a token nobody issued.
type Tokens interface {
	ViewerForToken(ctx context.Context, token string) (Viewer, error)
}

// Clock gives the simulated time, which dates a rate-limit reset.
type Clock interface {
	Now() time.Time
}

// Authenticator resolves requests to viewers. Like the log and the
// projection it reads, it must only be used while the server holds the twin
// (internal/twin), because looking a token up reads the projection.
type Authenticator struct {
	tokens Tokens
	clock  Clock
}

// New returns an Authenticator.
func New(tokens Tokens, clock Clock) *Authenticator {
	return &Authenticator{tokens: tokens, clock: clock}
}

type viewerKey struct{}

// WithViewer returns ctx carrying v.
func WithViewer(ctx context.Context, v Viewer) context.Context {
	return context.WithValue(ctx, viewerKey{}, v)
}

// ViewerFrom is the viewer an Authenticator put in the request's context. A
// context without one is anonymous, so a handler can't be given more access
// than the request earned.
func ViewerFrom(ctx context.Context) Viewer {
	v, _ := ctx.Value(viewerKey{}).(Viewer)
	return v
}

// Resolve is the viewer for a request's Authorization header: empty (anonymous)
// if there is none, ErrBadCredentials for an unknown token, and
// ErrRequiresAuthentication for a scheme other than Bearer or token.
func (a *Authenticator) Resolve(r *http.Request) (Viewer, error) {
	header := r.Header.Get("Authorization")
	if header == "" {
		return "", nil
	}
	scheme, token, _ := strings.Cut(header, " ")
	if !strings.EqualFold(scheme, "bearer") && !strings.EqualFold(scheme, "token") {
		return "", ErrRequiresAuthentication
	}
	return a.Token(r.Context(), strings.TrimSpace(token))
}

// Token is the viewer a token was issued to, or ErrBadCredentials if nobody
// issued it (an empty token included). Git sends its token another way
// (internal/github/gitserve), so it looks the token up here.
func (a *Authenticator) Token(ctx context.Context, token string) (Viewer, error) {
	v, err := a.tokens.ViewerForToken(ctx, token)
	switch {
	case errors.Is(err, orgproj.ErrNotFound):
		return "", ErrBadCredentials
	case err != nil:
		return "", fmt.Errorf("resolve token: %w", err)
	}
	return v, nil
}

// Authenticate resolves the request's viewer. If the credentials are refused
// it writes GitHub's 401 and returns false, and the caller must stop. On
// success the caller puts the viewer in the context with WithViewer, for the
// handler to read with ViewerFrom. An error that isn't a refusal (the
// projection failing) is a 500 in the twin's own shape.
func (a *Authenticator) Authenticate(w http.ResponseWriter, r *http.Request) (Viewer, bool) {
	v, err := a.Resolve(r)
	if err != nil {
		writeFailure(w, err)
		return "", false
	}
	return v, true
}

// RequireToken is for /graphql, which has no anonymous access: if the viewer
// Authenticate resolved is anonymous it writes GitHub's answer and returns
// false.
func (a *Authenticator) RequireToken(w http.ResponseWriter, r *http.Request, v Viewer) bool {
	if v != "" {
		return true
	}
	// Observed: the reset is an hour from now.
	faults.WriteAnonymousGraphQL(w, ClientIP(r), a.clock.Now().Add(time.Hour))
	return false
}

// ClientIP is the address GitHub's anonymous rate-limit messages name: the
// connection's.
func ClientIP(r *http.Request) string {
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return ip
}

const restDocs = "https://docs.github.com/rest"

func writeFailure(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrBadCredentials):
		writeBody(w, http.StatusUnauthorized, "Bad credentials", restDocs, "401")
	case errors.Is(err, ErrRequiresAuthentication):
		writeBody(w, http.StatusUnauthorized, "Requires authentication", restDocs, "401")
	default:
		writeBody(w, http.StatusInternalServerError, "twin error: "+err.Error(), "", "500")
	}
}

// writeBody writes GitHub's error shape: message, documentation_url and
// status, in that order, the last two left out when empty.
func writeBody(w http.ResponseWriter, code int, message, docs, status string) {
	type body struct {
		Message          string `json:"message"`
		DocumentationURL string `json:"documentation_url,omitempty"`
		Status           string `json:"status,omitempty"`
	}
	data, err := json.Marshal(body{Message: message, DocumentationURL: docs, Status: status})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_, _ = w.Write(data)
}
