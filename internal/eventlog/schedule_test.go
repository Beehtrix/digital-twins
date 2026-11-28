package eventlog_test

import (
	"bytes"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jay-aye-see-kay/digital-twins/internal/clock"
	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog"
)

// The real clock satisfies the log's Clock.
var _ eventlog.Clock = (*clock.Clock)(nil)

func manualLog(t *testing.T) (*eventlog.Log, *clock.Clock, *noteDomain) {
	t.Helper()
	c, err := clock.NewManual(start())
	if err != nil {
		t.Fatal(err)
	}
	d := &noteDomain{}
	l, err := eventlog.New(c, d, otherDomain{})
	if err != nil {
		t.Fatal(err)
	}
	return l, c, d
}

func mustAt(t *testing.T, l *eventlog.Log, when time.Time, text string) eventlog.Event {
	t.Helper()
	ev, err := l.Append(eventlog.Draft{Actor: "alice", At: when, Payload: note{Text: text}})
	if err != nil {
		t.Fatal(err)
	}
	return ev
}

func texts(evs []eventlog.Event) []string {
	out := make([]string, 0, len(evs))
	for _, ev := range evs {
		out = append(out, ev.Payload.(note).Text) //nolint:forcetypeassert // the test only appends notes
	}
	return out
}

func TestEachClockModeStampsThroughTheLog(t *testing.T) {
	t.Parallel()

	manual, err := clock.NewManual(start())
	if err != nil {
		t.Fatal(err)
	}
	step, err := clock.NewStep(start(), clock.DefaultStep)
	if err != nil {
		t.Fatal(err)
	}
	zero, err := clock.NewStep(start(), 0)
	if err != nil {
		t.Fatal(err)
	}
	wall := clock.NewWallFrom(func() time.Time { return start().Add(7 * time.Second) })
	for _, tt := range []struct {
		name  string
		clock *clock.Clock
		want  []time.Time
	}{
		{"manual", manual, []time.Time{start(), start()}},
		{"step", step, []time.Time{start(), start().Add(time.Second)}},
		{"step 0 ties", zero, []time.Time{start(), start()}},
		{"wall", wall, []time.Time{start().Add(7 * time.Second), start().Add(7 * time.Second)}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			l, err := eventlog.New(tt.clock, &noteDomain{})
			if err != nil {
				t.Fatal(err)
			}
			a, b := appendNote(t, l, "a"), appendNote(t, l, "b")
			if !a.At.Equal(tt.want[0]) || !b.At.Equal(tt.want[1]) {
				t.Errorf("stamped %s and %s, want %v", a.At, b.At, tt.want)
			}
			if a.Seq != 1 || b.Seq != 2 {
				t.Errorf("sequence %d and %d, want 1 and 2", a.Seq, b.Seq)
			}
		})
	}
}

