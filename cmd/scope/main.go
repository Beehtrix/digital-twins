// Command scope writes the milestones' scope lists (docs/milestones-scope.md):
//
//	scope          write docs/scope/rest.txt and docs/scope/graphql.txt (mise run gen)
//	scope summary  print the counts per milestone
//
// Run it from the repository root.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/jay-aye-see-kay/digital-twins/internal/genfile"
	"github.com/jay-aye-see-kay/digital-twins/internal/scope"
)

var errUsage = errors.New("usage: scope [summary]")

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "scope:", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	ops, err := scope.LoadOperations(".")
	if err != nil {
		return err //nolint:wrapcheck // already says what failed
	}
	fields, err := scope.LoadFields(".")
	if err != nil {
		return err //nolint:wrapcheck // already says what failed
	}
	switch {
	case len(args) == 0:
		if err := os.MkdirAll("docs/scope", 0o750); err != nil {
			return fmt.Errorf("scope: %w", err)
		}
		for name, text := range map[string]string{
			"docs/scope/rest.txt":    scope.RenderOperations(ops),
			"docs/scope/graphql.txt": scope.RenderFields(fields),
		} {
			if _, err := genfile.Write(name, []byte(text), 0o600); err != nil {
				return fmt.Errorf("scope: %w", err)
			}
		}
		return nil
	case len(args) == 1 && args[0] == "summary":
		summary(out, ops, fields)
		return nil
	}
	return errUsage
}

func summary(out io.Writer, ops []scope.Op, fields []scope.Field) {
	rest := scope.OperationCounts(ops)
	read, muts := scope.FieldCounts(fields)
	_, _ = fmt.Fprintf(out, "%-3s %-26s %-18s %-18s %s\n", "#", "milestone", "REST ops in/out/later", "GraphQL fields", "mutations")
	for m := 0; m <= scope.Milestones; m++ {
		_, _ = fmt.Fprintf(out, "%-3d %-26s %4d/%d/%-4d        %5d/%d/%-5d    %d/%d/%d\n", m, scope.Name(m),
			rest[m].In, rest[m].Out, rest[m].Later, read[m].In, read[m].Out, read[m].Later, muts[m].In, muts[m].Out, muts[m].Later)
	}
}
