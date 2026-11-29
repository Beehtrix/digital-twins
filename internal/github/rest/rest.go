// Package rest serves the twin's GitHub REST API.
//
// Every request is matched against the route table of GitHub's whole REST API
// (routes_gen.go). A path GitHub doesn't have gets GitHub's 404. A known
// operation gets the REST API version checks, then either the typed server
// ogen generates for the operations in operations.txt (the organisation
// domain: service.go; pull requests: service_pr.go) or, for everything else,
// the twin's "not implemented" response. See docs/rest-codegen.md,
// docs/rest-organisation.md and docs/rest-pull-requests.md.
package rest

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	ht "github.com/ogen-go/ogen/http"

	"github.com/jay-aye-see-kay/digital-twins/internal/github/auth"
	"github.com/jay-aye-see-kay/digital-twins/internal/github/rest/oas"
	"github.com/jay-aye-see-kay/digital-twins/internal/github/urls"
	"github.com/jay-aye-see-kay/digital-twins/internal/projection/orgproj"
	"github.com/jay-aye-see-kay/digital-twins/internal/projection/prproj"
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
	reader *orgproj.Reader
	pulls  *prproj.Reader
	api    *oas.Server
	// apiURL overrides the origin of API URLs (urls.Origin).
	apiURL string
}

// New returns the REST handler. authn resolves the viewer of every request to
// a known route; an operation reads it with auth.ViewerFrom. Every read goes
// through reader and pulls (the organisation and pull request domains), which
// decide what each viewer may see. apiURL, if not empty, is the origin API
// URLs are rooted at instead of the request's.
func New(clock Clock, authn *auth.Authenticator, reader *orgproj.Reader, pulls *prproj.Reader, apiURL string) (*Handler, error) {
	h := &Handler{clock: clock, authn: authn, routes: newRouter(operations), reader: reader, pulls: pulls, apiURL: apiURL}
	api, err := oas.NewServer(&service{reader: reader, pulls: pulls},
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

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// GitHub resolves the route before the version (observed 2026-11-29: an
	// unknown path with a bad version is a 404), and a method a path doesn't
	// have is a 404 too, not a 405.
	path, done := h.aliased(w, r)
	if done {
		return
	}
	op, ok := h.routes.match(r.Method, path)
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
	x := &exchange{op: op, version: version, api: urls.Origin(r, h.apiURL), rawQuery: r.URL.RawQuery}
	w = &omittedWriter{ResponseWriter: w, fields: omittedFieldsTable[version][op.id]}
	ctx := context.WithValue(auth.WithViewer(r.Context(), viewer), exchangeKey{}, x)
	req := r.WithContext(ctx)
	if path != r.URL.EscapedPath() {
		// Served as the named route the by-ID URL stands for.
		u := *r.URL
		u.Path, u.RawPath = unescapedPath(path), path
		req.URL = &u
	}
	h.api.ServeHTTP(w, req)
}

// omittedHeader lists, on a successful response, the top-level fields of its
// representation that the twin doesn't serve, so a consumer that finds a key
// missing can tell a gap in the model from a bug. The fields are absent from
// the body, never null. The list is generated from fields.txt and GitHub's
// description (omitted_gen.go); it doesn't name fields that are served but
// absent for some viewers (permissions for an anonymous caller).
const omittedHeader = "X-Twin-Omitted-Fields"

// omittedWriter adds omittedHeader to a response with a 2xx status.
type omittedWriter struct {
	http.ResponseWriter
	fields []string
}

func (w *omittedWriter) WriteHeader(code int) {
	if code >= 200 && code < 300 && len(w.fields) > 0 {
		w.Header().Set(omittedHeader, strings.Join(w.fields, ","))
	}
	w.ResponseWriter.WriteHeader(code)
}

// apiError handles errors from the generated server.
func (h *Handler) apiError(ctx context.Context, w http.ResponseWriter, _ *http.Request, err error) {
	x := exchangeFrom(ctx)
	switch {
	case errors.Is(err, ht.ErrNotImplemented):
		writeNotImplemented(w, x.op)
	case errors.Is(err, ErrProblem) && x.problem != nil:
		p := x.problem
		body := errorBody{Message: p.message, DocumentationURL: p.docs, Status: strconv.Itoa(p.status)}
		if p.status == http.StatusNotImplemented {
			// The twin's own: say which operation, as the route table's does.
			body.Operation = x.op.id
		}
		writeJSON(w, p.status, body)
	default:
		writeJSON(w, http.StatusInternalServerError, errorBody{Message: "twin error: " + err.Error(), Operation: x.op.id, Status: "500"})
	}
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
