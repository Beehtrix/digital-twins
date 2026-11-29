// Command fidelity scores the twin against real GitHub without a token
// (docs/fidelity.md).
//
//	fidelity record   normalise captures/ into recordings/ (mise run gen)
//	fidelity report   replay recordings/ against the lab world and print the
//	                  per-area scores and divergences by root cause
//	                  (mise run fidelity); exits 1 on unexplained divergences
//	                  or stale declarations
//	fidelity diff SCENARIO [STEP]
//	                  print every divergence in a scenario, or one step
//
// Run it from the repository root.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"

	"github.com/jay-aye-see-kay/digital-twins/internal/fidelity"
)

var (
	errUsage  = errors.New("usage: fidelity record | report | diff SCENARIO [STEP]")
	errFailed = errors.New("unexplained divergences or stale declarations")
)

func main() {
	if err := run(context.Background(), os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "fidelity:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, out io.Writer) error {
	if len(args) == 0 {
		return errUsage
	}
	if args[0] == "diff" {
		return diff(ctx, args[1:], out)
	}
	if len(args) != 1 {
		return errUsage
	}
	switch args[0] {
	case "record":
		return fidelity.Record(".") //nolint:wrapcheck // already says what failed
	case "report":
		rep, err := fidelity.Run(ctx, ".")
		if err != nil {
			return err //nolint:wrapcheck // already says what failed
		}
		rep.WriteText(out)
		if len(rep.Unexplained()) > 0 || len(rep.Stale()) > 0 {
			return errFailed
		}
		return nil
	}
	return errUsage
}

func diff(ctx context.Context, args []string, out io.Writer) error {
	if len(args) < 1 || len(args) > 2 {
		return errUsage
	}
	step := -1
	if len(args) == 2 {
		n, err := strconv.Atoi(args[1])
		if err != nil {
			return errUsage
		}
		step = n
	}
	rep, err := fidelity.Run(ctx, ".")
	if err != nil {
		return err //nolint:wrapcheck // already says what failed
	}
	for _, sc := range rep.Scenarios {
		if sc.Scenario.Name != args[0] {
			continue
		}
		for _, st := range sc.Steps {
			if step >= 0 && st.Step.N != step {
				continue
			}
			if step >= 0 {
				_, _ = fmt.Fprintf(out, "twin: %s\n", st.Twin)
			}
			for _, d := range st.Divergences {
				line := d.String()
				if d.Cause != "" {
					line += " {" + d.Cause + "}"
				}
				_, _ = fmt.Fprintln(out, line)
			}
		}
	}
	return nil
}
