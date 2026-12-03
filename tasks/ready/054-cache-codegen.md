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

- [ ] A second `mise run gen` with nothing changed takes a few seconds and leaves every mtime alone.
- [ ] Changing `fields.txt` or `operations.txt` (or the schema's sources) still regenerates what it should, shown by a check or a test.
