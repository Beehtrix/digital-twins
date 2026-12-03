# 055: A faster agreement suite

Depends on: none

## Goal

`mise run check` runs in well under a minute after a typical change, without the agreement tests losing what they catch, so agents and Jack's laptop stop spending four minutes per loop.

## Context

Measured on 2026-12-03 (`go test -count=1 ./...`): the suite takes 236 s wall, and `internal/github/agreement` alone takes 234 s. The next slowest package is `internal/gitmodel` at 48 s. Inside agreement, run in parallel:

| Test                              | Time      |
| --------------------------------- | --------- |
| `TestAgreementUnderChange`        | 221 s     |
| `TestAgreementAtTheSameClockTime` | 167 s     |
| `TestBaseWorldAgrees`             | 108 s     |
| everything else                   | under 6 s |

They ask the real server over both APIs, as every viewer, for every entity and subject, at every step ([API agreement](../../docs/api-agreement.md)). Almost any change to the twin invalidates the package, so it runs on nearly every `check`.

## In scope

- Profile first: is the time in starting twins or rebuilding projections, in HTTP round trips, in GraphQL execution, in the comparison, or just the size of the matrix? Record what you find in the Outcome.
- Fix what's wasteful (sharing a server between read-only subtests, batching GraphQL, rebuilding less), without dropping coverage.
- If it's still slow, a sampled matrix under `-short` for `mise run check`, with the full matrix in `mise run verify`. The sample must be deterministic (a seeded choice through `internal/rng`, printed so a failure replays) and still cover every entity, viewer kind and step at least once.
- `internal/gitmodel`'s 48 s, if the same approach applies cheaply.
- Keep the [mutation check](../backlog/agreement-mutation-check.md)'s spirit: a deliberately broken field must still fail `check`.

## Out of scope

- Codegen caching (card 054).

## Done when

- [ ] `go test ./internal/github/agreement/` (or the `check` variant) takes under 30 s, with before and after timings in the Outcome.
- [ ] A deliberate disagreement (one REST field changed) still fails `mise run check`.

## Outcome

Done 2026-12-03. `go test ./internal/github/agreement/` takes 30 s in full and 18.5 s under `-short` (the `check` variant), against 134 s before. All timings below are on Jack's 18-core laptop, warm cache, `-count=1`.

| Test (run alone)                  | Before  | After, full | After, `-short` |
| --------------------------------- | ------- | ----------- | --------------- |
| `TestAgreementUnderChange`        | 132.5 s | 13.4 s      | 5.0 s           |
| `TestAgreementAtTheSameClockTime` | 99.0 s  | 6.4 s       | 3.6 s           |
| `TestBaseWorldAgrees`             | 62.4 s  | 8.7 s       | 8.7 s           |
| `TestBumpRulesThroughTheAPIs`     | 3.2 s   | 1.5 s       | 1.5 s           |
| the package                       | 133.7 s | 30.1 s      | 18.5 s          |

The "before" column is for each test in the package's own parallel run. The card's 234/221/167/108 s came from a whole-repo run, with every package competing for the cores.

**Where the time went (profiled with `-cpuprofile`, `-mutexprofile` and pprof).**

