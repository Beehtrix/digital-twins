package agreement

import (
	"encoding/json"
	"flag"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jay-aye-see-kay/digital-twins/internal/rng"
	"github.com/jay-aye-see-kay/digital-twins/internal/world"
)

// Each comparison has a twin to itself (twins lends them out). Every request
// holds the twin's one lock (docs/server.md), so comparisons sharing a twin
// wait in line for it, and waking the waiters cost more than the reads (card
// 055); on twins of their own they run on every core.

// TestBaseWorldAgrees compares every entity in the base world, over every
// variant and page size, and fails on a declared difference that never
// applies. (Splitting an entity's variants over parallel subtests didn't
// shorten it: the run is bound by the work, not by its longest entity.)
func TestBaseWorldAgrees(t *testing.T) {
	t.Parallel()
	pool := newTwins(t, nil)
	for _, e := range allEntities() {
		t.Run(e.name, func(t *testing.T) {
			t.Parallel()
			en, c := pool.borrow(t, 0)
			defer pool.giveBack(en, 0)
			e.check(t, en, c, true, nil, true)
		})
	}
}

// A step is one change to the world, made over the control plane: its
// events appended (JSONL; the clock stamps a line with no "at") and then the
// clock moved on by advance. then asserts what must be visible after it (nil
// for nothing more than agreement).
type step struct {
	name    string
	events  string
	advance time.Duration
	then    func(en *env)
	// thenOnly says nothing becomes visible at the step, so only its then
	// checks run after it, not the comparison of the whole world (the
	// exhaustive matrix still compares it, as verify doesn't: cells_test.go).
	// A step whose every response is byte-identical to the step before's
	// learns nothing from a comparison that is a function of the responses.
	thenOnly bool
}

// make makes the step on a twin.
func (s step) make(en *env) {
	if s.events != "" {
		en.appendEvents(s.events)
	}
	en.advance(s.advance)
}

// actors are the base-world viewers (by login) a step's events name: each
// event's actor, and every login its payload names, as a value (a
// collaborator's user, an invitee, a fork's owner) or as the owner of an
// "owner/name" (a pull request's head repository). Those are the viewers a
// change is most about, and the ones most likely to see what no one else
// does: alice's private fork is invisible to the organisation's owner.
func (s step) actors() []string {
	logins := map[string]bool{}
	for _, v := range world.Viewers() {
		if v.Login != "" {
			logins[v.Login] = true
		}
	}
	var out []string
	add := func(name string) {
		if logins[name] && !slices.Contains(out, name) {
			out = append(out, name)
		}
	}
	var walk func(v any)
	walk = func(v any) {
		switch x := v.(type) {
		case string:
			add(x)
			if owner, _, ok := strings.Cut(x, "/"); ok {
				add(owner)
			}
		case []any:
			for _, y := range x {
				walk(y)
			}
		case map[string]any:
			for _, k := range slices.Sorted(maps.Keys(x)) {
				walk(x[k])
			}
		}
	}
	for line := range strings.SplitSeq(s.events, "\n") {
		var ev struct {
			Actor   string `json:"actor"`
			Payload any    `json:"payload"`
		}
		// A line that isn't an event fails the step's append, loudly.
		if json.Unmarshal([]byte(line), &ev) != nil {
			continue
		}
		add(ev.Actor)
		walk(ev.Payload)
	}
	return out
}

// sampleSeed seeds the sample of viewers that -short compares after each
// change (sampleViewers). A failure under -short logs the seed; run the test
// again with -agreement.seed=N to replay it.
var sampleSeed = flag.Uint64("agreement.seed", 1, "the seed of the viewers -short samples after each change in the agreement tests")

// checkThrough makes the changes in order and, after each (but a thenOnly
// step), compares every entity (its first variant in pages of 100:
// entity.check), each entity in its own parallel subtest, and asserts what
// each step must make visible.
//
// With -short (mise run check) each entity is compared after each step as
// some of the viewers, not all: the owner, the step's actors, and a seeded
// sample of the rest in which every entity is compared at every step, and as
// every viewer kind at one step or more (sampleViewers). mise run verify
// compares every viewer at every step.
func checkThrough(t *testing.T, steps []step) {
	t.Helper()
	if testing.Short() {
		t.Logf("-short: viewers sampled with seed %d (replay with -agreement.seed=%d)", *sampleSeed, *sampleSeed)
	}
	pool := newTwins(t, steps)
	t.Run("what each change shows", func(t *testing.T) {
		t.Parallel()
		for i, s := range steps {
			t.Run(s.name, func(t *testing.T) {
				if s.then == nil {
					return
				}
				en, _ := pool.borrow(t, i+1)
				defer pool.giveBack(en, i+1)
				s.then(en)
			})
		}
	})
	for _, ent := range allEntities() {
		sample := func(seed uint64) []map[string]bool { return sampleViewers(ent, steps, seed) }
		recordSamples(t, ent.name, sample)
		t.Run(ent.name, func(t *testing.T) {
			t.Parallel()
			var kinds []map[string]bool
			if testing.Short() {
				kinds = sample(*sampleSeed)
			}
			for i, s := range steps {
				if s.thenOnly && !*exhaustive {
					continue
				}
				t.Run(s.name, func(t *testing.T) {
					var only map[string]bool
					if kinds != nil && !s.thenOnly {
						only = kinds[i]
						t.Logf("viewers (seed %d): %s", *sampleSeed, strings.Join(slices.Sorted(maps.Keys(only)), ", "))
					}
					en, c := pool.borrow(t, i+1)
					defer pool.giveBack(en, i+1)
					ent.check(t, en, c, false, only, !s.thenOnly)
				})
			}
		})
	}
}

