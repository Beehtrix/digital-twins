# 054: Skip codegen when its inputs haven't changed

Depends on: none

## Goal

`mise run verify` and `mise run gen` skip each code generator whose inputs haven't changed, and never rewrite a generated file with identical content, so a verify after a small change spends no time on codegen.

## Context

Measured on 2026-12-03 with warm caches and nothing changed, `mise run gen` takes about 50 s: `refresh.sh` 4 s, REST 2 s, GraphQL **39 s** (gqlgen), world 1 s, `fidelity record` 4 s, all rewriting identical files. Rewriting also bumps mtimes, and Go keys cached test results on the size and mtime of files a test opens, so the rewritten seeds and recordings re-run `internal/fidelity`, `cmd/github-twin` and the root package's tests (about 14 s) for nothing.

mise tasks take `sources` and `outputs` and skip the run when every output is newer than every source. gqlgen is safe to skip this way: `gqlgen.yml` has `autobind: []`, so its inputs are only the patched schema's sources (`specs/github/schema.docs.graphql`, `gen/`), `gqlgen.yml`, `unimplemented.gotpl` and the gqlgen version in `go.mod`. REST's are the pinned descriptions, `operations.txt`, `fields.txt`, `ogen.yml`, `gen/` and `go.mod`.

The world seeds and the recordings depend on much more Go code (the story builder, events, the normaliser), so mtime skipping is riskier there; writing only when the content changed may be enough for them.

The bigger cost in the loop is the agreement suite (card 055), not codegen.

## In scope

- Split `gen` into subtasks with `sources` and `outputs` where the inputs are known exactly; keep `mise run gen` as the one entry point.
- Generators that rewrite identical files write only on change (or the task restores mtimes), so Go's test cache survives a no-op gen.
- A way to force a full regeneration (e.g. `mise run gen --force`, or a documented `-f`).
- Note in [graphql-codegen.md](../../docs/graphql-codegen.md) and [rest-codegen.md](../../docs/rest-codegen.md) which inputs each generator has, so adding an input means adding a source.
- Timings before and after in the Outcome.

## Out of scope

- The agreement suite (card 055).
- mise failing to install the pinned `gh` in the agent sandbox (sigstore unreachable), which stops `mise run` there; note it in the backlog if it bites.

## Done when

- [x] A second `mise run gen` with nothing changed takes a few seconds and leaves every mtime alone.
- [x] Changing `fields.txt` or `operations.txt` (or the schema's sources) still regenerates what it should, shown by a check or a test.

## Outcome

**Timings** (2026-12-03, Apple Silicon laptop, warm caches, nothing changed):

|  | Before | After |
| --- | --- | --- |
| `mise run gen`, a second time | 5.7 s: refresh.sh 0.25 s, REST 0.5 s, GraphQL 4.1 s, world 0.2 s, record 0.7 s; every generated file rewritten | 1.2 to 1.5 s: gqlgen and ogen skipped, refresh.sh, world and record run and write nothing; no file's mtime changes |
| `go test ./...` after that gen | 6.4 s: the root package, `cmd/github-twin` and `internal/fidelity` re-run (rewritten seeds and recordings) | 1.1 s: every package cached |
| `mise run verify` with nothing changed | not timed | 5.5 s, every test cached |
| First `mise run gen` in a fresh worktree | 45 s (fetching the REST descriptions, and gqlgen type-checking an `exec` not yet compiled for the new path) | the same: there are no stamps yet |

The card's 39 s for gqlgen didn't reproduce warm (4 s). It matches the first gen in a new worktree, where the build cache has nothing for the worktree's path; skipping by mtime can't help there ([content-keyed-codegen](../backlog/content-keyed-codegen.md)).

**What changed.**

- `mise.toml`: `gen` is now only `depends` on five subtasks, so `mise run gen` (and `verify`'s call to it) is still the one entry point. `gen:specs` (refresh.sh, always runs), `gen:rest` and `gen:graphql` (after specs, with `sources` and a stamp in `.gen-stamps/` as `outputs`, ignored by git), `gen:world` (always), and `gen:recordings` (after rest and graphql, since it builds the twin; always). `check` and `verify` are untouched.
- `internal/genfile.Write` writes a file only when its content changes. The REST `gen` (`openapi.json`, `routes_gen.go`, `omitted_gen.go`), the GraphQL `gen` (`schema.graphql`), the world's `gen` (the seeds) and `fidelity.Record` (the recordings) use it. gqlgen and ogen still rewrite their output when they run, which costs only a rebuild: Go keys its caches on Go files' content.
- Forcing: `mise run -f gen` (or `--force`), which mise passes on to the subtasks. The flag must go before the task name: `mise run gen --force` hands it to the task, which ignores it.
- Inputs are listed in docs/graphql-codegen.md and docs/rest-codegen.md ("Inputs"), with the generated files counted as sources too, so a hand edit or a deleted generated file regenerates. GraphQL's `fields.txt` isn't an input: the gate reads it at run time. A line in AGENTS.md says so.
- `mise run gen:check` (`scripts/gen-check.sh`, about 70 s) is the check. It touches each input (REST's `fields.txt`, `operations.txt`, `ogen.yml`, `generate.go`, `gen/*.go`, the descriptions, the generated files; the GraphQL schema, `gqlgen.yml`, `unimplemented.gotpl`, `generate.go`, `gen/main.go`, the generated files; `go.mod` and `internal/genfile`, which re-run both) and checks that a real gen re-runs exactly its generator. GraphQL's `fields.txt` and a resolver re-run neither. It also checks that a second gen skips both and changes no mtime, that the working tree is byte-identical afterwards, and that deleting `routes_gen.go` regenerates it. It passes. It isn't part of `verify`, to keep verify fast and its task untouched.

**How mise 2026.10.17 behaves** (tested in scratch projects, recorded in docs/graphql-codegen.md "Inputs"):

- A task runs when a source is newer than its newest output, or when the set of sources or their sizes and mtimes differ from what mise recorded, so an added or deleted file counts.
- It compares metadata, not content.
- `--force` reaches `depends`.
- A skipped dependency still satisfies its dependents.
- A failed run isn't recorded, so it's retried.
- With explicit `outputs` that are also sources, the task runs every time. That's why stamps are used.
- With `outputs = { auto = true }`, a dry run (`mise run -n`) marks the task as done, so the next real run skips after an edit. That's why `auto` isn't used.
- With stamps, a dry run still records the sources. A dry run between deleting a file and the real gen therefore hides the deletion; `-f` fixes it.
- Write-on-change outputs listed as `outputs` would re-run forever after an edit that leaves them unchanged. The stamp avoids that too.

**Not done.** refresh.sh isn't skipped: it takes 0.25 s, writes nothing when the pins match, and is the integrity check. The pinned `gh` installed fine here, so nothing about the sandbox went in the backlog.

**Backlog:** [content-keyed-codegen](../backlog/content-keyed-codegen.md): skip by a hash of the inputs' content, which works across worktrees and clones and has none of mise's metadata blind spots.

`mise run verify` passes.
