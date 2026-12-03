package agreement

import (
	"encoding/json"
	"flag"
	"maps"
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

// The tests each shard runs on its entities (shards.go), as its package's
// tests of the same names: TestBaseWorldAgrees, TestAgreementUnderChange,
// TestAgreementAtTheSameClockTime and TestRESTVersionsAgree.

// BaseWorldAgrees is TestBaseWorldAgrees: it compares each of the shard's
// entities in the base world, over every variant and page size, and fails on
// a declared difference that never applies (which is only stale over the
// whole matrix of the entity, and an entity is in one shard). (Splitting an
// entity's variants over parallel subtests didn't shorten it: the run is
// bound by the work, not by its longest entity.)
func BaseWorldAgrees(t *testing.T) {
	t.Helper()
	t.Parallel()
	pool := newTwins(t, nil)
	for _, e := range shardEntities(t) {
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
	// exhaustive matrix still compares it, as verify doesn't: recorder.go).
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
// step), compares each of the entities (its first variant in pages of 100:
// entity.check), each entity in its own parallel subtest. What each step
// must make visible is asserted once, by this package's own change tests
// (checkThen), not by every shard.
//
// With -short (mise run check) each entity is compared after each step as
// some of the viewers, not all: the owner, the step's actors, and a seeded
// sample of the rest in which every entity is compared at every step, and as
// every viewer kind at one step or more (sampleViewers). mise run verify
// compares every viewer at every step.
func checkThrough(t *testing.T, steps []step, entities []entity) {
	t.Helper()
	if testing.Short() {
		t.Logf("-short: viewers sampled with seed %d (replay with -agreement.seed=%d)", *sampleSeed, *sampleSeed)
	}
	pool := newTwins(t, steps)
	for _, ent := range entities {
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

// checkThen makes the changes in order and asserts what each must make
// visible (step.then), each on a twin after that step.
func checkThen(t *testing.T, steps []step) {
	t.Helper()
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
}

// AgreementUnderChange is TestAgreementUnderChange: events appended through
// the control plane and the clock moved, and after each change both APIs
// must still agree on each of the shard's entities. Each step is a cause the
// twin models (underChangeSteps).
func AgreementUnderChange(t *testing.T) {
	t.Helper()
	t.Parallel()
	checkThrough(t, underChangeSteps(), shardEntities(t))
}

// AgreementAtTheSameClockTime is TestAgreementAtTheSameClockTime: an event
// dated in the future is in neither API until the clock reaches it, and in
// both the second it does (sameClockSteps), for each of the shard's
// entities.
func AgreementAtTheSameClockTime(t *testing.T) {
	t.Helper()
	t.Parallel()
	checkThrough(t, sameClockSteps(), shardEntities(t))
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

// RESTVersionsAgree is TestRESTVersionsAgree: both REST versions render the
// same projection, so every column of each of the shard's entities is the
// same under 2022-11-28 and 2026-03-10, except those the later version
// removes, which it must not have.
func RESTVersionsAgree(t *testing.T) {
	t.Helper()
	t.Parallel()
	en := newEnv(t)
	// 2026-03-10 isn't a version until the simulated clock reaches its
	// release date (docs/domain.md, REST API versions).
	en.advance(70 * 24 * time.Hour)
	c := readCast(en)
	en.memo = newMemo() // the state changes no more (memo.go)
	for _, e := range shardEntities(t) {
		if e.rest == nil {
			continue // no REST side yet (restPending)
		}
		t.Run(e.name, func(t *testing.T) {
			t.Parallel()
			compareVersions(t, en, e, c)
		})
	}
}
