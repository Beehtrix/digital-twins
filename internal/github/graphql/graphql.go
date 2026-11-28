// Package graphql serves the twin's GitHub GraphQL API.
//
// gqlgen generates the server from GitHub's whole public schema, so every
// query that's valid against GitHub is valid here, with GitHub's names, types,
// nullability and introspection. A field gate answers "not implemented" for
// every field not listed in fields.txt, before any resolver or model field is
// read, so an unimplemented field can never come back as a zero value. See
// docs/graphql-codegen.md.
package graphql

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	gqlgen "github.com/99designs/gqlgen/graphql"
	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/vektah/gqlparser/v2/ast"
	"github.com/vektah/gqlparser/v2/gqlerror"

	"github.com/jay-aye-see-kay/digital-twins/internal/github/auth"
	"github.com/jay-aye-see-kay/digital-twins/internal/github/graphql/exec"
)

// ErrNotImplemented is wrapped by the error for a field the twin doesn't
// serve yet.
var ErrNotImplemented = errors.New("not implemented")

// ErrBadImplementedField means fields.txt lists a field GitHub's schema
// doesn't have.
var ErrBadImplementedField = errors.New("fields.txt lists a field not in the schema")

// typeNotImplemented is the twin's own error type. GitHub's execution errors
// carry a top-level "type" (NOT_FOUND, FORBIDDEN, ...); GitHub never sends
// this one, so a consumer can't mistake it for GitHub.
const typeNotImplemented = "NOT_IMPLEMENTED"

// New returns the GraphQL handler, to be served at /graphql. Like GitHub it
// authenticates before it reads the query: a token nobody issued is a 401 and
// no token is a 403 (see package auth). A resolver reads the viewer with
// auth.ViewerFrom.
func New(authn *auth.Authenticator) (http.Handler, error) {
	srv, err := newHandler(Unimplemented{}, implementedFields())
	if err != nil {
		return nil, err
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		viewer, ok := authn.Authenticate(w, r)
		if !ok || !authn.RequireToken(w, r, viewer) {
			return
		}
		srv.ServeHTTP(w, r.WithContext(auth.WithViewer(r.Context(), viewer)))
	}), nil
}

func newHandler(resolvers exec.ResolverRoot, implemented map[string]bool) (http.Handler, error) {
	es := exec.NewExecutableSchema(exec.Config{Resolvers: resolvers})
	if err := checkFields(es.Schema(), implemented); err != nil {
		return nil, err
	}
	srv := handler.New(es)
	srv.AddTransport(postTransport{})
	srv.Use(extension.Introspection{})
	srv.AroundFields(gate{implemented: implemented}.around)
	return srv, nil
}

// notImplemented is the error for the field being resolved. Path and
// locations are added by gqlgen.
func notImplemented(ctx context.Context) error {
	fc := gqlgen.GetFieldContext(ctx)
	return &gqlerror.Error{
		Err:        ErrNotImplemented,
		Message:    fmt.Sprintf("not implemented: %s.%s", fc.Object, fc.Field.Name),
		Extensions: map[string]any{"type": typeNotImplemented},
	}
}

// postTransport is gqlgen's POST transport with GitHub's response shape:
// an error's "type" is a top-level key, not an extension.
type postTransport struct{}

func (postTransport) Supports(r *http.Request) bool { return r.Method == http.MethodPost }

func (postTransport) Do(w http.ResponseWriter, r *http.Request, ex gqlgen.GraphExecutor) {
	ctx := r.Context()
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	var params gqlgen.RawParams
	if err := json.NewDecoder(r.Body).Decode(&params); err != nil {
		// GitHub answers malformed JSON with a REST-shaped 400 (believed).
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"message":"Problems parsing JSON","documentation_url":"https://docs.github.com/graphql","status":"400"}`))
		return
	}
	params.Headers = r.Header

	oc, errs := ex.CreateOperationContext(ctx, &params)
	if errs != nil {
		writeResponse(w, ex.DispatchError(gqlgen.WithOperationContext(ctx, oc), errs))
		return
	}
	responses, ctx := ex.DispatchOperation(ctx, oc)
	writeResponse(w, responses(ctx))
}

// response is a GraphQL response as GitHub writes it. Data is absent when the
// query didn't execute (a validation error) and null when it did but a
// non-null field failed.
type response struct {
	Data       json.RawMessage `json:"data,omitempty"`
	Errors     []responseError `json:"errors,omitempty"`
	Extensions map[string]any  `json:"extensions,omitempty"`
}

// responseError has GitHub's key order: type, path, extensions, locations,
// message (observed 2026-11-29 for NOT_FOUND and for a validation error).
type responseError struct {
	Type       string              `json:"type,omitempty"`
	Path       ast.Path            `json:"path,omitempty"`
	Extensions map[string]any      `json:"extensions,omitempty"`
	Locations  []gqlerror.Location `json:"locations,omitempty"`
	Message    string              `json:"message"`
}

func writeResponse(w http.ResponseWriter, r *gqlgen.Response) {
	out := response{Data: r.Data, Extensions: r.Extensions}
	for _, e := range r.Errors {
		re := responseError{Path: e.Path, Locations: e.Locations, Message: e.Message}
		for k, v := range e.Extensions {
			if t, ok := v.(string); ok && k == "type" {
				re.Type = t
				continue
			}
			if re.Extensions == nil {
				re.Extensions = map[string]any{}
			}
			re.Extensions[k] = v
		}
		out.Errors = append(out.Errors, re)
	}
	body, err := json.Marshal(out)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	_, _ = w.Write(body)
}
