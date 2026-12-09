package eventlog_test

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog"
)

func TestLoadToleratesBlankLines(t *testing.T) {
	t.Parallel()

	a := `{"seq":1,"at":"2026-01-02T03:04:05Z","actor":"a","type":"note","payload":{"text":"a"}}`
	b := `{"seq":2,"at":"2026-01-02T03:04:05Z","actor":"a","type":"note","payload":{"text":"b"}}`
	for name, input := range map[string]string{
		"leading":  "\n" + a + "\n" + b + "\n",
		"between":  a + "\n\n  \n" + b + "\n",
		"trailing": a + "\n" + b + "\n\n\n",
		"CRLF":     a + "\r\n" + b + "\r\n",
	} {
		l, err := eventlog.Load(strings.NewReader(input), &stepClock{next: start().Add(time.Hour)}, noteFactory)
		if err != nil || l.Len() != 2 {
			t.Errorf("%s: %v, %v events", name, err, l)
		}
	}
	// Errors still name the file's line, blank lines counted.
	_, err := eventlog.Load(strings.NewReader(a+"\n\nnonsense\n"), nil, noteFactory)
	if err == nil || !strings.Contains(err.Error(), "line 3:") {
		t.Errorf("error = %v, want line 3", err)
	}
}

func TestAppendBatchIsAtomic(t *testing.T) {
	t.Parallel()

	l, d := newLog(t, time.Second)
	appendNote(t, l, "one")
	banned := eventlog.Draft{Actor: "alice", Payload: note{Text: "banned"}}
	good := func(s string) eventlog.Draft { return eventlog.Draft{Actor: "alice", Payload: note{Text: s}} }

	evs, i, err := l.AppendBatch([]eventlog.Draft{good("a"), good("b"), banned, good("c")})
	if !errors.Is(err, errBanned) || i != 2 || len(evs) != 0 {
		t.Fatalf("batch with a bad third draft = %v, index %d, %v", evs, i, err)
	}
	if l.Len() != 1 || len(d.applied) != 1 {
		t.Errorf("a failed batch left %d events and %d applied; want just the first", l.Len(), len(d.applied))
	}
	// The clock didn't move: the next event is stamped as if the batch never was.
	next := appendNote(t, l, "two")
	if next.Seq != 2 || !next.At.Equal(start().Add(time.Second)) {
		t.Errorf("after a failed batch the next event is seq %d at %s", next.Seq, next.At)
	}

	evs, i, err = l.AppendBatch([]eventlog.Draft{good("a"), good("b")})
	if err != nil || i != -1 || len(evs) != 2 || evs[0].Seq != 3 || evs[1].Seq != 4 || !evs[1].At.Equal(start().Add(3*time.Second)) {
		t.Errorf("a good batch = %+v, %d, %v", evs, i, err)
	}
}

// A draft in a batch may depend on an earlier draft of the same batch, and a
// later draft in the batch is checked against a scheduled event coming due.
func TestAppendBatchRehearsesDependenciesAndTheSchedule(t *testing.T) {
	t.Parallel()

	l, _ := newLog(t, time.Second)
	good := func(s string) eventlog.Draft { return eventlog.Draft{Actor: "alice", Payload: note{Text: s}} }
	needs := eventlog.Draft{Actor: "alice", Payload: note{Text: "needs:x"}}
	if _, i, err := l.AppendBatch([]eventlog.Draft{needs}); err == nil || i != 0 {
		t.Fatalf("a draft whose dependency isn't there: index %d, %v", i, err)
	}
	if evs, i, err := l.AppendBatch([]eventlog.Draft{good("x"), needs}); err != nil || i != -1 || len(evs) != 2 {
		t.Errorf("a draft depending on one earlier in the batch: %v, %d, %v", evs, i, err)
	}
	// A scheduled draft that couldn't be admitted when due fails the batch.
	future := start().Add(time.Hour)
	bad := eventlog.Draft{Actor: "alice", At: future, Payload: note{Text: "needs:never"}}
	before := len(l.Pending())
	if _, i, err := l.AppendBatch([]eventlog.Draft{good("y"), bad}); !errors.Is(err, eventlog.ErrScheduled) || i != 1 {
		t.Errorf("an unschedulable draft: index %d, %v", i, err)
	}
	if len(l.Pending()) != before || l.Len() != 2 {
		t.Errorf("a failed batch changed the schedule or the log")
	}
}

func TestAppendBatchNeedsACloneableClock(t *testing.T) {
	t.Parallel()

	l, err := eventlog.New(fixedClock{}, noteFactory)
	if err != nil {
		t.Fatal(err)
	}
	if _, i, err := l.AppendBatch([]eventlog.Draft{{Actor: "a", Payload: note{}}}); !errors.Is(err, eventlog.ErrBatchClock) || i != -1 {
		t.Errorf("index %d, %v; want ErrBatchClock", i, err)
	}
}

type fixedClock struct{}

func (fixedClock) Now() time.Time { return start() }
func (fixedClock) Advance()       {}

// A refused batch leaves the log and its domains as they were, and so does
// the rehearsal it was refused in: the next batch is rehearsed against the
// recorded events only, not the refused batch's earlier drafts. Events
// recorded between batches are rehearsed against too (review fixes for 091:
// the rehearsal log is kept between batches, not rebuilt).
func TestAppendBatchRefusalLeavesLogAndDomainsUntouched(t *testing.T) {
	t.Parallel()

	l, d := newLog(t, time.Second)
	good := func(s string) eventlog.Draft { return eventlog.Draft{Actor: "alice", Payload: note{Text: s}} }
	if _, _, err := l.AppendBatch([]eventlog.Draft{good("a"), good("b")}); err != nil {
		t.Fatal(err)
	}
	if _, i, err := l.AppendBatch([]eventlog.Draft{good("x"), good("k=1"), good("banned")}); !errors.Is(err, errBanned) || i != 2 {
		t.Fatalf("refused batch: index %d, %v", i, err)
	}
	if l.Len() != 2 || !slices.Equal(d.applied, []string{"a", "b"}) {
		t.Fatalf("after a refused batch: %d events, applied %v", l.Len(), d.applied)
	}
	// The refused batch's drafts aren't in the rehearsal either.
	if _, i, err := l.AppendBatch([]eventlog.Draft{good("c"), good("needs:x")}); !errors.Is(err, eventlog.ErrReference) || i != 1 {
		t.Errorf("a draft needing the refused batch's x: index %d, %v", i, err)
	}
	if _, _, err := l.AppendBatch([]eventlog.Draft{good("k=1"), good("c")}); err != nil {
		t.Errorf("k=1 again after its batch was refused: %v", err)
	}
	// An event appended alone between batches is rehearsed against.
	appendNote(t, l, "y")
	if _, i, err := l.AppendBatch([]eventlog.Draft{good("needs:y"), good("k=1")}); !errors.Is(err, eventlog.ErrExists) || i != 1 {
		t.Errorf("k=1 a second time: index %d, %v", i, err)
	}
	if _, _, err := l.AppendBatch([]eventlog.Draft{good("needs:y"), good("needs:c")}); err != nil {
		t.Errorf("drafts needing recorded events: %v", err)
	}
	if want := []string{"a", "b", "k=1", "c", "y", "needs:y", "needs:c"}; !slices.Equal(d.applied, want) {
		t.Errorf("applied %v, want %v", d.applied, want)
	}
}