func TestFutureEventsAreScheduledUntilTheClockReachesThem(t *testing.T) {
	t.Parallel()

	l, c, d := manualLog(t)
	obs := &countObserver{}
	l.Subscribe(obs)

	soon := start().Add(time.Hour)
	sched := mustAt(t, l, soon, "soon")
	if !sched.Scheduled() || sched.Seq != 0 {
		t.Fatalf("a future event came back as %+v, want Seq 0", sched)
	}
	if l.Len() != 0 || len(d.applied) != 0 || len(obs.seen) != 0 {
		t.Fatalf("a scheduled event was recorded, applied or observed early")
	}
	if due, ok := l.NextDue(); !ok || !due.Equal(soon) {
		t.Errorf("NextDue = %s, %v; want %s", due, ok, soon)
	}
	if vis, err := l.Visible(); err != nil || len(vis) != 0 {
		t.Fatalf("Visible before the time = %v, %v; want nothing", vis, err)
	}

	// A live write goes in first, taking the next sequence number.
	live := appendNote(t, l, "live")
	if live.Seq != 1 || !live.At.Equal(start()) {
		t.Fatalf("live event = seq %d at %s, want 1 at the start", live.Seq, live.At)
	}

	if err := c.AdvanceBy(time.Hour - time.Second); err != nil {
		t.Fatal(err)
	}
	if vis, err := l.Visible(); err != nil || len(vis) != 1 {
		t.Fatalf("Visible one second early = %v, %v; want only the live event", vis, err)
	}
	if err := c.AdvanceBy(time.Second); err != nil {
		t.Fatal(err)
	}
	vis, err := l.Visible()
	if err != nil {
		t.Fatal(err)
	}
	if got := texts(vis); !slices.Equal(got, []string{"live", "soon"}) {
		t.Fatalf("Visible at the time = %v", got)
	}
	if vis[1].Seq != 2 || !vis[1].At.Equal(soon) {
		t.Errorf("scheduled event = seq %d at %s, want 2 at %s", vis[1].Seq, vis[1].At, soon)
	}
	if len(obs.seen) != 2 || len(l.Pending()) != 0 {
		t.Errorf("observed %v, pending %d; want 2 observed and nothing pending", obs.seen, len(l.Pending()))
	}
	if _, ok := l.NextDue(); ok {
		t.Error("NextDue is set with nothing scheduled")
	}
	if err := l.Release(); err != nil || l.Len() != 2 {
		t.Errorf("a second Release changed things: %v, %d events", err, l.Len())
	}
}

func TestScheduledEventsReleaseInTimeOrderThenScheduleOrder(t *testing.T) {
	t.Parallel()

	l, c, _ := manualLog(t)
	h := func(n int) time.Time { return start().Add(time.Duration(n) * time.Hour) }
	mustAt(t, l, h(2), "two-a")
	mustAt(t, l, h(1), "one")
	mustAt(t, l, h(2), "two-b")
	mustAt(t, l, h(3), "three")
	if got := texts(l.Pending()); !slices.Equal(got, []string{"one", "two-a", "two-b", "three"}) {
		t.Fatalf("Pending = %v", got)
	}
	if err := c.Set(h(2)); err != nil {
		t.Fatal(err)
	}
	if err := l.Release(); err != nil {
		t.Fatal(err)
	}
	evs := l.Events()
	if got := texts(evs); !slices.Equal(got, []string{"one", "two-a", "two-b"}) {
		t.Fatalf("released %v", got)
	}
	for i, ev := range evs {
		if ev.Seq != int64(i)+1 {
			t.Errorf("event %d has seq %d", i, ev.Seq)
		}
		if i > 0 && ev.At.Before(evs[i-1].At) {
			t.Errorf("timestamps decreased at %d", i)
		}
	}
}

func TestLiveAppendNeverOvertakesADueScheduledEvent(t *testing.T) {
	t.Parallel()

	l, c, _ := manualLog(t)
	mustAt(t, l, start().Add(time.Minute), "scheduled")
	if err := c.AdvanceBy(time.Minute); err != nil {
		t.Fatal(err)
	}
	// Nobody called Release: the append does it, so the order stays right.
	live := appendNote(t, l, "live")
	if got := texts(l.Events()); !slices.Equal(got, []string{"scheduled", "live"}) {
		t.Fatalf("order = %v, want the scheduled event first", got)
	}
	if live.Seq != 2 || !live.At.Equal(start().Add(time.Minute)) {
		t.Errorf("live event = seq %d at %s", live.Seq, live.At)
	}
	// Same-second tie: both at the same second, in sequence order.
	if !l.Events()[0].At.Equal(live.At) {
		t.Error("want a same-second tie")
	}
}

func TestADraftAtNowIsRecordedNotScheduled(t *testing.T) {
	t.Parallel()

	l, _, _ := manualLog(t)
	if ev := mustAt(t, l, start(), "now"); ev.Scheduled() {
		t.Fatal("an event at now was scheduled")
	}
}

