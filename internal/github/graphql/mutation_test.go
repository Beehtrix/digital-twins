package graphql

import (
	"fmt"
	"testing"

	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog/orgdomain"
	"github.com/jay-aye-see-kay/digital-twins/internal/ids"
	"github.com/jay-aye-see-kay/digital-twins/internal/twin/twintest"
	"github.com/jay-aye-see-kay/digital-twins/internal/world"
)

// TestCreateRepository: createRepository appends one RepoCreated and
// answers with the repository as Query.repository shows it.
func TestCreateRepository(t *testing.T) {
	f := newBase(t)
	acme := str(obj(obj(f.ask(world.Owner, `{ organization(login: "acme") { id } }`).Data)["organization"])["id"])
	const repoFields = `nameWithOwner visibility isPrivate description homepageUrl hasIssuesEnabled hasWikiEnabled isTemplate viewerPermission`
	const fields = `clientMutationId repository { ` + repoFields + ` }`
	var r reply
	twintest.WantAppended(t, f.tw, func() {
		r = f.ask(world.Owner, fmt.Sprintf(`mutation { createRepository(input: {name: "web", ownerId: %q, visibility: PRIVATE, description: "The website", homepageUrl: "https://acme.example", hasIssuesEnabled: false, template: true, clientMutationId: "m1"}) { %s } }`, acme, fields))
	}, twintest.Want{Actor: world.Owner, Payload: orgdomain.RepoCreated{
		Owner: "acme", Name: "web", Visibility: orgdomain.Private, Description: "The website", Homepage: "https://acme.example",
		HasIssues: new(false), HasWiki: new(false), IsTemplate: true,
	}})
	r.want(t, `{"createRepository":{"clientMutationId":"m1","repository":{"nameWithOwner":"acme/web","visibility":"PRIVATE","isPrivate":true,
		"description":"The website","homepageUrl":"https://acme.example","hasIssuesEnabled":false,"hasWikiEnabled":false,"isTemplate":true,"viewerPermission":"ADMIN"}}}`)
	read := f.ask(world.Owner, `{ repository(owner: "acme", name: "web") { `+repoFields+` } }`)
	if jsonString(t, obj(read.Data)["repository"]) != jsonString(t, obj(obj(r.Data)["createRepository"])["repository"]) {
		t.Errorf("the payload isn't the read: %s against %s", r.Raw, read.Raw)
	}

	// Without ownerId, in the viewer's own account.
	twintest.WantAppended(t, f.tw, func() {
		r = f.ask("frank", `mutation { createRepository(input: {name: "blog", visibility: PUBLIC}) { repository { nameWithOwner } } }`)
	}, twintest.Want{Actor: "frank", Payload: orgdomain.RepoCreated{Owner: "frank", Name: "blog", Visibility: orgdomain.Public, HasWiki: new(false)}})
	r.want(t, `{"createRepository":{"repository":{"nameWithOwner":"frank/blog"}}}`)
}

// TestCreateRepositoryRefusals: each is an error at the mutation's path,
// with a null payload, and appends nothing.
func TestCreateRepositoryRefusals(t *testing.T) {
	f := newBase(t)
	acme := str(obj(obj(f.ask(world.Owner, `{ organization(login: "acme") { id } }`).Data)["organization"])["id"])
	f.append(`{"actor":"alice","type":"token_issued","payload":{"token":"alice-gist","login":"alice","scopes":["gist"]}}`)
	nobody := ids.Node(ids.Organization, 999999)
	cases := []struct {
		name, login, input, typ, message string
	}{
		{"a name taken", "frank", `{name: "dotfiles", visibility: PUBLIC}`, typeUnprocessable, "Name already exists on this account"},
		{"a member, when members can't create", "alice", fmt.Sprintf(`{name: "x", ownerId: %q, visibility: PUBLIC}`, acme), typeForbidden,
			"alice does not have the correct permissions to execute `CreateRepository`"},
		{"an owner that isn't there", world.Owner, fmt.Sprintf(`{name: "x", ownerId: %q, visibility: PUBLIC}`, nobody), typeNotFound,
			"Could not resolve to a node with the global id of '" + nobody + "'."},
		{"internal visibility", world.Owner, `{name: "x", visibility: INTERNAL}`, typeNotImplemented, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var r reply
			twintest.WantNothingAppended(t, f.tw, func() {
				r = f.ask(c.login, `mutation { createRepository(input: `+c.input+`) { repository { id } } }`)
			})
			if c.message == "" {
				if len(r.Errors) != 1 || str(r.Errors[0]["type"]) != c.typ {
					t.Errorf("want one %s error: %s", c.typ, r.Raw)
				}
				return
			}
			r.wantError(t, c.typ, `["createRepository"]`, c.message)
			r.wantData(t, `{"createRepository":null}`)
		})
	}
	// A token without repo or public_repo is refused before the mutation runs.
	twintest.WantNothingAppended(t, f.tw, func() {
		r := f.ask("token:alice-gist", `mutation { createRepository(input: {name: "x", visibility: PUBLIC}) { repository { id } } }`)
		if len(r.Errors) != 1 || str(r.Errors[0]["type"]) != typeInsufficientScopes || r.Data != nil {
			t.Errorf("want INSUFFICIENT_SCOPES and no data: %s", r.Raw)
		}
	})
}
