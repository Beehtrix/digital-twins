package agreement

import (
	"bufio"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/jay-aye-see-kay/digital-twins/internal/github/agreement/cellfile"
	"github.com/jay-aye-see-kay/digital-twins/internal/world"
)

// The cell recorder, for the mutation harness (scripts/mutants,
// docs/mutation.md). With -agreement.cells=DIR every comparison of one
// viewer and one subject (a cell) runs in a subtest of its own, so that its
// outcome is its own, and is written to DIR/<package>.jsonl, one file per
// test package of the suite (the format is cellfile.Record; go test runs each
// package in its own directory, so DIR should be absolute). With -agreement.exhaustive the change tests compare every variant
// in every page size after every step, not only verify's first variant in
// pages of 100, so one run records the whole matrix.
var (
	cellsDir   = flag.String("agreement.cells", "", "write every comparison cell of the agreement tests to DIR/<package>.jsonl, as JSON lines (scripts/mutants)")
	exhaustive = flag.Bool("agreement.exhaustive", false, "compare every variant and page size after every change step, not only the first variant in pages of 100")
)

var errCells = errors.New("agreement cell file")

// cells is the open cell file, or nil when not recording.
var cells *cellFile

type cellFile struct {
	mu  sync.Mutex
	f   *os.File
	w   *bufio.Writer
	err error
}

// openCells opens the package's file in -agreement.cells, if set, and writes
// its meta line.
func openCells() error {
	if *cellsDir == "" {
		return nil
	}
	seed, err := strconv.ParseUint(flag.Lookup("agreement.seed").DefValue, 10, 64)
	if err != nil {
		return fmt.Errorf("%w: the shipped seed: %w", errCells, err)
	}
	if err := os.MkdirAll(*cellsDir, 0o750); err != nil {
		return fmt.Errorf("%w: %w", errCells, err)
	}
	f, err := os.Create(filepath.Join(*cellsDir, packageName()+".jsonl"))
	if err != nil {
		return fmt.Errorf("%w: %w", errCells, err)
	}
	cells = &cellFile{f: f, w: bufio.NewWriterSize(f, 1<<20)}
	cells.write(cellfile.Record{Kind: cellfile.KindMeta, ShippedSeed: seed, Package: packageName()}, false)
	return nil
}

// closeCells flushes and closes the cell file, reporting the first error
// any write had.
func closeCells() error {
	if cells == nil {
		return nil
	}
	cells.mu.Lock()
	defer cells.mu.Unlock()
	err := errors.Join(cells.err, cells.w.Flush(), cells.f.Close())
	if err != nil {
		return fmt.Errorf("%w: %w", errCells, err)
	}
	return nil
}

func recording() bool { return cells != nil }

// write appends a record and, with flush, writes it out at once (a panic
// ends the process before closeCells).
func (c *cellFile) write(r cellfile.Record, flush bool) {
	b, err := json.Marshal(r)
	c.mu.Lock()
	defer c.mu.Unlock()
	if err == nil {
		_, err = c.w.Write(append(b, '\n'))
	}
	if err == nil && flush {
		err = c.w.Flush()
	}
	if err != nil && c.err == nil {
		c.err = err
	}
}

// topTest is the top-level test of a test's name.
func topTest(name string) string {
	test, _, _ := strings.Cut(name, "/")
	return test
}

// compareCell is compareOne and, when recording, its cell: run in a subtest
// of its own on a client of its own, so its outcome (a read's t.Errorf or
// t.Fatal included) and its requests are its own.
//
// After a change step, with ch, the cell's read traces decide (traces.go):
// check skips a cell whose traces still hold, unless the canary picks it,
// and every tier cross-checks a cell it runs whose traces held against its
// record. A cell that runs with a record carries its reads whose traces
// hold (carry): check answers them from the record, the others cross-check
// them. A skipped cell is recorded as one, with Skip, and counts as
// compared: its verdict is its record's.
func (e entity) compareCell(t *testing.T, cl *client, c cast, v world.Viewer, s string, p part, rep *outcomeReport, ch *chain) {
	t.Helper()
	x := tracedCell(t, cl, c, ch, e.name, v, s, p)
	countCell(cl, x)
	rec := cellfile.Record{
		Kind: cellfile.KindCell, Test: topTest(t.Name()), Step: cl.at, Entity: e.name, Viewer: v.Kind, Subject: s,
		Variant: p.variant.name, Size: p.size, Verify: p.verify, Failed: true, Skip: x.skip,
	}
	if x.skip && testing.Short() && !x.canary {
		rep.compared++
		if recording() {
			rec.Failed = false
			cells.write(rec, false)
		}
		return
	}
	label := e.label(v, s, p.variant)
	cy := x.carrying(label)
	compare := func(t *testing.T, cl *client) {
		t.Helper()
		now := &cellTrace{}
		cl.cell, cl.carry = now, cy
		defer func() { cl.cell, cl.carry = nil, nil }()
		e.compareOne(t, cl, c, v, s, p.variant, rep)
		x.keep(t, label, cl.at, now)
	}
	if !recording() {
		compare(t, cl)
		return
	}
	written := false
	passed := t.Run(cellfile.CellSubtest, func(t *testing.T) {
		t.Helper()
		cc := cl.client(t, cl.version, cl.pageSize)
		cc.facts = cl.facts // the conditions read for this twin state (conditions.go)
		finished := false
		defer func() {
			rec.Requests, rec.Carried = cc.requests, cc.carried
			if !finished {
				// A t.Fatal, or a panic, which ends the process before
				// closeCells: write the failure out now.
				rec.Missed = cy != nil && cy.missed
				cells.write(rec, true)
				written = true
			}
		}()
		compare(t, cc)
		finished = true
	})
	if !written {
		rec.Failed = !passed
		rec.Missed = cy != nil && cy.missed
		cells.write(rec, false)
	}
}

// verdictCell is verdict, in a subtest of its own when recording, so that a
// verdict's failure (which every tier runs) shows in go test's output apart
// from the cells' failures.
func (e entity) verdictCell(t *testing.T, reps []outcomeReport, requireUsed bool) {
	t.Helper()
	if !recording() {
		e.verdict(t, reps, requireUsed)
		return
	}
	t.Run("verdict", func(t *testing.T) {
		t.Helper()
		e.verdict(t, reps, requireUsed)
	})
}
