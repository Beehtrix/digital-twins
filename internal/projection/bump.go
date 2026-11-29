package projection

// Status says how well a rule the projection implements is established: the
// terms of docs/domain.md "How to read this", plus captured.
type Status string

// The statuses a rule can have.
const (
	// Known: a recording settled it.
	Known Status = "known"
	// Captured: one capture run against the test org showed it
	// (docs/raw-captures.md); stronger than observed, not yet known.
	Captured Status = "captured"
	// Observed: seen by hand against real GitHub, not yet a recording.
	Observed Status = "observed"
	// Believed: from the spec and docs, or inferred.
	Believed Status = "believed"
)

// BumpRule describes, for one event type, the updatedAt rule a module
// implements (card 013): what the event bumps, in words, how well that is
// established and where the rule comes from. Each module keeps a table of
// these with one entry per event type it owns, beside the code that does the
// bumping, so the rule is in one place and a new event type can't forget it.
type BumpRule struct {
	// Bumps says what the event bumps, in words: "nothing" for none.
	Bumps string
	// Delayed says GitHub makes the bump readable only some seconds later
	// (docs/domain-pull-requests.md "updatedAt"). The twin bumps at once
	// either way until the delayed-bumps toggle exists.
	Delayed bool
	Status  Status
	// Source is the doc row the rule implements, or why it bumps nothing.
	Source string
}
