// Package rest serves the twin's GitHub REST API.
//
// Every request is matched against the route table of GitHub's whole REST API
// (routes_gen.go). A path GitHub doesn't have gets GitHub's 404. A known
// operation gets the REST API version checks, then either the typed server
// ogen generates for the operations in operations.txt or, for everything
// else, the twin's "not implemented" response. See docs/rest-codegen.md.
package rest

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	ht "github.com/ogen-go/ogen/http"

	"github.com/jay-aye-see-kay/digital-twins/internal/github/auth"
	"github.com/jay-aye-see-kay/digital-twins/internal/github/rest/oas"
)

// ErrRouting means the route table and ogen's router disagree about a
// request: a bug in the twin, not a client error.
var ErrRouting = errors.New("route table and generated router disagree")

// Clock gives the simulated time. The twin never reads the wall clock. The
// server holds the twin (internal/twin) around every request, which is what
// makes it safe to read a clock that isn't safe for concurrent use.
type Clock interface {
	Now() time.Time
}

// Handler is the REST API as an http.Handler.
type Handler struct {
	clock  Clock
	authn  *auth.Authenticator
	routes *router
	api    *oas.Server
}

// New returns the REST handler. Every generated operation answers "not
// implemented" until a later card implements it. authn resolves the viewer of
// every request to a known route; a handler reads it with auth.ViewerFrom.
func New(clock Clock, authn *auth.Authenticator) (*Handler, error) {
	h := &Handler{clock: clock, authn: authn, routes: newRouter(operations)}
	api, err := oas.NewServer(oas.UnimplementedHandler{},
		oas.WithErrorHandler(h.apiError),
		oas.WithNotFound(h.routingBug),
		oas.WithMethodNotAllowed(func(w http.ResponseWriter, r *http.Request, _ string) { h.routingBug(w, r) }),
	)
	if err != nil {
		return nil, fmt.Errorf("rest: %w", err)
	}
	h.api = api
	return h, nil
}

type operationKey struct{}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// GitHub resolves the route before the version (observed 2026-11-29: an
	// unknown path with a bad version is a 404), and a method a path doesn't
	// have is a 404 too, not a 405.
	op, ok := h.routes.match(r.Method, r.URL.EscapedPath())
	if !ok {
		writeJSON(w, http.StatusNotFound, errorBody{Message: "Not Found", DocumentationURL: restDocs, Status: "404"})
		return
	}

	// Then the credentials, before the version: observed 2026-11-29, a bad
	// token with a bad version is a 401, and the 401 has no
	// X-GitHub-Api-Version-Selected.
	viewer, ok := h.authn.Authenticate(w, r)
	if !ok {
		return
	}

	header := r.Header.Get(versionHeader)
	now := h.clock.Now()
	version, err := selectVersion(header, now)
	if err != nil {
		retired := errors.Is(err, ErrRetiredVersion)
		status, message := http.StatusBadRequest, "Bad Request"
		if retired {
			status, message = http.StatusGone, "Gone"
		}
		writeJSON(w, status, errorBody{
			Message:          message,
			Errors:           versionErrorText(requestedVersion(header), now, retired),
			DocumentationURL: restDocs,
			Status:           strconv.Itoa(status),
		})
		return
	}
	w.Header().Set(versionSelectedHeader, string(version))

	if !op.generated {
		writeNotImplemented(w, op)
		return
	}
	h.api.ServeHTTP(w, r.WithContext(context.WithValue(auth.WithViewer(r.Context(), viewer), operationKey{}, op)))
}

// apiError handles errors from the generated server.
func (h *Handler) apiError(ctx context.Context, w http.ResponseWriter, _ *http.Request, err error) {
	op, _ := ctx.Value(operationKey{}).(operation)
	if errors.Is(err, ht.ErrNotImplemented) {
		writeNotImplemented(w, op)
		return
	}
	writeJSON(w, http.StatusInternalServerError, errorBody{Message: "twin error: " + err.Error(), Operation: op.id, Status: "500"})
}

// routingBug answers a request the route table sent to ogen but ogen's router
// doesn't know. Tests route every generated operation, so this shouldn't
// happen.
func (h *Handler) routingBug(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusInternalServerError, errorBody{
		Message: fmt.Sprintf("twin error: %v: %s %s", ErrRouting, r.Method, r.URL.EscapedPath()),
		Status:  "500",
	})
}

// restDocs is the documentation_url GitHub puts on its generic errors.
const restDocs = "https://docs.github.com/rest"

// errorBody is GitHub's error shape, plus "operation" on the twin's own
// errors. Field order matches GitHub's.
type errorBody struct {
	Message          string `json:"message"`
	Errors           string `json:"errors,omitempty"`
	DocumentationURL string `json:"documentation_url,omitempty"`
	Operation        string `json:"operation,omitempty"`
	Status           string `json:"status"`
}

// writeNotImplemented is the twin's answer for an operation it doesn't model
// yet. 501 is a status the real API doesn't return on these routes, so a
// consumer can't mistake it for GitHub's behaviour.
func writeNotImplemented(w http.ResponseWriter, op operation) {
	writeJSON(w, http.StatusNotImplemented, errorBody{
		Message:          "not implemented",
		DocumentationURL: op.docs,
		Operation:        op.id,
		Status:           "501",
	})
}

func writeJSON(w http.ResponseWriter, status int, body errorBody) {
	data, err := json.Marshal(body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write(data)
}
