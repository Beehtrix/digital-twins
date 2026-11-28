package eventlog

import (
	"fmt"
	"reflect"
	"slices"
	"time"
)

// Log is the ordered record of everything that happened. Create one with New
// or Load.
//
// A Log is not safe for concurrent use: the twin has a single writer. The
// server (card 008) must run Append and every read of the log (and of the
// projection fed by it) from one goroutine, or guard them with its own lock.
// The log has no mutex, so that the rule is the server's to see, not hidden.
type Log struct {
	clock     Clock
	domains   []Domain
	types     map[Type]registration
	events    []Event
	observers []Observer
}

type registration struct {
	domain  Domain
	payload reflect.Type
}

// New returns an empty log that admits the payloads of the given domains. The
// clock may be nil if every event is given its own timestamp (as a seed file
// does). It fails if two payloads claim one type.
func New(clock Clock, domains ...Domain) (*Log, error) {
	l := &Log{clock: clock, domains: domains, types: map[Type]registration{}}
	for _, d := range domains {
		for _, p := range d.Payloads() {
			typ := p.EventType()
			if _, dup := l.types[typ]; dup {
				return nil, fmt.Errorf("%w: %s", ErrDuplicateType, typ)
			}
			l.types[typ] = registration{domain: d, payload: reflect.TypeOf(p)}
		}
	}
	return l, nil
}

// Subscribe registers an observer for every event admitted from now on. To
// catch up on earlier events (after Load, say), read Events or After first.
func (l *Log) Subscribe(o Observer) { l.observers = append(l.observers, o) }

// Append numbers, stamps, validates and records one event, and returns it. It
// is the one append function: if it fails, nothing is recorded, the sequence
// is not used and the clock does not advance.
//
// A draft with its own At is dated by the caller and doesn't touch the clock.
// It must not be earlier than the last event; see docs/event-log.md for how
// events dated in the future are meant to be scheduled (card 006).
func (l *Log) Append(d Draft) (Event, error) {
	at, stamped := d.At, false
	if at.IsZero() {
		if l.clock == nil {
			return Event{}, fmt.Errorf("%w: the draft has no timestamp", ErrNoClock)
		}
		at, stamped = l.clock.Now(), true
	}
	ev := Event{Seq: int64(len(l.events)) + 1, At: at, Actor: d.Actor, Payload: d.Payload}
	if err := l.admit(ev); err != nil {
		return Event{}, err
	}
	if stamped {
		l.clock.Advance()
	}
	return ev, nil
}

// admit is the single validation and recording path, shared by Append and
// Load. ev.Seq must be the next sequence number.
func (l *Log) admit(ev Event) error {
	if want := int64(len(l.events)) + 1; ev.Seq != want {
		return fmt.Errorf("%w: got %d, want %d", ErrSequence, ev.Seq, want)
	}
	if ev.Actor == "" {
		return fmt.Errorf("%w: no actor", ErrInvalid)
	}
	if ev.Payload == nil {
		return fmt.Errorf("%w: no payload", ErrInvalid)
	}
	reg, ok := l.types[ev.Type()]
	if !ok {
		return fmt.Errorf("%w: %s", ErrUnknownType, ev.Type())
	}
	if reflect.TypeOf(ev.Payload) != reg.payload {
		return fmt.Errorf("%w: payload is %T, which is not the registered type for %s", ErrInvalid, ev.Payload, ev.Type())
	}
	if err := checkTimestamp(ev.At); err != nil {
		return err
	}
	if n := len(l.events); n > 0 && ev.At.Before(l.events[n-1].At) {
		return fmt.Errorf("%w: event %d at %s is before event %d at %s",
			ErrTimestamp, ev.Seq, formatTime(ev.At), l.events[n-1].Seq, formatTime(l.events[n-1].At))
	}
	if err := reg.domain.Check(ev); err != nil {
		return fmt.Errorf("event %d (%s): %w", ev.Seq, ev.Type(), err)
	}
	for _, o := range l.observers {
		if err := o.Observe(ev); err != nil {
			return fmt.Errorf("event %d (%s): %w: %w", ev.Seq, ev.Type(), ErrObserver, err)
		}
	}
	l.events = append(l.events, ev)
	reg.domain.Apply(ev)
	return nil
}

// Len is the number of events recorded.
func (l *Log) Len() int { return len(l.events) }

// Events returns a copy of every event, in sequence order.
func (l *Log) Events() []Event { return slices.Clone(l.events) }

// After returns a copy of the events with a sequence number above seq, so a
// consumer that has applied events up to seq can catch up.
func (l *Log) After(seq int64) []Event {
	if seq < 0 {
		seq = 0
	}
	if seq >= int64(len(l.events)) {
		return nil
	}
	return slices.Clone(l.events[seq:])
}

const timeFormat = "2006-01-02T15:04:05Z"

func formatTime(t time.Time) string { return t.UTC().Format(timeFormat) }

// checkTimestamp requires GitHub's precision: whole seconds, in UTC.
func checkTimestamp(t time.Time) error {
	if _, offset := t.Zone(); offset != 0 || t.Nanosecond() != 0 {
		return fmt.Errorf("%w: %s must be whole seconds in UTC", ErrTimestamp, t.Format(time.RFC3339Nano))
	}
	return nil
}
