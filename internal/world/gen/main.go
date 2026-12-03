// Command gen writes the base world's seed file and each boundary story's
// from the stories that tell them: `go run ./gen .` writes base.jsonl and
// stories/<name>.jsonl into the directory given. go generate runs it in the
// package above, and so does `mise run gen`. A seed file is written only when
// its content changes (internal/genfile), so Go's cached results of the tests
// that read it survive a regeneration with nothing changed.
package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/jay-aye-see-kay/digital-twins/internal/genfile"
	"github.com/jay-aye-see-kay/digital-twins/internal/story"
	"github.com/jay-aye-see-kay/digital-twins/internal/world"
)

// ErrUsage means the command was run with the wrong arguments.
var ErrUsage = errors.New("usage: gen <directory>")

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
	dir := args[0]
	if err := write(filepath.Join(dir, "base.jsonl"), world.Base()); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(dir, "stories"), 0o750); err != nil { //nolint:gosec // G703: the directory is the argument go generate gives it
		return fmt.Errorf("make the stories directory: %w", err)
	}
	for _, s := range world.Stories() {
		w, err := world.Tell(s.Name)
		if err != nil {
			return fmt.Errorf("tell %s: %w", s.Name, err)
		}
		if err := write(filepath.Join(dir, "stories", s.Name+".jsonl"), w); err != nil {
			return err
		}
	}
	return nil
}

// write tells a story into a seed file.
func write(path string, w *story.World) error {
	seed, err := w.JSONL()
	if err != nil {
		return fmt.Errorf("tell %s: %w", path, err)
	}
	if _, err := genfile.Write(path, seed, 0o600); err != nil {
		return err //nolint:wrapcheck // genfile names the file
	}
	return nil
}
