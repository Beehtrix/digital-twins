package graphql

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jay-aye-see-kay/digital-twins/internal/github/graphql/exec"
	"github.com/jay-aye-see-kay/digital-twins/internal/github/graphql/model"
)

func post(t *testing.T, h http.Handler, query string) (int, string) {
	t.Helper()
	body, err := json.Marshal(map[string]string{"query": query})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/graphql", strings.NewReader(string(body)))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if ct := rec.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
		t.Errorf("Content-Type %q", ct)
	}
	return rec.Code, rec.Body.String()
}

func newTestHandler(t *testing.T) http.Handler {
	t.Helper()
	h, err := New()
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func assertResponse(t *testing.T, h http.Handler, query, want string) {
	t.Helper()
	status, got := post(t, h, query)
	if status != http.StatusOK || got != want {
		t.Errorf("query %s\n got %d %s\nwant 200 %s", query, status, got, want)
	}
}

func TestNonNullRootFieldIsNotImplemented(t *testing.T) {
	t.Parallel()
	// viewer is User!, so its error nulls the whole of data.
	assertResponse(t, newTestHandler(t), `{ viewer { login } }`,
		`{"data":null,"errors":[{"type":"NOT_IMPLEMENTED","path":["viewer"],"locations":[{"line":1,"column":3}],"message":"not implemented: Query.viewer"}]}`)
}

func TestNullableRootFieldIsNotImplemented(t *testing.T) {
	t.Parallel()
	assertResponse(t, newTestHandler(t), `query { organization(login: "acme") { login } }`,
		`{"data":{"organization":null},"errors":[{"type":"NOT_IMPLEMENTED","path":["organization"],"locations":[{"line":1,"column":9}],"message":"not implemented: Query.organization"}]}`)
}

func TestEveryRootFieldIsNotImplemented(t *testing.T) {
	t.Parallel()
	h := newTestHandler(t)
	assertResponse(t, h, `{ a: organization(login: "x") { login } b: repository(owner: "x", name: "y") { name } }`,
		`{"data":{"a":null,"b":null},"errors":[`+
			`{"type":"NOT_IMPLEMENTED","path":["a"],"locations":[{"line":1,"column":3}],"message":"not implemented: Query.organization"},`+
			`{"type":"NOT_IMPLEMENTED","path":["b"],"locations":[{"line":1,"column":41}],"message":"not implemented: Query.repository"}]}`)
}

// A listed field gets past the gate to the generated backstop resolver, which
// answers the same way.
func TestBackstopResolverIsNotImplemented(t *testing.T) {
	t.Parallel()
	h, err := newHandler(Unimplemented{}, map[string]bool{"Query.organization": true})
	if err != nil {
		t.Fatal(err)
	}
	assertResponse(t, h, `{ organization(login: "acme") { login } }`,
		`{"data":{"organization":null},"errors":[{"type":"NOT_IMPLEMENTED","path":["organization"],"locations":[{"line":1,"column":3}],"message":"not implemented: Query.organization"}]}`)
}

func TestIntrospectionIsServed(t *testing.T) {
	t.Parallel()
	assertResponse(t, newTestHandler(t), `{ __typename __schema { queryType { name } } __type(name: "Actor") { kind } }`,
		`{"data":{"__typename":"Query","__schema":{"queryType":{"name":"Query"}},"__type":{"kind":"INTERFACE"}}}`)
}

// A query that isn't valid against GitHub's schema fails validation and
// doesn't execute, so there's no data. gqlgen's message and extensions differ
// from GitHub's (see docs/graphql-codegen.md).
func TestUnknownFieldFailsValidation(t *testing.T) {
	t.Parallel()
	status, got := post(t, newTestHandler(t), `{ viewer { login noSuchField } }`)
	var resp struct {
		Data   *json.RawMessage `json:"data"`
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}
	if err := json.Unmarshal([]byte(got), &resp); err != nil {
		t.Fatal(err)
	}
	if status != http.StatusOK || resp.Data != nil || len(resp.Errors) != 1 ||
		!strings.Contains(resp.Errors[0].Message, "noSuchField") {
		t.Errorf("got %d %s", status, got)
	}
}

func TestImplementedFieldsMustBeInSchema(t *testing.T) {
	t.Parallel()
	_, err := newHandler(Unimplemented{}, map[string]bool{"Organization.login": true, "Organization.nope": true, "Actor.login": true})
	if !errors.Is(err, ErrBadImplementedField) || !strings.HasSuffix(err.Error(), ": Actor.login, Organization.nope") {
		t.Errorf("got %v", err)
	}
}

type orgRoot struct{ Unimplemented }

func (orgRoot) Query() exec.QueryResolver { return orgQuery{} }

type orgQuery struct{ UnimplementedQuery }

func (orgQuery) Organization(_ context.Context, login string) (*model.Organization, error) {
	name := "Acme"
	return &model.Organization{Login: login, Name: &name}, nil
}

// The gate covers fields gqlgen reads straight from a model struct, not just
// resolvers: Organization.name is set on the model but isn't listed, so it's
// "not implemented", never the struct's value.
func TestGateCoversModelFields(t *testing.T) {
	t.Parallel()
	h, err := newHandler(orgRoot{}, map[string]bool{"Query.organization": true, "Organization.login": true})
	if err != nil {
		t.Fatal(err)
	}
	assertResponse(t, h, `{ organization(login: "acme") { login name } }`,
		`{"data":{"organization":{"login":"acme","name":null}},"errors":[{"type":"NOT_IMPLEMENTED","path":["organization","name"],"locations":[{"line":1,"column":39}],"message":"not implemented: Organization.name"}]}`)
}
