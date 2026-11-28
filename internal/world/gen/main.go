// Command gen writes the base world's seed file from the story that tells it:
// `go run ./gen base.jsonl`, run by go generate in the package above and by
// `mise run gen`.
package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/jay-aye-see-kay/digital-twins/internal/world"
)

// ErrUsage means the command was run with the wrong arguments.
var ErrUsage = errors.New("usage: gen <seed file>")

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "gen:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) != 1 {
		return ErrUsage
	}
	seed, err := world.Base().JSONL()
	if err != nil {
		return fmt.Errorf("tell the base world: %w", err)
	}
	if err := os.WriteFile(args[0], seed, 0o600); err != nil { //nolint:gosec // G703: the path is the argument go generate gives it

		return fmt.Errorf("write the seed: %w", err)
	}
	return nil
}
