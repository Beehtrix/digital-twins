package main

import (
	"bufio"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"text/tabwriter"

	"github.com/jay-aye-see-kay/digital-twins/internal/github/agreement/cellfile"
)

var errScore = errors.New("scoring")

// place is where a cell sits in the matrix, as far as a tier's selection
// cares: its test, step, entity and viewer kind, and whether verify
// compares it (its variant and page size).
type place struct {
	test   string
	step   int
	entity string
	viewer string
	verify bool
}

// sampleKey names one -short sample: a change test's entity at a seed.
type sampleKey struct {
	test, entity string
	seed         uint64
}

// baseline is what the unmutated run says about the matrix: its cost by
// place, and the viewers -short samples.
type baseline struct {
	shipped  uint64
	cells    int
	requests map[place]int
	samples  map[sampleKey][][]string
	seeds    []uint64 // the seeds sampled, besides the shipped one
}

// outcome is what one mutant's run failed.
type outcome struct {
	failed   map[place]bool
	alwaysOn []string // failures outside the matrix, which every tier runs
	crashed  bool
}

// inCheck says whether -short at seed compares the cell's place: verify's
// parts, as the viewers its sample deals after each change.
func (b *baseline) inCheck(p place, seed uint64) (bool, error) {
	if !p.verify {
		return false, nil
	}
	if p.step == 0 {
		return true, nil
	}
	steps, ok := b.samples[sampleKey{p.test, p.entity, seed}]
	if !ok {
		return false, fmt.Errorf("%w: no -short sample of %s in %s at seed %d (checkThrough records them)", errScore, p.entity, p.test, seed)
	}
	if p.step > len(steps) {
		return false, fmt.Errorf("%w: %s in %s: step %d, but the sample has %d", errScore, p.entity, p.test, p.step, len(steps))
	}
	return slices.Contains(steps[p.step-1], p.viewer), nil
}

// failLine is a test go test reports failed.
var failLine = regexp.MustCompile(`^\s*--- FAIL: (\S+) \(`)

// cellsDir is the directory of a run's cell files, one per test package of
// the agreement suite.
func cellsDir(dir, id string) string { return filepath.Join(dir, id+".cells") }

// readRecords calls f on each record of each cell file in a run's
// directory: every package's, in the order of their names.
func readRecords(dir string, f func(cellfile.Record) error) error {
	files, err := filepath.Glob(filepath.Join(dir, "*.jsonl"))
	if err != nil {
		return fmt.Errorf("%w: %w", errScore, err)
	}
	if len(files) == 0 {
		return fmt.Errorf("%w: %s holds no cell files: the run never started", errScore, dir)
	}
	slices.Sort(files)
	for _, p := range files {
		if err := readFile(p, f); err != nil {
			return err
		}
	}
	return nil
}

// readFile calls f on each record of one package's cell file.
func readFile(path string, f func(cellfile.Record) error) error {
	fh, err := os.Open(path) //nolint:gosec // G304: the harness's own output directory
	if err != nil {
		return fmt.Errorf("%w: %w", errScore, err)
	}
	defer func() { _ = fh.Close() }()
	sc := bufio.NewScanner(fh)
	sc.Buffer(make([]byte, 1<<20), 1<<26)
	meta := false
	for sc.Scan() {
		var r cellfile.Record
		if err := json.Unmarshal(sc.Bytes(), &r); err != nil {
			return fmt.Errorf("%w: %s: %w", errScore, path, err)
		}
		if r.Kind == cellfile.KindMeta {
			meta = true
		}
		if err := f(r); err != nil {
			return err
		}
	}
	if err := sc.Err(); err != nil {
		return fmt.Errorf("%w: %s: %w", errScore, path, err)
	}
	if !meta {
		return fmt.Errorf("%w: %s has no meta line: the run never started", errScore, path)
	}
	return nil
}

func placeOf(r cellfile.Record) place {
	return place{test: r.Test, step: r.Step, entity: r.Entity, viewer: r.Viewer, verify: r.Verify}
}