- The matrix is large but the comparison is cheap. The package makes 234,648 requests, 42,199 of them for the base world. The comparison itself barely shows in the profile, and JSON decoding is about 7%.
- **Most of the CPU was waiting, not working.** Of 271 s of samples in the parallel run, about 80% was the scheduler waking threads (`pthread_cond_signal` 42%, `usleep` 19%, `cond_wait` 10%). Only about 10 s was spent inside `Twin.Exclusive`. Every test shared a twin, and with it the twin's one lock, so the parallel subtests queued.
- **Serial (`GOMAXPROCS=1`), each request cost about 1.2 ms.** About 45% of that was loopback socket syscalls (`httptest.Server`). About 20% was SQLite parsing the same statements again on every read.
- **Giving each test its own twin exposed a second lock.** modernc's libc takes one process-wide mutex on every `malloc` and `free`, and most allocations come from SQLite parsing statements. Per-entity twins alone were slower (151 s), because they all queued on that mutex.
- **gqlgen and the field gate.** gqlgen resolves each field in a goroutine, and the field gate runs them one at a time. The mutex profile put 88% of the delay in the gate. That is why more Ps only made things slower.
- **Associations were recomputed for every row.** `authorAssociation` read the owner, members, collaborators, committer emails (a recursive CTE over the default branch's history) and openers for every row of a page. That was about a fifth of the serial CPU.

**What changed.** No coverage was dropped from the full run.

- **Requests are served in process** (`harness_test.go`): `httptest.NewRequest` into a recorder, given to `server.New`'s handler. Routing, authentication, faults, rate limits and both APIs still run. Only the socket is gone. This took the base world from 63 s to 45 s.
- **Read statements are prepared once** (`internal/projection/stmts.go`). `Projection.Read` returns a `stmtCache` that prepares each statement the first time it runs and keeps it, up to 2048. A statement that won't prepare runs as before, so its error is unchanged. The cache is closed with the projection and on `Rebuild`. This took the base world to 17 s and the package to 59 s. It speeds up the twin itself, not only the tests.
- **Associations are read once per read** (`prproj/read_assoc.go`). The owner, member and collaborator sets are memoised per repository in the read's `env`. Committer emails and openers are read lazily, only when an author gets that far down the rules. The answers are unchanged, and the rules still apply in the same order. Serial CPU fell from 87 s to 74 s, and the package to 46 s.
- **A pool of twins** (`twins` in `harness_test.go`). Each comparison (an entity, or an entity after step n) runs in its own parallel subtest on a borrowed twin at step n. The pool lends an idle twin, or brings forward the furthest idle one behind it by making the steps it lacks, or builds a new one. A comparison only reads, so a returned twin is as good as new. `checkThrough` (`agreement_test.go`) replaces the per-step loops of both change tests, and each step's own checks (`then`) run on a pooled twin too. This took the package to 40 s.
- **`TestMain` caps the package at 6 Ps** (`main_test.go`), because of the allocator lock and the gate. Under `-short` the package scales with `-cpu` as follows: 2 → 23 s, 3 → 18.8 s, 4 → 17.0 s, 6 → 17.0 s, 8 → 19.1 s, 18 → 22 s. With the cap, the full run is 30 s and `-short` is 17 to 18.5 s.
- **Tried and dropped:**
  - Splitting each entity's variants and page sizes into subtests of their own was slower (36 s against 27 s).
  - A spinning gate lock was worse (206 s of system time).

**Sampling under `-short` (in `mise run check`).** Sampling was needed to get `check` well under 30 s with headroom, so `mise.toml`'s check line is now `go test -short ./...`, and `verify` still runs everything.

- **What runs.** After each change, `checkThrough` compares every entity at every step, as the entity's first allowed viewer (the owner, for most) plus a sample of the others. The base world is always compared in full, because a declared difference that never fires is only stale over the whole matrix.
- **How the sample is drawn.** `sampleViewers` shuffles the entity's other viewer kinds with `rng.New(seed).Fork(entity)` and deals them round-robin over the steps, ceil(k/n) per step. Every entity, viewer kind and step is therefore covered at least once. `TestSampleCoversEveryViewerAndStep` checks this over several seeds and step counts.
- **Replaying a failure.** The seed comes from `-agreement.seed` (default 1). The test logs it, along with each step's viewers. `go test -short -run TestAgreementUnderChange ./internal/github/agreement/ -agreement.seed=N` replays it.
- **Side effect.** `-short` also skips fidelity's `TestReplay` and `TestReplayScriptedFault` in `check` (about 3 s). They still run in `verify` and in `mise run fidelity`.

**The mutation check.** I changed `set("archived", r.Archived)` to `set("archived", false)` in `internal/github/rest/rep_repo.go`, ran `mise run check`, and then reverted the change.

- `check` failed. `TestAgreementUnderChange` disagreed on `installation_repositories` (as the app installation), `repository` (as the owner, `acme/billing`) and `organization_repositories` (as the owner).
- Before the owner was in every step, the sample caught the mutation on only one entity. That is why the first viewer is always included.
- The result is recorded in the mutation-check backlog card.

**`internal/gitmodel`: 43 s to 12.3 s.**

- The oracle tests that compare with real git now run in parallel (`t.Parallel`).
- The three random-case tests (`TestLineCountsMatchGit`, `TestLineMergeMatchesGit`, `TestDiffAndPatchMatchGit`) build their cases first from the same rng stream, in the same order, so the cases are unchanged. They then check the cases in 16 parallel chunks (`inChunks`), and count coverage after all chunks finish. Each round of `TestDiffAndPatchMatchGit` gets its own repository.

**Verified.**

- `mise run verify` passes, in 64 s wall with its codegen cached (card 054). Its `go test ./...` runs the full matrix alongside every other package, and there the agreement package takes 44 s, `gitmodel` 24 s and `gitserve` 25 s.
- The agreement package passes under `-race -short` (217 s), as do `server`, `projection/...`, `twin` and `graphql` under `-race`.

**Backlog.** [Twin read hotspots](../backlog/twin-read-hotspots.md) lists what is left:

- a per-request memo for `ReviewCommentByID` (about 11% of serial CPU);
- gqlgen's goroutine per field (`worker_limit`, after card 054);
- a statement cache on the write side, which needs a wrapping driver;
- the cost of REST's `decodeInto` (about 10%);
- the modernc allocator lock.
