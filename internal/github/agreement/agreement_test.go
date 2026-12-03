package agreement

import (
	"fmt"
	"maps"
	"net/http"
	"slices"
	"testing"

	"github.com/jay-aye-see-kay/digital-twins/internal/world"
)

// TestSampleCoversEveryViewerAndStep: whatever the seed, -short compares
// every entity at every step but a thenOnly one (always as its first viewer,
// the owner for most, and as the step's actors), and as each of its viewer
// kinds at least once, for as many steps as the change tests have, and for
// the change tests' own steps.
func TestSampleCoversEveryViewerAndStep(t *testing.T) {
	t.Parallel()
	lists := map[string][]step{"under change": underChangeSteps(), "at the same clock time": sameClockSteps()}
	for _, n := range []int{1, 3, 10, 20} {
		plain := make([]step, n)
		for i := range plain {
			plain[i] = step{name: fmt.Sprintf("step %d", i), thenOnly: n > 1 && i == 1}
		}
		lists[fmt.Sprintf("%d steps", n)] = plain
	}
	for _, seed := range []uint64{*sampleSeed, 1, 2, 3, 1 << 40} {
		for _, name := range slices.Sorted(maps.Keys(lists)) {
			for _, e := range allEntities() {
				checkSample(t, e, name, lists[name], seed)
			}
		}
	}
}

func checkSample(t *testing.T, e entity, name string, steps []step, seed uint64) {
	t.Helper()
	sample := sampleViewers(e, steps, seed)
	if len(sample) != len(steps) {
		t.Fatalf("%s, %s, seed %d: %d steps sampled, want %d", e.name, name, seed, len(sample), len(steps))
	}
	kinds := viewerKinds(e)
	seen := map[string]bool{}
	for i, s := range steps {
		got := sample[i]
		if s.thenOnly {
			if len(got) != 0 {
				t.Errorf("%s, %s, seed %d: step %q compares nothing, but is sampled as %v", e.name, name, seed, s.name, got)
			}
			continue
		}
		want := []string{kinds[0]}
		for _, login := range s.actors() {
			if k := viewerNamed(login).Kind; slices.Contains(kinds, k) {
				want = append(want, k)
			}
		}
		for _, k := range want {
			if !got[k] {
				t.Errorf("%s, %s, seed %d: step %q isn't compared as %s", e.name, name, seed, s.name, k)
			}
		}
		maps.Copy(seen, got)
	}
	for _, k := range kinds {
		if !seen[k] {
			t.Errorf("%s, %s, seed %d: never compared as %s", e.name, name, seed, k)
		}
	}
}

// TestStepActorsAreWhoTheEventsName pins step.actors on the change tests'
// steps: the actor and every viewer the payload names.
func TestStepActorsAreWhoTheEventsName(t *testing.T) {
	t.Parallel()
	want := map[string][]string{
		"a repository is created":                      {world.Owner},
		"a public repository becomes private":          {world.Owner},
		"a non-member is granted access":               {world.Owner, world.Frank},
		"a member leaves a repository's collaborators": {world.Owner, world.Bob},
		"the base permission drops to none":            {world.Owner},
		"someone joins":                                {world.Owner}, // zed is no viewer
		"the organisation's profile changes":           {world.Owner},
		"a repository is forked":                       {world.Alice},
		"a pull request is opened from the fork":       {world.Alice},
		"a repository is archived":                     {world.Owner},
		"scheduled":                                    {world.Owner},
		"a second before":                              nil,
		"at the time":                                  nil,
	}
	for _, s := range slices.Concat(underChangeSteps(), sameClockSteps()) {
		w, ok := want[s.name]
		if !ok {
			t.Errorf("step %q: no expected actors", s.name)
			continue
		}
		if got := s.actors(); !slices.Equal(got, w) {
			t.Errorf("step %q: actors %v, want %v", s.name, got, w)
		}
	}
}

// TestAnonymousGraphQLIsRefused is why anonymous REST is compared with a
// non-member's GraphQL: GraphQL won't talk to a caller with no token (a 403,
// observed 2026-11-29).
func TestAnonymousGraphQLIsRefused(t *testing.T) {
	t.Parallel()
	en := newEnv(t)
	r := en.client(t, "", 100).graphql(world.Viewers()[len(world.Viewers())-1], `{ viewer { login } }`)
	if gqlOutcome(t, r) != refused {
		t.Errorf("anonymous GraphQL: %d %s", r.status, r.raw)
	}
}

// aThing is something REST served the owner: where to ask for it, and its
// type, node ID and database ID.
type aThing struct {
	path, login, typ, node string
	id                     float64
}

// thingsInTheWorld reads every user, organisation and repository over REST as
// the owner, who can see them all.
func thingsInTheWorld(cl *client, c cast) []aThing {
	owner := viewerNamed(world.Owner)
	var out []aThing
	add := func(path, login, typ string, cols []column) {
		r := restOne(cl, owner, path, cols)
		if r.outcome != answered {
			return
		}
		f := r.rows[0]
		if typ == "" {
			typ = str(f["type"])
		}
		out = append(out, aThing{path: path, login: login, typ: typ, node: str(f["node_id"]), id: num(f["id"])})
	}
	for _, s := range c.users {
		add("/users/"+s, s, "", userCols)
	}
	for _, s := range c.orgs {
		add("/orgs/"+s, s, "", orgCols)
	}
	for _, s := range c.repos {
		add("/repos/"+s, "", "Repository", repoCols)
	}
	return out
}

// TestNodeIDsResolveToTheSameEntity: a REST node_id is a GraphQL node ID, and
// node(id:) finds exactly what REST shows the viewer, with the same database
// ID. What REST hides from a viewer, node() hides too.
func TestNodeIDsResolveToTheSameEntity(t *testing.T) {
	t.Parallel()
	en := newEnv(t)
	things := thingsInTheWorld(en.client(t, "", 100), readCast(en))
	for _, v := range world.Viewers() {
		if v.Login == "" {
			continue // GraphQL refuses it
		}
		t.Run(v.Login, func(t *testing.T) {
			t.Parallel()
			cl := en.client(t, "", 100)
			for _, th := range things {
				seen := cl.get(v, th.path).status == http.StatusOK
				r := cl.graphql(v, fmt.Sprintf(`{ node(id: %q) { __typename id ... on User { databaseId } ... on Organization { databaseId } ... on Repository { databaseId } } }`, th.node))
				got := obj(r.data["node"])
				switch {
				case !seen && got == nil:
				case !seen:
					t.Errorf("%s: node(%s) finds %s, which REST hides", v.Login, th.node, show(got))
				case got == nil:
					t.Errorf("%s: REST shows %s, but node is null: %s", v.Login, th.node, r.raw)
				case got["id"] != th.node || got["__typename"] != th.typ || num(got["databaseId"]) != th.id:
					t.Errorf("%s: node(%s) is %s, want a %s with databaseId %v", v.Login, th.node, show(got), th.typ, th.id)
				}
			}
		})
	}
	t.Run("repositoryOwner", func(t *testing.T) {
		t.Parallel()
		cl := en.client(t, "", 100)
		for _, th := range things {
			if th.login == "" {
				continue
			}
			r := cl.graphql(viewerNamed(world.Owner), fmt.Sprintf(`{ repositoryOwner(login: %q) { id } }`, th.login))
			if got := str(obj(obj(r.data)["repositoryOwner"])["id"]); got != th.node {
				t.Errorf("repositoryOwner(%s) is %q, want %s: %s", th.login, got, th.node, r.raw)
			}
		}
	})
}
