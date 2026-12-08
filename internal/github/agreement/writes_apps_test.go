package agreement

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/jay-aye-see-kay/digital-twins/internal/github/auth"
	"github.com/jay-aye-see-kay/digital-twins/internal/world"
)

// TestAppTokensReadBackAcrossAPIs: the App makes an installation token with
// its JWT and both APIs read as it does (card 081), the token's own
// narrowing included; revoked, both refuse it. GraphQL takes no JWT, so the
// App's own reads are REST's (internal/github/rest apps_test.go).
func TestAppTokensReadBackAcrossAPIs(t *testing.T) {
	t.Parallel()
	en := newEnv(t)
	cl := en.client(t, "", 100)
	now := epoch()
	// A JWT's iss is the App's client ID, as GET /apps/{slug} shows its
	// owner.
	var app struct {
		ClientID string `json:"client_id"`
	}
	if r := cl.send(http.MethodGet, "/apps/"+world.App, viewerNamed(world.Owner).Token, "", ""); r.status != http.StatusOK || json.Unmarshal([]byte(r.raw), &app) != nil {
		t.Fatalf("GET /apps/%s: %d %s", world.App, r.status, r.raw)
	}
	jwt, err := auth.SignJWT(world.AppKey(), app.ClientID, now.Add(-time.Minute), now.Add(9*time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	var inst struct {
		ID int64 `json:"id"`
	}
	if r := cl.send(http.MethodGet, "/orgs/acme/installation", jwt, "", ""); r.status != http.StatusOK || json.Unmarshal([]byte(r.raw), &inst) != nil {
		t.Fatalf("GET /orgs/acme/installation: %d %s", r.status, r.raw)
	}
	token := func(body string) world.Viewer {
		t.Helper()
		r := cl.send(http.MethodPost, fmt.Sprintf("/app/installations/%d/access_tokens", inst.ID), jwt, "", body)
		var made struct {
			Token string `json:"token"`
		}
		if r.status != http.StatusCreated || json.Unmarshal([]byte(r.raw), &made) != nil {
			t.Fatalf("POST access_tokens %s: %d %s", body, r.status, r.raw)
		}
		return world.Viewer{Kind: "app installation", Login: world.AppBot, Token: made.Token}
	}
	whole := token("")
	agreesAs(t, en, installationRepositories(), "acme", whole)
	agreesAs(t, en, repository(), "acme/ops", whole)
	agreesAs(t, en, members(), "acme", whole)

	// Without members, neither API lists them.
	narrow := token(`{"permissions":{"metadata":"read","contents":"read"}}`)
	if r := cl.send(http.MethodGet, "/orgs/acme/members", narrow.Token, "", ""); r.status != http.StatusForbidden {
		t.Errorf("REST members without the permission: %d %s", r.status, r.raw)
	}
	if r := cl.graphql(narrow, `{ organization(login: "acme") { membersWithRole(first: 1) { totalCount } } }`); len(r.errors) != 1 || r.errors[0].Type != "FORBIDDEN" {
		t.Errorf("GraphQL members without the permission: %s", r.raw)
	}
	agreesAs(t, en, repository(), "acme/ops", narrow)

	for _, v := range []world.Viewer{whole, narrow} {
		if r := cl.send(http.MethodDelete, "/installation/token", v.Token, "", ""); r.status != http.StatusNoContent {
			t.Fatalf("DELETE /installation/token: %d %s", r.status, r.raw)
		}
		if r := cl.send(http.MethodGet, "/repos/acme/api", v.Token, "", ""); r.status != http.StatusUnauthorized {
			t.Errorf("REST after revoking: %d", r.status)
		}
		if r := cl.send(http.MethodPost, "/graphql", v.Token, "", `{"query":"{ viewer { login } }"}`); r.status != http.StatusUnauthorized {
			t.Errorf("GraphQL after revoking: %d", r.status)
		}
	}
}

// agreesAs is entityAgrees for a viewer the base world doesn't name: a
// token a test made.
func agreesAs(t *testing.T, en *env, e entity, subject string, v world.Viewer) {
	t.Helper()
	cl := en.client(t, "", 100)
	rep := outcomeReport{fired: map[int]int{}, restKeys: map[string]bool{}}
	vr := variant{}
	if len(e.variants) > 0 {
		vr = e.variants[0]
	}
	e.compareOne(t, cl, readCast(en), v, subject, vr, &rep)
}
