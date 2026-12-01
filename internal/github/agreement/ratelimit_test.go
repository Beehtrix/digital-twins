package agreement

import (
	"strconv"
	"testing"
	"time"

	"github.com/jay-aye-see-kay/digital-twins/internal/world"
)

// TestRateLimitAgrees checks that GraphQL's rateLimit and REST's
// GET /rate_limit report the same GraphQL budget for every signed-in viewer,
// before and after a query that spends from it (docs/rate-limits.md).
func TestRateLimitAgrees(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	c := e.client(t, "2022-11-28", 100)
	for _, v := range world.Viewers() {
		if v.Token == "" {
			continue // anonymous GraphQL is a 403
		}
		t.Run(v.Kind, func(t *testing.T) {
			t.Parallel()
			c := e.client(t, c.version, c.pageSize)
			free := c.graphql(v, "{ rateLimit { limit used remaining resetAt cost } }")
			agree(t, c, v, obj(free.data["rateLimit"]))
			spent := c.graphql(v, `{ repository(owner: "acme", name: "api") { name } rateLimit { limit used remaining resetAt cost } }`)
			if len(spent.errors) > 0 {
				t.Fatalf("errors: %s", spent.raw)
			}
			rl := obj(spent.data["rateLimit"])
			if got, want := num(rl["used"]), num(obj(free.data["rateLimit"])["used"])+1; got != want {
				t.Errorf("used after a query of cost 1: %v, want %v", got, want)
			}
			agree(t, c, v, rl)
		})
	}
}

func agree(t *testing.T, c *client, v world.Viewer, gql map[string]any) {
	t.Helper()
	r := c.get(v, "/rate_limit")
	rest := obj(obj(obj(r.body)["resources"])["graphql"])
	for _, k := range []string{"limit", "used", "remaining"} {
		if num(gql[k]) != num(rest[k]) {
			t.Errorf("%s: GraphQL %v, REST %v", k, gql[k], rest[k])
		}
	}
	reset, err := time.Parse(time.RFC3339, gql["resetAt"].(string)) //nolint:forcetypeassert // a test: a panic is a failure
	if err != nil {
		t.Fatal(err)
	}
	if want := strconv.FormatInt(reset.Unix(), 10); strconv.FormatFloat(num(rest["reset"]), 'f', 0, 64) != want {
		t.Errorf("reset: GraphQL %s (%s), REST %v", gql["resetAt"], want, rest["reset"])
	}
}
