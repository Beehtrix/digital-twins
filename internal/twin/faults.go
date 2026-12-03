package twin

import (
	"context"
	"fmt"

	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog/faultdomain"
	"github.com/jay-aye-see-kay/digital-twins/internal/projection/faultproj"
)

// FaultHits is what a fault rule has done since it came into force.
type FaultHits struct {
	// Matched is how many calls the rule matched, faulted or not.
	Matched int64
	// Fired is how many of them it faulted.
	Fired int64
}

// FaultRule is a rule in force and what it has done.
type FaultRule struct {
	faultproj.Rule
	FaultHits
}

// MatchFault counts a call against the fault rules in force and returns the
// rule that faults it, if any. Only call it inside Exclusive, once per API
// request, before the handler: the counts are in the order the twin
// serialises requests, which is what makes a run replay exactly.
//
// Every rule that matches the call counts it, whether or not it faults it, so
// a rule's window doesn't depend on the other rules. Of the rules whose
// window holds the call, the oldest (lowest ID) fires.
func (t *Twin) MatchFault(ctx context.Context, req faultdomain.Request) (*faultproj.Rule, error) {
	rules, err := t.faults.Rules(ctx)
	if err != nil {
		return nil, fmt.Errorf("match faults: %w", err)
	}
	var fired *faultproj.Rule
	for i := range rules {
		r := &rules[i]
		if !r.Matches(req) {
			continue
		}
		if tr := t.recording(); tr != nil {
			// A matched rule's count is the twin's, not the log's.
			tr.Incomplete(fmt.Sprintf("fault rule %d matched the request", r.ID))
		}
		h := t.hits[r.ID]
		if h == nil {
			h = &FaultHits{}
			t.hits[r.ID] = h
		}
		h.Matched++
		if fired == nil && r.InWindow(h.Matched) {
			h.Fired++
			fired = r
		}
	}
	return fired, nil
}

// Faults lists the fault rules in force, oldest first, with what each has
// done. Scheduled rules aren't listed until the clock reaches them (they are
// in Status's pending count and in Save).
func (t *Twin) Faults(ctx context.Context) ([]FaultRule, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if err := t.healthy(); err != nil {
		return nil, err
	}
	rules, err := t.faults.Rules(ctx)
	if err != nil {
		return nil, fmt.Errorf("list faults: %w", err)
	}
	out := make([]FaultRule, 0, len(rules))
	for _, r := range rules {
		fr := FaultRule{Rule: r}
		if h := t.hits[r.ID]; h != nil {
			fr.FaultHits = *h
		}
		out = append(out, fr)
	}
	return out, nil
}
