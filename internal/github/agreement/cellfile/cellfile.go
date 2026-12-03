// Package cellfile is the format of the cell files the agreement tests
// write with -agreement.cells, for the mutation harness (scripts/mutants,
// docs/mutation.md) to score: one JSON line per Record, one file per test
// package of the suite (card 059). It is a package of its own so that the
// harness reads it without linking the agreement suite.
package cellfile

import (
	"encoding/binary"
	"fmt"
	"hash/fnv"
)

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

	// Test is the top-level test (cell).
	Test string `json:"test,omitempty"`
	// Step is the number of change steps made: 0 is the base world (cell).
	Step int `json:"step"`
	// Entity is the entity's name (cell).
	Entity  string `json:"entity,omitempty"`
	Viewer  string `json:"viewer,omitempty"`
	Subject string `json:"subject,omitempty"`
	Variant string `json:"variant,omitempty"`
	Size    int    `json:"size,omitempty"`
	// Verify is whether mise run verify compares the cell: the whole base
	// world, and after a change the first variant in pages of 100. mise run
	// check compares the same cells but those it skips (Skip).
	Verify   bool `json:"verify,omitempty"`
	Requests int  `json:"requests,omitempty"`
	Failed   bool `json:"failed,omitempty"`
	// Skip (cell) is whether check skips the cell after its step because
	// the read traces of what it asked before still hold (card 060): check
	// compares it only if the canary picks it (Canary). Every other tier
	// compares it, and verify checks its answers are byte-identical to its
	// record's.
	Skip bool `json:"skip,omitempty"`
	// Missed (cell) is whether the cell failed the cross-check of a read
	// check answers from its record because the read's trace held (card
	// 060): check, not sending the read, doesn't see that failure.
	Missed bool `json:"missed,omitempty"`
	// Carried (cell) is how many of Requests check answers from the cell's
	// record, because their read traces held: it doesn't send them.
	Carried int `json:"carried,omitempty"`
}

// CanaryOneIn is how many of the cells check skips it compares one of
// anyway, the canary (card 060).
const CanaryOneIn = 32

// CellKey names a cell for the canary: its test, step, entity, viewer kind
// and subject (check skips only verify's part, so no variant or size).
func CellKey(test string, step int, entity, viewer, subject string) string {
	return fmt.Sprintf("%s\x00%d\x00%s\x00%s\x00%s", test, step, entity, viewer, subject)
}

// Canary says whether check at seed compares a cell it would skip: about
// one in CanaryOneIn, by a hash of the seed and the cell, so the agreement
// tests and the mutation harness pick the same cells.
func Canary(seed uint64, key string) bool {
	h := fnv.New64a()
	var b [8]byte
	binary.LittleEndian.PutUint64(b[:], seed)
	_, _ = h.Write(b[:])
	_, _ = h.Write([]byte(key))
	return h.Sum64()%CanaryOneIn == 0
}