// readBaseline reads the unmutated run, which must have sampled -short at
// seeds 1 to seeds.
func readBaseline(dir string, seeds int) (*baseline, outcome, error) {
	b := &baseline{requests: map[place]int{}, samples: map[sampleKey][][]string{}}
	sampled := map[uint64]bool{}
	err := readRecords(cellsDir(dir, baselineID), func(r cellfile.Record) error {
		switch r.Kind {
		case cellfile.KindMeta:
			b.shipped = r.ShippedSeed
		case cellfile.KindCell:
			b.cells++
			b.requests[placeOf(r)] += r.Requests
		case cellfile.KindSample:
			b.samples[sampleKey{r.Test, r.Entity, r.Seed}] = r.Viewers
			sampled[r.Seed] = true
		}
		return nil
	})
	if err != nil {
		return nil, outcome{}, err
	}
	for s := range uint64(max(seeds, 0)) {
		b.seeds = append(b.seeds, s+1)
	}
	for _, s := range append([]uint64{b.shipped}, b.seeds...) {
		if !sampled[s] {
			return nil, outcome{}, fmt.Errorf("%w: the baseline has no -short sample at seed %d: run it again with -seeds %d", errScore, s, seeds)
		}
	}
	o, err := readOutcome(dir, baselineID)
	return b, o, err
}

// readOutcome reads a run's failed cells and, from go test's output, the
// failures outside the matrix.
func readOutcome(dir, id string) (outcome, error) {
	o := outcome{failed: map[place]bool{}}
	err := readRecords(cellsDir(dir, id), func(r cellfile.Record) error {
		if r.Kind == cellfile.KindCell && r.Failed {
			o.failed[placeOf(r)] = true
		}
		return nil
	})
	if err != nil {
		return o, err
	}
	fh, err := os.Open(filepath.Join(dir, id+".out")) //nolint:gosec // G304: the harness's own output directory
	if err != nil {
		return o, fmt.Errorf("%w: %w", errScore, err)
	}
	defer func() { _ = fh.Close() }()
	alwaysOn, crashed, err := failuresOutsideCells(fh)
	if err != nil {
		return o, fmt.Errorf("%w: %s: %w", errScore, id, err)
	}
	o.alwaysOn, o.crashed = alwaysOn, crashed
	return o, nil
}

// failuresOutsideCells reads go test's output: the failed tests that are
// leaves (no failed subtest) and not a cell, and whether the binary died (a
// panic or a timeout).
func failuresOutsideCells(r io.Reader) ([]string, bool, error) {
	var failed []string
	crashed := false
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1<<20), 1<<26)
	for sc.Scan() {
		line := sc.Text()
		if m := failLine.FindStringSubmatch(line); m != nil {
			failed = append(failed, m[1])
		}
		if strings.HasPrefix(line, "panic: ") || strings.Contains(line, "test timed out after") {
			crashed = true
		}
	}
	if err := sc.Err(); err != nil {
		return nil, false, fmt.Errorf("%w: %w", errScore, err)
	}
	var out []string
	for _, name := range failed {
		last := name[strings.LastIndex(name, "/")+1:]
		if last == cellfile.CellSubtest || strings.HasPrefix(last, cellfile.CellSubtest+"#") {
			continue
		}
		if slices.ContainsFunc(failed, func(o string) bool { return strings.HasPrefix(o, name+"/") }) {
			continue
		}
		if !slices.Contains(out, name) {
			out = append(out, name)
		}
	}
	slices.Sort(out)
	return out, crashed, nil
}

// row is one mutant's scores.
type row struct {
	m                         mutant
	exhaustive, verify, check bool
	checkKills                int // seeds of b.seeds whose -short kills it
	missed                    []uint64
	where                     string
	alwaysOn                  []string
	crashed                   bool
}

// report is the scores of every mutant.
type report struct {
	b    *baseline
	rows []row
	// costs are the requests each tier makes after a change; base is the
	// base world's, which every tier runs whole.
	base, exhaustiveCost, verifyCost, checkCost int
	baseFail                                    []string
}

func scoreDir(dir string, ms []mutant, seeds int) (*report, error) {
	b, bo, err := readBaseline(dir, seeds)
	if err != nil {
		return nil, err
	}
	outs := map[string]outcome{baselineID: bo}
	for _, m := range ms {
		o, err := readOutcome(dir, m.id)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", m.id, err)
		}
		outs[m.id] = o
	}
	return score(b, ms, outs)
}

