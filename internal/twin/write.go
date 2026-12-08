package twin

import (
	"fmt"

	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog"
)

// Writer is the one append function as an API write handler reaches it
// (docs/event-log.md#writes, card 072). It is the twin's own way in for a
// command handler, as Clock, Limits and Draws are for what a handler reads:
// the server hands Twin.Writer to the REST and GraphQL handlers, and they
// never touch the log or SQLite.
//
// Only use it inside Exclusive (an API request): the caller holds the twin.
type Writer struct{ t *Twin }

// Writer is the API's append function (Writer).
func (t *Twin) Writer() Writer { return Writer{t: t} }

// Append appends one event caused by actor, stamped with the clock's now
// (a step clock then steps), through eventlog.Log.Append, so the domains
// check it exactly as they check a seeded event and the projection has
// applied it when Append returns: the handler answers from a read after it.
//
// A refused event is returned as the log's error (eventlog.ErrInvalid,
// ErrReference, ErrExists, ErrNotAllowed, wrapped), and nothing is appended
// or moved. A broken log is ErrBroken, which the server answers with a 500.
//
// A request that writes can't be verified by its read trace (card 060): its
// answer depends on the state before it and changes the state after, so the
// trace is marked incomplete.
func (w Writer) Append(actor string, p eventlog.Payload) (eventlog.Event, error) {
	if tr := w.t.recording(); tr != nil {
		tr.Incomplete("the request wrote an event")
	}
	ev, err := w.t.log.Append(eventlog.Draft{Actor: actor, Payload: p})
	if err != nil {
		return eventlog.Event{}, fmt.Errorf("append %s: %w", p.EventType(), w.t.failure(err))
	}
	return ev, nil
}

// EventsAfter returns the recorded events with a sequence number above seq,
// for a test that asks what a write appended (twintest).
func (t *Twin) EventsAfter(seq int64) []eventlog.Event {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.log.After(seq)
}
