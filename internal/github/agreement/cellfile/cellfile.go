// Package cellfile is the format of the cell files the agreement tests
// write with -agreement.cells, for the mutation harness (scripts/mutants,
// docs/mutation.md) to score: one JSON line per Record, one file per test
// package of the suite (card 059). It is a package of its own so that the
// harness reads it without linking the agreement suite.
package cellfile

// The cell file: one JSON line per Record.
//
// A cell is one comparison of the matrix: one test, step, entity, viewer
// kind, subject, variant and page size. A run with -agreement.exhaustive
// compares every variant in every page size after every change step, so it
// records the whole matrix, and any tier's selection of it can be scored
// offline by asking whether the selection holds a failed cell. A cell's
// outcome doesn't depend on which other cells run: a comparison only reads.

// The kinds of Record.
const (
	// KindMeta is the first line: the shipped -agreement.seed and the
	// package.
	KindMeta = "meta"
	// KindCell is one comparison.
	KindCell = "cell"
	// KindSample is the viewer kinds -short compares an entity as after each
	// step of a change test, at one seed.
	KindSample = "sample"
)

// CellSubtest is the name of the subtest each cell runs in when recording
// (go test numbers repeats: cell#01, cell#02, ...), so the harness can tell a
// cell's failure from one outside the matrix in go test's output.
const CellSubtest = "cell"

// Record is one line of the cell file. Which fields are set depends on Kind.
type Record struct {
	Kind string `json:"kind"`

	// ShippedSeed (meta) is -agreement.seed's default, the seed mise run
	// check uses.
	ShippedSeed uint64 `json:"shipped_seed,omitempty"`
	// Package (meta) is the test package that wrote the file: its shard, or
	// "agreement" for the whole-suite tests.
	Package string `json:"package,omitempty"`

	// Test is the top-level test (cell, sample).
	Test string `json:"test,omitempty"`
	// Step is the number of change steps made: 0 is the base world (cell).
	Step int `json:"step"`
	// Entity is the entity's name (cell, sample).
	Entity  string `json:"entity,omitempty"`
	Viewer  string `json:"viewer,omitempty"`
	Subject string `json:"subject,omitempty"`
	Variant string `json:"variant,omitempty"`
	Size    int    `json:"size,omitempty"`
	// Verify is whether mise run verify compares the cell: the whole base
	// world, and after a change the first variant in pages of 100. mise run
	// check compares the same parts, as the viewers its sample deals.
	Verify   bool `json:"verify,omitempty"`
	Requests int  `json:"requests,omitempty"`
	Failed   bool `json:"failed,omitempty"`

	// Seed and Viewers (sample): at this seed, the viewer kinds -short
	// compares the entity as after each step, Viewers[0] after the first.
	Seed    uint64     `json:"seed,omitempty"`
	Viewers [][]string `json:"viewers,omitempty"`
}