// score scores each mutant's outcome against the baseline.
func score(b *baseline, ms []mutant, outs map[string]outcome) (*report, error) {
	rep := &report{b: b}
	if err := rep.costs(); err != nil {
		return nil, err
	}
	bo := outs[baselineID]
	for p := range bo.failed {
		rep.baseFail = append(rep.baseFail, fmt.Sprintf("%s step %d %s as %s", p.test, p.step, p.entity, p.viewer))
	}
	slices.Sort(rep.baseFail)
	rep.baseFail = append(rep.baseFail, bo.alwaysOn...)
	if bo.crashed {
		rep.baseFail = append(rep.baseFail, "it crashed")
	}
	for _, m := range ms {
		r, err := b.scoreOne(m, outs[m.id])
		if err != nil {
			return nil, err
		}
		rep.rows = append(rep.rows, r)
	}
	return rep, nil
}

// costs sums the requests of each tier's selection.
func (r *report) costs() error {
	for p, n := range r.b.requests {
		in, err := r.b.inCheck(p, r.b.shipped)
		if err != nil {
			return err
		}
		if p.step == 0 {
			r.base += n
			continue
		}
		r.exhaustiveCost += n
		if p.verify {
			r.verifyCost += n
		}
		if in {
			r.checkCost += n
		}
	}
	return nil
}

// scoreOne is which tiers kill a mutant.
func (b *baseline) scoreOne(m mutant, o outcome) (row, error) {
	always := len(o.alwaysOn) > 0
	r := row{m: m, alwaysOn: o.alwaysOn, crashed: o.crashed, where: where(o.failed)}
	r.exhaustive = always || len(o.failed) > 0
	r.verify = always || slices.ContainsFunc(slices.Collect(maps.Keys(o.failed)), func(p place) bool { return p.verify })
	var err error
	if r.check, err = b.checkKills(o, always, b.shipped); err != nil {
		return r, err
	}
	for _, s := range b.seeds {
		k, err := b.checkKills(o, always, s)
		if err != nil {
			return r, err
		}
		if k {
			r.checkKills++
		} else if len(r.missed) < 5 {
			r.missed = append(r.missed, s)
		}
	}
	return r, nil
}

// checkKills is whether -short at seed kills a mutant.
func (b *baseline) checkKills(o outcome, always bool, seed uint64) (bool, error) {
	if always {
		return true, nil
	}
	for p := range o.failed {
		in, err := b.inCheck(p, seed)
		if err != nil || in {
			return in, err
		}
	}
	return false, nil
}

// where summarises where a mutant's failed cells are.
func where(failed map[place]bool) string {
	if len(failed) == 0 {
		return ""
	}
	steps, viewers := map[string]bool{}, map[string]bool{}
	for p := range failed {
		if p.step == 0 {
			return "base world"
		}
		steps[fmt.Sprintf("%s:%02d", strings.TrimPrefix(p.test, "TestAgreement"), p.step)] = true
		viewers[p.viewer] = true
	}
	vs := slices.Sorted(maps.Keys(viewers))
	v := strings.Join(vs, ", ")
	if len(vs) > 2 {
		v = fmt.Sprintf("%d viewer kinds", len(vs))
	}
	return strings.Join(slices.Sorted(maps.Keys(steps)), " ") + "; " + v
}

// gate is why the gate fails, if it does.
func (r *report) gate() []string {
	var out []string
	if len(r.baseFail) > 0 {
		out = append(out, "the unmutated twin fails the exhaustive matrix: "+strings.Join(first(r.baseFail, 5), "; "))
	}
	for _, x := range r.rows {
		switch {
		case x.verify && !x.check:
			out = append(out, fmt.Sprintf("%s: mise run verify kills it, mise run check (seed %d) misses it", x.m.id, r.b.shipped))
		case x.m.gap != "" && x.exhaustive:
			out = append(out, x.m.id+": listed as a known gap, but now it is killed: take its gap out of mutants.go")
		case x.m.gap == "" && !x.exhaustive:
			out = append(out, x.m.id+": nothing kills it, not even the exhaustive matrix: find what stopped catching it, or list it as a known gap with its reason in mutants.go")
		}
	}
	return out
}

