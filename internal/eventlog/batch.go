package eventlog

import (
	"fmt"
	"slices"
)

// AppendBatch appends the drafts in order, all or nothing. It rehearses the
// whole batch first, on a scratch log with fresh domains, a copy of the
// clock, and the recorded events and schedule replayed into it, doing exactly
// what the real appends will do (stamping, releasing due events, scheduling
// and its dry run). If any draft fails there, nothing is appended and the
// result is the failing draft's index and its error; the log, clock and
// observers are untouched. Otherwise the drafts are appended for real and the
// events returned.
//
// The rehearsal can only disagree with the real run if an observer fails
// (that breaks the log, as for any Append) or a wall clock ticks over between
// the two, which can only move an event's time forward.
//
// It needs a clock that is a Cloner (or no clock): ErrBatchClock otherwise,
// with index -1.
func (l *Log) AppendBatch(drafts []Draft) ([]Event, int, error) {
	if err := l.broken(); err != nil {
		return nil, -1, err
	}
	if i, err := l.rehearse(drafts); err != nil {
		return nil, i, err
	}
	events := make([]Event, 0, len(drafts))
	for i, d := range drafts {
		ev, err := l.Append(d)
		if err != nil {
			return events, i, fmt.Errorf("batch passed its rehearsal but draft %d failed: %w", i, err)
		}
		events = append(events, ev)
	}
	return events, -1, nil
}

func (l *Log) rehearse(drafts []Draft) (int, error) {
	var clock Clock
	if l.clock != nil {
		c, ok := l.clock.(Cloner)
		if !ok {
			return -1, ErrBatchClock
		}
		clock = c.CloneClock()
	}
	scratch, err := New(clock, l.build)
	if err != nil {
		return -1, err
	}
	for _, ev := range l.events {
		if err := scratch.admit(ev); err != nil {
			return -1, fmt.Errorf("replay recorded events: %w", err)
		}
	}
	scratch.scheduled = slices.Clone(l.scheduled)
	for i, d := range drafts {
		if _, err := scratch.Append(d); err != nil {
			return i, err
		}
	}
	return -1, nil
}
