// Package server is the twin's HTTP surface: GitHub's GraphQL and REST APIs
// on one host like api.github.com, plus the /_twin control plane.
//
//	/graphql   GraphQL (internal/github/graphql)
//	/_twin/    the control plane (control.go): events, clock, status, dropped, faults
//	/          everything else is REST (internal/github/rest)
//
// Every API request runs inside twin.Twin.Exclusive, so the twin is one
// request at a time and a handler needs no locking of its own (see the twin
// package). The response is buffered and only written to the client after the
// twin is released.
//
// A handler gets the viewer from auth.ViewerFrom(r.Context()) and reads
// through the *orgproj.Reader it was constructed with (Twin.Reader). See
// docs/server.md.
package server

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog/faultdomain"
	"github.com/jay-aye-see-kay/digital-twins/internal/github/auth"
	"github.com/jay-aye-see-kay/digital-twins/internal/github/graphql"
	"github.com/jay-aye-see-kay/digital-twins/internal/github/rest"
	"github.com/jay-aye-see-kay/digital-twins/internal/twin"
)

// maxBody caps a request body (a GraphQL query, or the JSONL of
// POST /_twin/events). Far above anything a consumer sends.
const maxBody = 32 << 20

// Option configures New.
type Option func(*config)

type config struct{ apiURL string }

// WithAPIURL roots API URLs (REST's url fields and Link headers) at origin
// instead of the one each request reached (internal/github/urls).
func WithAPIURL(origin string) Option { return func(c *config) { c.apiURL = origin } }

// New returns the twin's HTTP handler.
func New(t *twin.Twin, opts ...Option) (http.Handler, error) {
	var cfg config
	for _, o := range opts {
		o(&cfg)
	}
	authn := auth.New(t.Reader(), t.Clock())
	gql, err := graphql.New(authn, t.Reader(), t.Pulls())
	if err != nil {
		return nil, fmt.Errorf("graphql: %w", err)
	}
	api, err := rest.New(t.Clock(), authn, t.Reader(), t.Pulls(), cfg.apiURL)
	if err != nil {
		return nil, fmt.Errorf("rest: %w", err)
	}
	c := &control{twin: t}
	in := &injector{twin: t, authn: authn, reader: t.Reader(), clock: t.Clock()}

	requests := new(int64) // counted under the twin's lock
	mux := http.NewServeMux()
	mux.Handle("/graphql", exclusive(t, gql, true, requests, in))
	mux.Handle("/_twin/", c)
	mux.Handle("/", exclusive(t, api, false, requests, in))
	return limitBody(mux), nil
}

func limitBody(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, maxBody)
		next.ServeHTTP(w, r)
	})
}

// holder is what exclusive needs of the twin: *twin.Twin.
type holder interface {
	Exclusive(fn func() error) error
}

// exclusive runs an API handler holding the twin, adds GitHub's headers
// (githubHeaders), and writes what it produced after releasing it. A broken
// twin answers 500 and says why: a consumer must not mistake its stale data
// for GitHub's.
//
// If in is not nil, the request is first counted against the scripted fault
// rules, and a rule that fires answers instead of the handler (faults.go).
func exclusive(t holder, next http.Handler, graphQL bool, requests *int64, in *injector) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		buf := newBuffer()
		var freq faultdomain.Request
		if in != nil {
			freq = faultRequest(r, graphQL)
		}
		err := t.Exclusive(func() error {
			faulted := false
			if in != nil {
				var err error
				if faulted, err = in.inject(buf, r, freq, requestID(*requests+1)); err != nil {
					return err
				}
			}
			if !faulted {
				next.ServeHTTP(buf, r)
			}
			*requests++
			status := buf.status
			if status == 0 {
				status = http.StatusOK
			}
			githubHeaders(buf.header, r, status, graphQL, *requests)
			return nil
		})
		if err != nil {
			writeTwinError(w, err)
			return
		}
		buf.writeTo(w)
	})
}

// writeTwinError answers a request the twin itself can't serve, in GitHub's
// error shape with 500, which GitHub's own APIs can send but never with this
// message.
func writeTwinError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	body := errorBody{Message: "twin error: " + err.Error(), Status: "500"}
	if errors.Is(err, twin.ErrBroken) {
		body.Message = "twin broken: " + err.Error()
	}
	writeJSON(w, status, body)
}
