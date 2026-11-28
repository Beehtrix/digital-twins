package eventlog

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"reflect"
	"slices"
	"time"
)

// ErrDecode is wrapped by every error from reading a JSONL event.
var ErrDecode = errors.New("cannot decode event")

// wire is the JSONL shape of an event, one per line:
//
//	{"seq":1,"at":"2026-01-01T00:00:00Z","actor":"alice","type":"user_created","payload":{...}}
type wire struct {
	Seq     int64           `json:"seq"`
	At      string          `json:"at"`
	Actor   string          `json:"actor"`
	Type    Type            `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

// Save writes every event as JSONL, one event per line: the recorded events,
// then the scheduled ones with seq 0. The output is deterministic: the same
// log always gives the same bytes.
func (l *Log) Save(w io.Writer) error {
	for _, ev := range slices.Concat(l.events, l.scheduled) {
		line, err := encodeEvent(ev)
		if err != nil {
			return err
		}
		if _, err := w.Write(append(line, '\n')); err != nil {
			return fmt.Errorf("write event %d: %w", ev.Seq, err)
		}
	}
	return nil
}

// Load builds a log from JSONL events, admitting each through the same
// validation as Append, so a bad reference, a gap in the sequence, a
// decreasing timestamp or an unknown field fails loudly with the line number.
// Events keep the sequence number and timestamp in the file, which must start
// at 1 and never go back in time.
//
// An event dated after the clock's now (read once, at the start) is scheduled,
// not admitted; see Log.Release. It has no sequence number until then, so its
// "seq" must be 0, and so must every line after it be dated no earlier. Save
// writes pending events this way, so a log round trips. Without a clock
// nothing is scheduled. The domains must be fresh (unused). On error no log is returned, so a
// half-loaded log can't be used; the domains are spent too.
//
// The returned log has no observers; subscribe, then feed them Events.
func Load(r io.Reader, clock Clock, domains ...Domain) (*Log, error) {
	l, err := New(clock, domains...)
	if err != nil {
		return nil, err
	}
	now, hasClock := l.now()
	br := bufio.NewReader(r)
	for line := 1; ; line++ {
		raw, err := br.ReadBytes('\n')
		atEOF := errors.Is(err, io.EOF)
		if err != nil && !atEOF {
			return nil, fmt.Errorf("read line %d: %w", line, err)
		}
		if len(raw) == 0 {
			return l, nil // a clean end: the last line had its newline
		}
		ev, derr := l.decode(raw)
		if derr != nil {
			return nil, fmt.Errorf("line %d: %w", line, derr)
		}
		if aerr := l.admitOrSchedule(ev, now, hasClock); aerr != nil {
			return nil, fmt.Errorf("line %d: %w", line, aerr)
		}
		if atEOF {
			return l, nil // the last line had no newline
		}
	}
}

// admitOrSchedule is Load's path for one decoded event. Timestamps must not go
// back across the whole file, scheduled lines included.
func (l *Log) admitOrSchedule(ev Event, now time.Time, hasClock bool) error {
	if n := len(l.scheduled); n > 0 && ev.At.Before(l.scheduled[n-1].At) {
		return fmt.Errorf("%w: event at %s is before the scheduled event at %s",
			ErrTimestamp, formatTime(ev.At), formatTime(l.scheduled[n-1].At))
	}
	if !hasClock || !ev.At.After(now) {
		return l.admit(ev)
	}
	if ev.Seq != 0 {
		return fmt.Errorf("%w: event %d at %s is after the clock's now (%s), so it is scheduled and needs seq 0",
			ErrSequence, ev.Seq, formatTime(ev.At), formatTime(now))
	}
	if err := l.precheck(ev); err != nil {
		return err
	}
	if n := len(l.events); n > 0 && ev.At.Before(l.events[n-1].At) {
		return fmt.Errorf("%w: event at %s is before event %d at %s",
			ErrTimestamp, formatTime(ev.At), l.events[n-1].Seq, formatTime(l.events[n-1].At))
	}
	l.schedule(ev)
	return nil
}

func encodeEvent(ev Event) ([]byte, error) {
	if ev.Payload == nil {
		return nil, fmt.Errorf("%w: event %d has no payload", ErrInvalid, ev.Seq)
	}
	payload, err := json.Marshal(ev.Payload)
	if err != nil {
		return nil, fmt.Errorf("encode payload of event %d: %w", ev.Seq, err)
	}
	line, err := json.Marshal(wire{Seq: ev.Seq, At: formatTime(ev.At), Actor: ev.Actor, Type: ev.Type(), Payload: payload})
	if err != nil {
		return nil, fmt.Errorf("encode event %d: %w", ev.Seq, err)
	}
	return line, nil
}

func (l *Log) decode(line []byte) (Event, error) {
	var w wire
	if err := strictUnmarshal(line, &w); err != nil {
		return Event{}, fmt.Errorf("%w: %w", ErrDecode, err)
	}
	reg, ok := l.types[w.Type]
	if !ok {
		return Event{}, fmt.Errorf("%w: %q", ErrUnknownType, w.Type)
	}
	if len(w.Payload) == 0 || string(w.Payload) == "null" {
		return Event{}, fmt.Errorf("%w: no payload", ErrDecode)
	}
	at, err := time.Parse(timeFormat, w.At)
	if err != nil {
		return Event{}, fmt.Errorf("%w: %w: %q", ErrTimestamp, err, w.At)
	}
	ptr := reflect.New(reg.payload)
	if err := strictUnmarshal(w.Payload, ptr.Interface()); err != nil {
		return Event{}, fmt.Errorf("%w: payload of %s: %w", ErrDecode, w.Type, err)
	}
	payload, ok := reflect.TypeAssert[Payload](ptr.Elem())
	if !ok {
		return Event{}, fmt.Errorf("%w: %s is not a payload", ErrInvalid, reg.payload)
	}
	return Event{Seq: w.Seq, At: at, Actor: w.Actor, Payload: payload}, nil
}

// strictUnmarshal rejects unknown fields and trailing data, so a misspelt
// field in a fixture fails instead of silently becoming a default.
func strictUnmarshal(data []byte, v any) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return fmt.Errorf("decode: %w", err)
	}
	if dec.More() {
		return fmt.Errorf("%w: trailing data", ErrDecode)
	}
	return nil
}
