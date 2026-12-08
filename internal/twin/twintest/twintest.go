// Package twintest has the test helpers for the twin's write handlers (card
// 072): "this write appended exactly these events", and "this refused write
// appended nothing and didn't move the clock" (docs/event-log.md#writes).
package twintest

import (
	"reflect"
	"testing"
	"time"

	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog"
	"github.com/jay-aye-see-kay/digital-twins/internal/twin"
)

// Twin is what the helpers need of a twin: *twin.Twin.
type Twin interface {
	Status() twin.Status
	EventsAfter(seq int64) []eventlog.Event
}

// Appended runs write and returns the events it appended, in order.
func Appended(tb testing.TB, tw Twin, write func()) []eventlog.Event {
	tb.Helper()
	before := tw.Status().Seq
	write()
	return tw.EventsAfter(before)
}

// Want is an event a write must append: its actor and payload. Its time is
// the clock's now, which WantAppended checks separately.
type Want struct {
	Actor   string
	Payload eventlog.Payload
}

// WantAppended runs write and fails unless it appended exactly want, in
// order, each stamped with the clock's now as it was when the write began.
// It returns the events, for a test that goes on to read what they made.
func WantAppended(tb testing.TB, tw Twin, write func(), want ...Want) []eventlog.Event {
	tb.Helper()
	now := tw.Status().Clock.Now
	got := Appended(tb, tw, write)
	if len(got) != len(want) {
		tb.Fatalf("the write appended %d events, want %d: %v", len(got), len(want), describe(got))
	}
	for i, ev := range got {
		if ev.Actor != want[i].Actor || !reflect.DeepEqual(ev.Payload, want[i].Payload) {
			tb.Errorf("event %d: %s by %q %+v, want %s by %q %+v", i+1, ev.Type(), ev.Actor, ev.Payload,
				want[i].Payload.EventType(), want[i].Actor, want[i].Payload)
		}
		if !ev.At.Equal(now) {
			tb.Errorf("event %d (%s) is stamped %s, want the clock's now %s", i+1, ev.Type(), ev.At.Format(time.RFC3339), now.Format(time.RFC3339))
		}
	}
	return got
}

// WantNothingAppended runs write and fails if it appended an event or moved
// the clock: what a refused write must do.
func WantNothingAppended(tb testing.TB, tw Twin, write func()) {
	tb.Helper()
	before := tw.Status().Clock.Now
	if got := Appended(tb, tw, write); len(got) > 0 {
		tb.Errorf("a refused write appended %v", describe(got))
	}
	if after := tw.Status().Clock.Now; !after.Equal(before) {
		tb.Errorf("a refused write moved the clock from %s to %s", before.Format(time.RFC3339), after.Format(time.RFC3339))
	}
}

func describe(evs []eventlog.Event) []string {
	out := make([]string, len(evs))
	for i, ev := range evs {
		out[i] = string(ev.Type()) + " by " + ev.Actor
	}
	return out
}
