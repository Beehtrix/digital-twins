package agreement

import (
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
	os.Exit(m.Run())
}
