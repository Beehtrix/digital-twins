package server

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/vektah/gqlparser/v2/ast"
	"github.com/vektah/gqlparser/v2/parser"

	"github.com/jay-aye-see-kay/digital-twins/internal/clock"
	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog/faultdomain"
	"github.com/jay-aye-see-kay/digital-twins/internal/github/auth"
	"github.com/jay-aye-see-kay/digital-twins/internal/github/faults"
	"github.com/jay-aye-see-kay/digital-twins/internal/projection/orgproj"
	"github.com/jay-aye-see-kay/digital-twins/internal/twin"
)

// injector answers an API request with a scripted fault when a rule says so
// (docs/faults.md). It runs inside the twin's lock, before the handler, so a
// fault replaces the request entirely: nothing the handler would read or do
// happens.
type injector struct {
	twin   *twin.Twin
	authn  *auth.Authenticator
	reader *orgproj.Reader
	clock  *clock.Clock
}

// inject counts the request against the rules and, if one fires, writes its
// fault to w and returns true.
func (in *injector) inject(w http.ResponseWriter, r *http.Request, req faultdomain.Request, requestID string) (bool, error) {
	rule, err := in.twin.MatchFault(r.Context(), req)
	if err != nil || rule == nil {
		return false, err //nolint:wrapcheck // the twin's error already says it was matching faults
	}
	caller, err := in.caller(r)
	if err != nil {
		return false, err
	}
	faults.Write(w, rule.Rule, faults.Request{
		GraphQL: req.Path == faultdomain.GraphQLPath, Caller: caller, Now: in.clock.Now(), RequestID: requestID,
	})
	return true, nil
}

// caller is who the fault's message names. Credentials the twin refuses are
// treated as none: the fault replaces the request before GitHub's 401 could
// be written (a choice, not observed).
func (in *injector) caller(r *http.Request) (faults.Caller, error) {
	anon := faults.Caller{Kind: faults.KindAnonymous, IP: auth.ClientIP(r)}
	v, err := in.authn.Resolve(r)
	if err != nil || v == "" {
		if err != nil && !errors.Is(err, auth.ErrBadCredentials) && !errors.Is(err, auth.ErrRequiresAuthentication) {
			return faults.Caller{}, fmt.Errorf("fault caller: %w", err)
		}
		return anon, nil
	}
	kind, id, err := in.reader.RateLimitSubject(r.Context(), v)
	switch {
	case errors.Is(err, orgproj.ErrNotFound):
		return anon, nil
	case err != nil:
		return faults.Caller{}, fmt.Errorf("fault caller: %w", err)
	case kind == orgproj.KindBot:
		return faults.Caller{Kind: faults.KindBot, ID: id}, nil
	}
	return faults.Caller{Kind: faults.KindUser, ID: id}, nil
}

// faultRequest is what rules match the request by. For GraphQL it reads the
// body to find the operation's name and puts it back for the handler; it runs
// before the twin is locked, so a slow client can't hold the twin while it
// sends its query.
func faultRequest(r *http.Request, graphQL bool) faultdomain.Request {
	req := faultdomain.Request{Method: r.Method, Path: r.URL.Path}
	if !graphQL {
		return req
	}
	req.Path = faultdomain.GraphQLPath
	if r.Body == nil || r.Method != http.MethodPost {
		return req
	}
	data, err := io.ReadAll(r.Body)
	var rest io.Reader = bytes.NewReader(data)
	if err != nil {
		rest = io.MultiReader(rest, failReader{err})
	}
	r.Body = io.NopCloser(rest)
	if err == nil {
		req.Operation = operationName(data)
	}
	return req
}

// failReader returns err once the bytes read before it are used up, so the
// handler sees the same failure (a body over the cap, say) it would have.
type failReader struct{ err error }

func (f failReader) Read([]byte) (int, error) { return 0, f.err }

// operationName is the name of the operation a GraphQL request runs: its
// operationName, or the name of the document's only operation. It is empty
// for an anonymous operation, a document that doesn't parse, or several
// operations and no operationName (which GraphQL refuses anyway).
func operationName(body []byte) string {
	var params struct {
		Query         string `json:"query"`
		OperationName string `json:"operationName"`
	}
	if err := json.Unmarshal(body, &params); err != nil {
		return ""
	}
	if params.OperationName != "" {
		return params.OperationName
	}
	doc, err := parser.ParseQuery(&ast.Source{Input: params.Query})
	if err != nil || len(doc.Operations) != 1 {
		return ""
	}
	return doc.Operations[0].Name
}