// viewerKinds are the kinds of viewer an entity is compared as, in
// world.Viewers' order.
func viewerKinds(e entity) []string {
	var kinds []string
	for _, v := range world.Viewers() {
		if e.viewers == nil || e.viewers(v) {
			kinds = append(kinds, v.Kind)
		}
	}
	return kinds
}

// sampleViewers is, for each step, the viewer kinds an entity is compared as
// under -short: none at a thenOnly step; at every other, the first of the
// entity's viewers (the owner for most), the step's actors (step.actors),
// and the others in an order drawn from the seed (forked by the entity's
// name, so one entity's sample doesn't depend on the others), dealt out a
// few to a step, so every viewer kind is used at least once.
//
// The owner doesn't see all a change can show: alice's private fork is
// invisible to the owner, and three mutants wrong only for alice there were
// killed at 20 to 69% of seeds before the actors were added (card 058).
func sampleViewers(e entity, steps []step, seed uint64) []map[string]bool {
	kinds := viewerKinds(e)
	out := make([]map[string]bool, len(steps))
	var compared []int
	for i, s := range steps {
		out[i] = map[string]bool{}
		if !s.thenOnly {
			compared = append(compared, i)
		}
	}
	if len(kinds) == 0 || len(compared) == 0 {
		return out
	}
	kindOf := map[string]string{}
	for _, v := range world.Viewers() {
		kindOf[v.Login] = v.Kind
	}
	first, rest := kinds[0], kinds[1:]
	r := rng.New(seed).Fork(e.name)
	r.Shuffle(len(rest), func(i, j int) { rest[i], rest[j] = rest[j], rest[i] })
	per := (len(rest) + len(compared) - 1) / len(compared)
	for j, i := range compared {
		out[i][first] = true
		for _, login := range steps[i].actors() {
			if k := kindOf[login]; slices.Contains(kinds, k) {
				out[i][k] = true
			}
		}
		for x := range per {
			out[i][rest[(j*per+x)%len(rest)]] = true
		}
	}
	return out
}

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

// removedIn20260310 are the columns REST 2026-03-10 removes (docs/domain.md,
// REST API versions).
var removedIn20260310 = []string{"merge_commit_sha"}

// compareVersions compares an entity's REST rows under the two versions.
func compareVersions(t *testing.T, en *env, e entity, c cast) {
	t.Helper()
	old, next := en.client(t, "2022-11-28", 100), en.client(t, "2026-03-10", 100)
	variants := e.variants
	if len(variants) == 0 {
		variants = []variant{{}}
	}
	for _, v := range world.Viewers() {
		if e.viewers != nil && !e.viewers(v) {
			continue
		}
		for _, s := range e.subjects(c) {
			for _, vr := range variants {
				a, b := e.rest(old, v, s, vr), e.rest(next, v, s, vr)
				if k := dropRemoved(a, b); k != "" {
					t.Errorf("%s as %s of %s [%s]: 2026-03-10 has %s", e.name, v.Login, s, vr.name, k)
				}
				if d := diffResults(a, b); d != "" {
					t.Errorf("%s as %s of %s [%s]: %s", e.name, v.Login, s, vr.name, d)
				}
			}
		}
	}
}

// dropRemoved takes the columns 2026-03-10 removes out of the 2022-11-28
// rows, and names one the 2026-03-10 rows still have.
func dropRemoved(old, next result) string {
	for _, row := range next.rows {
		for _, k := range removedIn20260310 {
			if _, ok := row[k]; ok {
				return k
			}
		}
	}
	for _, row := range old.rows {
		for _, k := range removedIn20260310 {
			delete(row, k)
		}
	}
	return ""
}

// TestRESTVersionsAgree: both REST versions render the same projection, so
// every column is the same under 2022-11-28 and 2026-03-10, except those the
// later version removes, which it must not have.
func TestRESTVersionsAgree(t *testing.T) {
	t.Parallel()
	en := newEnv(t)
	// 2026-03-10 isn't a version until the simulated clock reaches its
	// release date (docs/domain.md, REST API versions).
	en.advance(70 * 24 * time.Hour)
	c := readCast(en)
	en.memo = newMemo() // the state changes no more (memo_test.go)
	for _, e := range allEntities() {
		if e.rest == nil {
			continue // no REST side yet (restPending)
		}
		t.Run(e.name, func(t *testing.T) {
			t.Parallel()
			compareVersions(t, en, e, c)
		})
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
