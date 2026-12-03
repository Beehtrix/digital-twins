# 062: The rest of the check loop

Depends on: none

## Goal

`go test -short ./...` after a typical edit to the twin takes under 30 s wall on Jack's 18-core laptop. The packages other than agreement get the same treatment card 055 gave agreement: find the waste and remove it, without dropping coverage.

## Context

See [agreement scaling](../../docs/agreement-scaling.md). Branch `inv-cache` (report `/Users/jack.rose/repos/jay-aye-see-kay/digital-twins/notes/agreement-suite-plan/inv-cache.md`) found:

- A typical change re-runs 14 to 24 test packages, about 120 to 150 s of package time.
- Agreement links 33 of the module's 41 packages. `gitserve`, `server`, `graphql` and `world` re-ran on every one of the 26 code commits of the last 40.
- `gitserve`'s tests (about 25 s) go through the whole server and re-run on every REST or GraphQL edit.
- `internal/gitmodel` takes 12 s after card 055.
- `cmd/github-twin` and `internal/fidelity` re-run on most commits.

[twin-read-hotspots](../backlog/twin-read-hotspots.md) lists the twin's own costs, which every package pays:

- a per-request memo for `ReviewCommentByID` (about 11%);
- gqlgen's goroutine per field (`worker_limit`);
- a write-side statement cache;
- REST's `decodeInto` (about 10%).

Cards 058 to 060 are speeding up the agreement packages at the same time. Leave `internal/github/agreement` and its harness to them. Changes in the twin itself (projection, prproj, REST, GraphQL) are fine, but expect to rebase.

## In scope

- Measure first: per-package wall and CPU for `go test -short ./...` after a one-line edit to `internal/github/rest/rep_repo.go`, on a quiet machine (check `uptime`), and which packages lie on the critical path.
- **`gitserve`:** test the git serving it owns without the whole server where that keeps the same coverage, or make its use of the server cheaper. Profile before deciding.
- Any other package on the critical path, by the same method: profile, remove the waste, never drop coverage. Sample only under `-short`, deterministically through `internal/rng`, with a printed seed, as card 055 did.
- The twin hotspots from the backlog card that pay off across packages, each shown by a profile. Regenerating GraphQL (`worker_limit`) is fine after card 054.
- **Also time `mise run check`'s lint step** (golangci-lint on the changed packages). If it is a large part of the loop, say so and suggest options, but don't loosen the lint.
- Before and after timings per package and for the whole loop in the Outcome. Update or delete the hotspots backlog card.

## Out of scope

- `internal/github/agreement` (cards 058 to 060).

## Done when

- [ ] `go test -short ./...` after the one-line edit takes under 30 s wall on a quiet machine. If the agreement packages are the only thing left above it, say so with numbers.
- [ ] `mise run verify` passes, and no test lost coverage (say how each change keeps it).
