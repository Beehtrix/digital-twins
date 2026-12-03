package agreement

import (
	"bufio"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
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
	cellsDir    = flag.String("agreement.cells", "", "write every comparison cell of the agreement tests to DIR/<package>.jsonl, as JSON lines (scripts/mutants)")
	exhaustive  = flag.Bool("agreement.exhaustive", false, "compare every variant and page size after every change step, not only the first variant in pages of 100")
	sampleSeeds = flag.Int("agreement.samples", 0, "with -agreement.cells, also record the viewers -short samples at seeds 1 to N and the shipped seed")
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
func (e entity) compareCell(t *testing.T, cl *client, c cast, v world.Viewer, s string, p part, rep *outcomeReport) {
	t.Helper()
	if !recording() {
		e.compareOne(t, cl, c, v, s, p.variant, rep)
		return
	}
	rec := cellfile.Record{
		Kind: cellfile.KindCell, Test: topTest(t.Name()), Step: cl.at, Entity: e.name, Viewer: v.Kind, Subject: s,
		Variant: p.variant.name, Size: p.size, Verify: p.verify, Failed: true,
	}
	written := false
	passed := t.Run(cellfile.CellSubtest, func(t *testing.T) {
		t.Helper()
		cc := cl.client(t, cl.version, cl.pageSize)
		cc.facts = cl.facts // the conditions read for this twin state (conditions.go)
		finished := false
		defer func() {
			rec.Requests = cc.requests
			if !finished {
				// A t.Fatal, or a panic, which ends the process before
				// closeCells: write the failure out now.
				cells.write(rec, true)
				written = true
			}
		}()
		e.compareOne(t, cc, c, v, s, p.variant, rep)
		finished = true
	})
	if !written {
		rec.Failed = !passed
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

// recordSamples writes, when recording with -agreement.samples, the viewer
// kinds -short compares an entity as after each step of t's change test at
// seeds 1 to N and the shipped seed. sample is the very function
// checkThrough samples with, so the harness scores what -short runs.
func recordSamples(t *testing.T, entity string, sample func(seed uint64) []map[string]bool) {
	t.Helper()
	if !recording() || *sampleSeeds <= 0 {
		return
	}
	seeds := make([]uint64, 0, *sampleSeeds+1)
	for s := range *sampleSeeds {
		seeds = append(seeds, uint64(s+1))
	}
	if shipped, err := strconv.ParseUint(flag.Lookup("agreement.seed").DefValue, 10, 64); err == nil && !slices.Contains(seeds, shipped) {
		seeds = append(seeds, shipped)
	}
	for _, seed := range seeds {
		steps := sample(seed)
		viewers := make([][]string, len(steps))
		for i, kinds := range steps {
			viewers[i] = slices.Sorted(maps.Keys(kinds))
		}
		cells.write(cellfile.Record{Kind: cellfile.KindSample, Test: topTest(t.Name()), Entity: entity, Seed: seed, Viewers: viewers}, false)
	}
}
