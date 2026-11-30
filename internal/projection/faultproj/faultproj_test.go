package faultproj_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/jay-aye-see-kay/digital-twins/internal/clock"
	"github.com/jay-aye-see-kay/digital-twins/internal/domains"
	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog"
	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog/faultdomain"
	"github.com/jay-aye-see-kay/digital-twins/internal/projection"
	"github.com/jay-aye-see-kay/digital-twins/internal/projection/consistproj"
	"github.com/jay-aye-see-kay/digital-twins/internal/projection/faultproj"
	"github.com/jay-aye-see-kay/digital-twins/internal/projection/orgproj"
	"github.com/jay-aye-see-kay/digital-twins/internal/projection/prproj"
)

// newLog is a log with every domain and a projection with every module,
// kept current, on a manual clock at t0.
func newLog(t *testing.T, t0 time.Time) (*eventlog.Log, *projection.Projection) {
	t.Helper()
	clk, err := clock.NewManual(t0)
	if err != nil {
		t.Fatal(err)
	}
	l, err := eventlog.New(clk, domains.All)
	if err != nil {
		t.Fatal(err)
	}
	p, err := projection.New(orgproj.New(), consistproj.New(), prproj.New(), faultproj.New())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = p.Close() })
	l.Subscribe(p)
	p.Bind(func() (time.Time, error) {
		if _, err := l.Release(); err != nil {
			return time.Time{}, fmt.Errorf("release: %w", err)
		}
		return clk.Now(), nil
	})
	return l, p
}

// TestRulesInForce checks that a rule is in force once it is recorded, that
// a clear removes the rules before it and not a rule scheduled after it, and
// that a rebuilt projection holds the same rules.
func TestRulesInForce(t *testing.T) {
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	l, p := newLog(t, t0)
	r := faultproj.NewReader(p)

	rule := func(path string) faultdomain.FaultScripted {
		return faultdomain.FaultScripted{Path: path, Effect: faultdomain.BadGateway}
	}
	ids := func() []int64 {
		t.Helper()
		rules, err := r.Rules(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		out := make([]int64, 0, len(rules))
		for _, x := range rules {
			out = append(out, x.ID)
		}
		return out
	}
	for _, d := range []eventlog.Draft{
		{Actor: "twin", Payload: rule("/a")},
		{Actor: "twin", Payload: rule("/b")},
		{Actor: "twin", At: t0.Add(time.Minute), Payload: rule("/later")},
		{Actor: "twin", Payload: faultdomain.FaultsCleared{}},
	} {
		if _, err := l.Append(d); err != nil {
			t.Fatal(err)
		}
	}
	if got := ids(); len(got) != 0 {
		t.Errorf("after the clear: %v", got)
	}
	if _, err := l.AdvanceClock(time.Minute); err != nil {
		t.Fatal(err)
	}
	got := ids()
	if len(got) != 1 || got[0] != 4 {
		t.Errorf("the scheduled rule, sequenced after the clear: %v", got)
	}
	rules, err := r.Rules(t.Context())
	if err != nil || rules[0].Path != "/later" || !rules[0].At.Equal(t0.Add(time.Minute)) {
		t.Errorf("rule %+v: %v", rules, err)
	}
	checkRebuild(t, p, l)
}

func checkRebuild(t *testing.T, p *projection.Projection, l *eventlog.Log) {
	t.Helper()
	before, err := p.Dump(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Rebuild(l.Events()); err != nil {
		t.Fatal(err)
	}
	after, err := p.Dump(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if before != after {
		t.Error("a rebuilt projection holds different rules")
	}
}
