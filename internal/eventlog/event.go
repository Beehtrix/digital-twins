package eventlog

import (
	"errors"
	"time"
)

// Sentinel errors. Domains wrap these with %w so callers can tell the class of
// failure with errors.Is.
var (
	// ErrInvalid means the event is malformed: a missing or badly formed field.
	ErrInvalid = errors.New("invalid event")
	// ErrReference means the event refers to something the log doesn't contain
	// yet (an unknown user, repository or organisation, including the actor).
	ErrReference = errors.New("unknown reference")
	// ErrExists means the event would create something that already exists.
	ErrExists = errors.New("already exists")
	// ErrNotAllowed means the actor may not cause this, or GitHub forbids it.
	ErrNotAllowed = errors.New("not allowed")
	// ErrUnknownType means the event's type is registered by no domain.
	ErrUnknownType = errors.New("unknown event type")
	// ErrSequence means a loaded event's sequence number is not the next one.
	ErrSequence = errors.New("sequence out of order")
	// ErrTimestamp means a timestamp is not whole-second UTC, or would go
	// backwards as the sequence rises.
	ErrTimestamp = errors.New("invalid timestamp")
	// ErrNoClock means an event needed stamping and the log has no clock.
	ErrNoClock = errors.New("no clock")
	// ErrObserver means an observer refused an otherwise valid event.
	ErrObserver = errors.New("observer failed")
	// ErrDuplicateType means two payloads claim the same event type.
	ErrDuplicateType = errors.New("duplicate event type")
)

// Type names an event type, in snake_case, as it appears in the JSONL.
type Type string

// Payload is the cause-specific content of an event. Implementations are
// plain structs (used by value) that marshal to JSON, hold only causes, and
// never hold the sequence, the timestamp or the actor, which the envelope owns.
type Payload interface {
	EventType() Type
}

// Event is the envelope around one cause.
type Event struct {
	// Seq is the sequence number, assigned by the log. It starts at 1 and rises
	// by one for every event. Database IDs derive from it (internal/ids).
	Seq int64
	// At is the event's time: whole seconds, UTC. Timestamps may repeat but
	// never decrease as Seq rises. It may be in the future of the clock's now;
	// visibility is the projection's concern.
	At time.Time
	// Actor is the login of who caused the event: a user, an App's bot
	// ("slug[bot]"), or the harness for causes that are GitHub's own.
	Actor string
	// Payload is the cause. Its EventType is the event's type.
	Payload Payload
}

// Type is the event's type.
func (e Event) Type() Type { return e.Payload.EventType() }

// Draft is an event before the log has numbered and stamped it.
type Draft struct {
	// Actor is required.
	Actor string
	// At is optional: the zero time asks the log to stamp the event from its
	// clock. A seed file or a builder sets it to give the event a fixed date.
	At time.Time
	// Payload is required, and its type must be registered.
	Payload Payload
}

// Clock supplies event timestamps. Card 006 builds the real clocks.
//
// Timestamps are whole seconds in UTC. The log only advances the clock after
// an append succeeds, so a rejected event never moves a stepping clock.
type Clock interface {
	// Now is the timestamp for the next event, in whole seconds and UTC. It
	// must not change the clock, and never returns a time earlier than before.
	Now() time.Time
	// Advance moves the clock on by its step after an event stamped from Now
	// was recorded: a fixed-step clock moves, a manual or wall clock does not.
	Advance()
}

// Observer sees every admitted event, once, in sequence order. The projection
// (card 007) is an observer, so the log and the projection can't diverge.
type Observer interface {
	// Observe applies ev to the observer's state. It is called after the event
	// passed validation and before the log records it. If it returns an error
	// the event is rejected and not recorded, so an observer should leave its
	// state unchanged on error (a projection applies in a transaction).
	Observe(ev Event) error
}

// Domain is one GitHub domain's contribution to the log: the payloads it owns
// and the rules for admitting them.
type Domain interface {
	// Payloads returns one zero value of each payload type the domain owns.
	// They are used to decode JSONL, so they must be struct values.
	Payloads() []Payload
	// Check validates ev against the events applied so far. It must not change
	// any state. Errors wrap ErrInvalid, ErrReference, ErrExists or
	// ErrNotAllowed.
	Check(ev Event) error
	// Apply records an event that passed Check. It cannot fail.
	Apply(ev Event)
}
