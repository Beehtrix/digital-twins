package agreement

import (
	"testing"
)

// The writes tests (docs/api-agreement.md#writes): one file per domain,
// writes_<domain>_test.go, each making the domain's writes through the API
// (not the control plane, as the rest of the suite changes the world) and
// reading back what they did through both APIs with the entities' own
// comparisons (entityAgrees). Every write the twin implements must be sent
// by one of them (everyWriteSent, main_test.go), which is what exempts it
// from the coverage lists.

// entityAgrees runs entity e's comparison of subject, REST against GraphQL
// with the entity's columns and declared differences, as each viewer (""
// is anonymous): the comparison the suite makes of a seeded world, made of
// the world a write left. A writes test checks with it, rather than listing
// field pairs of its own. The client is new, because a client keeps what it
// learnt of each viewer's access, which the write changed. The entity's
// first variant is compared, at the largest page size.
func entityAgrees(t *testing.T, en *env, e entity, subject string, logins ...string) {
	t.Helper()
	cl := en.client(t, "", 100)
	rep := outcomeReport{fired: map[int]int{}, restKeys: map[string]bool{}}
	vr := variant{}
	if len(e.variants) > 0 {
		vr = e.variants[0]
	}
	c := readCast(en)
	for _, login := range logins {
		e.compareOne(t, cl, c, viewerNamed(login), subject, vr, &rep)
	}
}
