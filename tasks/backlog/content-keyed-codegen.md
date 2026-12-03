# Skip codegen by the content of its inputs, not their mtimes

Card 054 made `mise run gen` skip gqlgen and ogen while their `sources` are unchanged, but mise decides by metadata (sizes, mtimes and the set of files) kept in per-path state, so:

- A fresh worktree or clone has no state and new mtimes, so its first gen runs every generator. In a new worktree that first gen took 45 s (2026-12-03), mostly gqlgen type-checking an `exec` package that isn't compiled for the new path yet. Worktrees are how cards are worked here, so every card pays it once.
- An edit that keeps a file's size and mtime isn't seen, and a dry run (`mise run -n gen`) records the sources as seen, so a dry run between deleting a generated file and the real gen hides the deletion (docs/graphql-codegen.md "Inputs"). `mise run -f gen` covers both.

An option: a small generator wrapper that hashes the content of the inputs, compares it with a hash committed next to the output (e.g. `internal/github/graphql/inputs.sha256`), and skips when they match. That works across worktrees and clones, sees every content change, and could also replace the hand-written `sources` lists if it took its inputs from the `go:generate` lines. Measure first: the compile of `exec` that gqlgen pays may only move to the first `go test` or build, which needs it anyway.
