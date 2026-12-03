# 059: Agreement in several processes

Depends on: 058

## Goal

The agreement suite runs as several test processes that `go test ./...` runs in parallel. That gets round the per-process locks, so its wall time falls about 3× with the same comparisons.

## Context

See [agreement scaling](../../docs/agreement-scaling.md).

- **The ceiling.** Card 055 found two locks that cap one process at about 6 Ps: modernc's process-wide allocator lock and gqlgen's field gate.
- **Sharding prototype.** Branch `inv-measure` (commit ad900c2, `AGREEMENT_SHARD=i/n` in `stats_test.go`, `scripts/inv-measure/shard.sh`) sharded entities by measured cost. Under load:
  - 9 processes of 2 Ps: 11 s `-short`, 13–15 s full.
  - 1 process of 6 Ps: 36–43 s `-short`, 59–60 s full.
- **Package split prototype.** Branch `inv-cache` (commit 127bccb) split agreement into `agreement`, `agreement/org`, `agreement/pulls` and `agreement/pulls2`, using symlinks: about 40 s down to 23 s.
- The reports are in `/Users/jack.rose/repos/jay-aye-see-kay/digital-twins/notes/agreement-suite-plan/` (`inv-measure.md`, `inv-cache.md`).

## In scope

- Split the suite into test packages that `go test ./...` runs as separate processes.
  - The shared harness, entities and columns go in a non-test helper package, or an `internal/.../agreementtest` package. No symlinks.
  - Each shard package chooses its entities, balanced by measured cost, so the shards finish together.
  - A test fails if an entity is in no shard or in two.
- **Decide how many Ps each process gets.** Tune the per-process cap (today `main_test.go` caps at 6) for the shard count on an 18-core machine. With `go test ./...` running other packages too, measure what's best overall.
- **Keep the whole-suite checks working across shards:**
  - `coverage_test.go`: every operation and field compared by some entity;
  - stale declared differences;
  - REST keys mapped.

  Some need the union of all entities. They're static lists, so they can run in one package.

- Card 057's mutation harness and request counter still work. They now run several packages.
- Update [api-agreement.md](../../docs/api-agreement.md).
- Timings in the Outcome: the package or packages alone, and `go test ./...` and `go test -short ./...` after a one-line edit to `internal/github/rest/rep_repo.go`, on a quiet machine (check `uptime`).

## Out of scope

- Per-domain servers for cache hits (see the decision note: not now).
- Verified traces (card 060).

## Done when

- [ ] The agreement packages, run together, take about a third of 058's wall time or less, for the same request count.
- [ ] `mise run mutants` passes with the same scores as after 058.
- [ ] The shard-membership test fails when an entity is left out (show it, then revert).