func first(s []string, n int) []string {
	if len(s) > n {
		return append(s[:n:n], fmt.Sprintf("and %d more", len(s)-n))
	}
	return s
}

func mark(b bool) string {
	if b {
		return "K"
	}
	return "-"
}

// String is the scores file: deterministic, so a change in review is a
// change in what the suite catches.
func (r *report) String() string {
	var sb strings.Builder
	n := len(r.b.seeds)
	fmt.Fprintf(&sb, "Agreement mutation scores, written by mise run mutants (scripts/mutants, docs/mutation.md). Don't edit by hand.\n\n")
	fmt.Fprintf(&sb, "The exhaustive matrix is %d cells. Requests after a change, by tier (the base world, %d, runs whole in every tier):\n", r.b.cells, r.base)
	fmt.Fprintf(&sb, "  exhaustive %d, verify %d, check at seed %d %d\n\n", r.exhaustiveCost, r.verifyCost, r.b.shipped, r.checkCost)
	r.writeSums(&sb)
	rows := slices.Clone(r.rows)
	slices.SortStableFunc(rows, func(a, b row) int {
		return cmp.Or(cmp.Compare(classOrder(a.m.class), classOrder(b.m.class)), cmp.Compare(a.m.id, b.m.id))
	})
	w := tabwriter.NewWriter(&sb, 0, 0, 2, ' ', 0)
	_, _ = fmt.Fprintf(w, "mutant\tclass\texhaustive\tverify\tcheck s=%d\tcheck %d seeds\tfailing cells\n", r.b.shipped, n)
	for _, x := range rows {
		_, _ = fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%5.1f%%\t%s\n", x.m.id, x.m.class, mark(x.exhaustive), mark(x.verify), mark(x.check),
			100*float64(x.checkKills)/float64(n), cmp.Or(x.where, "none"))
	}
	_ = w.Flush()
	sb.WriteString("\nNotes:\n")
	for _, x := range rows {
		var notes []string
		if x.m.gap != "" {
			notes = append(notes, "known gap: "+x.m.gap)
		}
		if len(x.alwaysOn) > 0 {
			notes = append(notes, "failed outside the matrix (every tier): "+strings.Join(first(x.alwaysOn, 3), "; "))
		}
		if x.crashed {
			notes = append(notes, "the run crashed: cells after the crash are not recorded")
		}
		if x.verify && x.checkKills < n {
			notes = append(notes, "check misses it at -agreement.seed "+joinSeeds(x.missed)+" (the first five it misses at)")
		}
		if len(notes) > 0 {
			fmt.Fprintf(&sb, "  %s: %s.\n    %s.\n", x.m.id, x.m.bug, strings.Join(notes, ".\n    "))
		}
	}
	return sb.String()
}

// writeSums writes the kills of the realistic and the adversarial mutants.
func (r *report) writeSums(sb *strings.Builder) {
	n := len(r.b.seeds)
	type count struct {
		n, exh, ver, chk int
		rate             float64
	}
	sums := map[bool]*count{true: {}, false: {}}
	for _, x := range r.rows {
		c := sums[x.m.class != classAdversarial]
		c.n++
		c.exh += b2i(x.exhaustive)
		c.ver += b2i(x.verify)
		c.chk += b2i(x.check)
		c.rate += float64(x.checkKills) / float64(n)
	}
	for _, realistic := range []bool{true, false} {
		c := sums[realistic]
		name := "realistic"
		if !realistic {
			name = "adversarial"
		}
		fmt.Fprintf(sb, "Killed of %d %s: exhaustive %d, verify %d, check at seed %d %d, check over %d seeds %.1f expected\n",
			c.n, name, c.exh, c.ver, r.b.shipped, c.chk, n, c.rate)
	}
	sb.WriteString("\n")
}

func classOrder(c string) int {
	return slices.Index([]string{classREST, classGraphQL, classProjREST, classProjShared, classAdversarial}, c)
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

func joinSeeds(s []uint64) string {
	out := make([]string, len(s))
	for i, x := range s {
		out[i] = strconv.FormatUint(x, 10)
	}
	return strings.Join(out, ", ")
}
