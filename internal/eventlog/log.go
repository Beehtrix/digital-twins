package eventlog

import (
	"errors"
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
	scheduled []Event // future-dated, Seq 0, in release order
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
// If that time is later than the clock's now, the event is scheduled instead
// of recorded: it is checked for form only, returned with Seq 0 (see
// Event.Scheduled), and sequenced and fully validated when the clock reaches
// it (see Release). Without a clock nothing can be in the future, so every
// event is recorded at once.
//
// Events already due are released first, so a live write never overtakes a
// scheduled event that the clock has passed. If one of them fails, Append
// returns that error (wrapping ErrScheduled) and records nothing: the failed
// events are gone from the schedule, so the caller may retry.
func (l *Log) Append(d Draft) (Event, error) {
	now, hasClock := l.now()
	at, stamped := d.At, false
	if at.IsZero() {
		if !hasClock {
			return Event{}, fmt.Errorf("%w: the draft has no timestamp", ErrNoClock)
		}
		at, stamped = now, true
	}
	ev := Event{At: at, Actor: d.Actor, Payload: d.Payload}
	if err := l.precheck(ev); err != nil {
		return Event{}, err
	}
	if hasClock {
		if err := l.release(now); err != nil {
			return Event{}, err
		}
	}
	if hasClock && at.After(now) {
		l.schedule(ev)
		return ev, nil
	}
	ev.Seq = int64(len(l.events)) + 1
	if err := l.admit(ev); err != nil {
		return Event{}, err
	}
	if stamped {
		l.clock.Advance()
	}
	return ev, nil
}

// Release admits every scheduled event the clock has reached, in time order
// (ties in the order they were scheduled), giving each the next sequence
// number. Call it after moving the clock and before reading, so that what is
// read is what is visible at now. Append calls it too. A wall clock moves
// without anyone telling the log, so a server using one releases before each
// read.
//
// An event that was valid when scheduled can be invalid by the time it is due
// (its repository was archived, say). It is then dropped from the schedule
// and reported with ErrScheduled; the other due events are still released and
// every failure is returned together.
func (l *Log) Release() error {
	now, ok := l.now()
	if !ok {
		return nil
	}
	return l.release(now)
}

// Visible releases what is due and returns every event visible at the clock's
// now, in sequence order. Without a clock, every event is visible.
func (l *Log) Visible() ([]Event, error) {
	if err := l.Release(); err != nil {
		return nil, err
	}
	return l.Events(), nil
}

// Pending returns a copy of the scheduled events (Seq 0) in the order they
// will be released.
func (l *Log) Pending() []Event { return slices.Clone(l.scheduled) }

// NextDue is when the next scheduled event is due, so a harness can advance
// the clock to it. The second result is false if nothing is scheduled.
func (l *Log) NextDue() (time.Time, bool) {
	if len(l.scheduled) == 0 {
		return time.Time{}, false
	}
	return l.scheduled[0].At, true
}

// now reads the clock once, so one operation sees one instant even if a wall
// clock ticks over.
func (l *Log) now() (time.Time, bool) {
	if l.clock == nil {
		return time.Time{}, false
	}
	return l.clock.Now(), true
}

func (l *Log) schedule(ev Event) {
	i := slices.IndexFunc(l.scheduled, func(s Event) bool { return s.At.After(ev.At) })
	if i < 0 {
		i = len(l.scheduled)
	}
	l.scheduled = slices.Insert(l.scheduled, i, ev)
}

func (l *Log) release(now time.Time) error {
	n := 0
	for n < len(l.scheduled) && !l.scheduled[n].At.After(now) {
		n++
	}
	if n == 0 {
		return nil
	}
	due := l.scheduled[:n]
	l.scheduled = slices.Clone(l.scheduled[n:])
	var errs []error
	for _, ev := range due {
		ev.Seq = int64(len(l.events)) + 1
		if err := l.admit(ev); err != nil {
			errs = append(errs, fmt.Errorf("%w: %w", ErrScheduled, err))
		}
	}
	return errors.Join(errs...)
}

// precheck is the part of validation that needs no log state: the form of the
// envelope. A scheduled event gets only this until it is due.
func (l *Log) precheck(ev Event) error {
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
	return checkTimestamp(ev.At)
}

// admit is the single validation and recording path, shared by Append, Release
// and Load. ev.Seq must be the next sequence number.
func (l *Log) admit(ev Event) error {
	if want := int64(len(l.events)) + 1; ev.Seq != want {
		return fmt.Errorf("%w: got %d, want %d", ErrSequence, ev.Seq, want)
	}
	if err := l.precheck(ev); err != nil {
		return err
	}
	reg := l.types[ev.Type()]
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

// Len is the number of events recorded (not counting scheduled ones).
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
