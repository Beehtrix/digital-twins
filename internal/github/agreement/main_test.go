package agreement

import (
	"flag"
	"fmt"
	"os"
	"runtime"
	"testing"
)

// maxProcs caps the Ps this package's tests run on. Every SQLite allocation
// in modernc's pure Go build takes one process-wide lock, and gqlgen resolves
// a selection's fields in goroutines that the field gate then runs one at a
// time, so past a few Ps the tests only wake threads to wait: on 18 cores
// the package took 40 s with all of them and 31 s with 6 (card 055).
const maxProcs = 6

func TestMain(m *testing.M) {
	if runtime.GOMAXPROCS(0) > maxProcs {
		runtime.GOMAXPROCS(maxProcs)
	}
	// The meters (docs/mutation.md): the cell recorder for the mutation
	// harness, and the request counter.
	flag.Parse()
	if err := openCells(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	code := m.Run()
	for _, err := range []error{closeCells(), writeStats()} {
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			code = 1
		}
	}
	os.Exit(code)
}