func TestWithoutAClockNothingIsScheduled(t *testing.T) {
	t.Parallel()

	l, err := eventlog.New(nil, &noteDomain{})
	if err != nil {
		t.Fatal(err)
	}
	if ev := mustAt(t, l, start().Add(time.Hour), "later"); ev.Scheduled() || l.Len() != 1 {
		t.Fatal("an event was scheduled with no clock to schedule it by")
	}
	if err := l.Release(); err != nil {
		t.Fatal(err)
	}
	if vis, err := l.Visible(); err != nil || len(vis) != 1 {
		t.Fatalf("Visible = %v, %v", vis, err)
	}
}

func TestSchedulingChecksTheFormOfTheDraftNow(t *testing.T) {
	t.Parallel()

	l, _, _ := manualLog(t)
	later := start().Add(time.Hour)
	for name, d := range map[string]eventlog.Draft{
		"no actor":     {At: later, Payload: note{}},
		"no payload":   {Actor: "alice", At: later},
		"sub-second":   {Actor: "alice", At: later.Add(time.Millisecond), Payload: note{}},
		"wrong domain": {Actor: "alice", At: later, Payload: clash{}},
	} {
		if _, err := l.Append(d); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
	if len(l.Pending()) != 0 {
		t.Fatalf("a malformed draft was scheduled")
	}
}

func TestAScheduledEventThatBecomesInvalidIsDroppedAndReported(t *testing.T) {
	t.Parallel()

	l, c, d := manualLog(t)
	// The domain only checks "banned" when the event is admitted, which for a
	// scheduled event is when it is due.
	mustAt(t, l, start().Add(time.Hour), "banned")
	mustAt(t, l, start().Add(time.Hour), "fine")
	if err := c.AdvanceBy(time.Hour); err != nil {
		t.Fatal(err)
	}
	err := l.Release()
	if !errors.Is(err, eventlog.ErrScheduled) || !errors.Is(err, errBanned) {
		t.Fatalf("error = %v, want ErrScheduled wrapping errBanned", err)
	}
	if got := d.applied; !slices.Equal(got, []string{"fine"}) {
		t.Errorf("applied %v, want the valid event to be released anyway", got)
	}
	if got := l.Events(); len(got) != 1 || got[0].Seq != 1 {
		t.Errorf("events = %v, want the surviving one numbered 1 (no gap)", got)
	}
	if len(l.Pending()) != 0 {
		t.Error("the failed event stayed in the schedule")
	}
	// So a retry works, and Append reports the same failure the same way.
	mustAt(t, l, start().Add(2*time.Hour), "banned")
	if err := c.AdvanceBy(time.Hour); err != nil {
		t.Fatal(err)
	}
	if _, err := l.Append(eventlog.Draft{Actor: "alice", Payload: note{Text: "live"}}); !errors.Is(err, eventlog.ErrScheduled) {
		t.Fatalf("Append error = %v, want ErrScheduled", err)
	}
	if _, err := l.Append(eventlog.Draft{Actor: "alice", Payload: note{Text: "live"}}); err != nil {
		t.Fatalf("retry: %v", err)
	}
}

func TestAMalformedLiveDraftDoesNotReleaseAnything(t *testing.T) {
	t.Parallel()

	l, c, _ := manualLog(t)
	mustAt(t, l, start().Add(time.Hour), "later")
	if err := c.AdvanceBy(time.Hour); err != nil {
		t.Fatal(err)
	}
	if _, err := l.Append(eventlog.Draft{Payload: note{}}); !errors.Is(err, eventlog.ErrInvalid) {
		t.Fatalf("error = %v, want ErrInvalid", err)
	}
	if l.Len() != 0 || len(l.Pending()) != 1 {
		t.Errorf("a refused append changed the log: %d events, %d pending", l.Len(), len(l.Pending()))
	}
}

func TestWallClockReleasesAsTimePasses(t *testing.T) {
	t.Parallel()

	now := start()
	c := clock.NewWallFrom(func() time.Time { return now })
	l, err := eventlog.New(c, &noteDomain{})
	if err != nil {
		t.Fatal(err)
	}
	mustAt(t, l, start().Add(30*time.Second), "later")
	if vis, _ := l.Visible(); len(vis) != 0 {
		t.Fatal("visible too early")
	}
	now = now.Add(31 * time.Second)
	if vis, err := l.Visible(); err != nil || len(vis) != 1 {
		t.Fatalf("Visible = %v, %v; want the event once real time passed", vis, err)
	}
}

func TestLoadSchedulesFutureEventsAndSaveKeepsThem(t *testing.T) {
	t.Parallel()

	const seed = `{"seq":1,"at":"2026-01-02T03:04:05Z","actor":"alice","type":"note","payload":{"text":"past"}}
{"seq":2,"at":"2026-01-02T03:04:06Z","actor":"alice","type":"note","payload":{"text":"now"}}
{"seq":0,"at":"2026-01-02T04:04:05Z","actor":"alice","type":"note","payload":{"text":"hour"}}
{"seq":0,"at":"2026-01-03T03:04:05Z","actor":"alice","type":"note","payload":{"text":"day"}}
`
	c, err := clock.NewManual(start().Add(time.Second))
	if err != nil {
		t.Fatal(err)
	}
	d := &noteDomain{}
	l, err := eventlog.Load(strings.NewReader(seed), c, d)
	if err != nil {
		t.Fatal(err)
	}
	if got := texts(l.Events()); !slices.Equal(got, []string{"past", "now"}) {
		t.Fatalf("recorded %v", got)
	}
	if got := texts(l.Pending()); !slices.Equal(got, []string{"hour", "day"}) {
		t.Fatalf("pending %v", got)
	}
	if !slices.Equal(d.applied, []string{"past", "now"}) {
		t.Errorf("applied %v: scheduled events must not be applied", d.applied)
	}

	var saved bytes.Buffer
	if err := l.Save(&saved); err != nil {
		t.Fatal(err)
	}
	if saved.String() != seed {
		t.Errorf("Save did not reproduce the seed:\n%s", saved.String())
	}

	// The seed's future events appear as the clock reaches them.
	if err := c.Set(start().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	vis, err := l.Visible()
	if err != nil {
		t.Fatal(err)
	}
	if got := texts(vis); !slices.Equal(got, []string{"past", "now", "hour"}) || vis[2].Seq != 3 {
		t.Errorf("visible %v (last seq %d)", got, vis[2].Seq)
	}
}

func TestLoadRefusesBadScheduledLines(t *testing.T) {
	t.Parallel()

	line := func(seq, at string) string {
		return `{"seq":` + seq + `,"at":"` + at + `","actor":"alice","type":"note","payload":{"text":"x"}}` + "\n"
	}
	now, later := "2026-01-02T03:04:05Z", "2026-01-02T04:04:05Z"
	tests := []struct {
		name, input string
		want        error
	}{
		{"a future event with a sequence number", line("1", later), eventlog.ErrSequence},
		{"a recorded event after a scheduled one", line("0", later) + line("1", now), eventlog.ErrTimestamp},
		{"scheduled events out of order", line("0", later) + line("0", "2026-01-02T03:30:00Z"), eventlog.ErrTimestamp},
		{"a due event with seq 0", line("0", now), eventlog.ErrSequence},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			c, err := clock.NewManual(start())
			if err != nil {
				t.Fatal(err)
			}
			l, err := eventlog.Load(strings.NewReader(tt.input), c, &noteDomain{})
			if l != nil || !errors.Is(err, tt.want) {
				t.Fatalf("Load = %v, %v; want %v", l, err, tt.want)
			}
		})
	}
}

func TestScheduledReplayIsDeterministic(t *testing.T) {
	t.Parallel()

	run := func() string {
		l, c, _ := manualLog(t)
		mustAt(t, l, start().Add(2*time.Hour), "b")
		mustAt(t, l, start().Add(time.Hour), "a")
		appendNote(t, l, "live")
		if err := c.AdvanceBy(3 * time.Hour); err != nil {
			t.Fatal(err)
		}
		appendNote(t, l, "after")
		var buf bytes.Buffer
		if err := l.Save(&buf); err != nil {
			t.Fatal(err)
		}
		return buf.String()
	}
	if a, b := run(), run(); a != b {
		t.Errorf("two runs differ:\n%s\n%s", a, b)
	}
}
