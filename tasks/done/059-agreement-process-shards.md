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

- [x] The agreement packages, run together, take about a third of 058's wall time or less, for the same request count.
- [x] `mise run mutants` passes with the same scores as after 058.
- [x] The shard-membership test fails when an entity is left out (show it, then revert).

## Outcome

Done 2026-12-03. The agreement suite is nine test packages, which `go test` runs as processes side by side. The packages alone take 5.7 s in full and 3.8 s under `-short`, against 058's 20.6 s and 14.3 s (3.6× and 3.8×). They make the same comparisons, ask for the same requests and send 25 more. `mise run mutants` writes a byte-identical `scores.txt` and passes, in 8m37s, down from 39 minutes. See [api-agreement.md](../../docs/api-agreement.md) ("Shards") and [mutation.md](../../docs/mutation.md).

**The layout.**

- `internal/github/agreement` holds the harness as non-test code, so every package shares it without symlinks: the env and pool, memo, model, columns, entities, differences, steps, recorder and counter.
  - Its own tests are the checks that need every entity or compare none: the coverage tests, `TestEveryEntityIsInOneShard`, the sample and step-actor tests, the memo test, the bump rules, node IDs, the anonymous refusal and rate limits.
  - It also runs each change step's own `then` checks, once, as `TestAgreementUnderChange/what_each_change_shows/...` and its clock twin. The names are unchanged, so the scorer's notes read the same.
- `shards/<name>` (`org`, `pulls`, `pull`, `reviews`, `reviewcomments`, `comments`, `issues`, `pullparts`) each have one 17-line test file. It runs `TestBaseWorldAgrees`, `TestAgreementUnderChange`, `TestAgreementAtTheSameClockTime` and `TestRESTVersionsAgree` on the entities `shards.go` gives the shard, through `agreement.Main(m, "<name>")` and the four exported entry points.
  - An entity is compared whole in one shard, so its base-world verdicts (a stale difference, an unmapped key) are unchanged.
- The cell format moved to `internal/github/agreement/cellfile`, so `scripts/mutants` doesn't link the suite (nor register its flags).

**How it is balanced.**

- **Measured costs.** I measured each entity's serial cost (`-cpu 1 -parallel 1 -v`, per subtest, full and `-short`). The biggest, `repository pull requests` (4.4 s full, 3.6 s short), is a shard alone and sets the size. The other entities are dealt to about 4.5 to 5 s each.
- **Shared requests stay together.** Entities that send the same requests share a shard:
  - a pull request, its labels and its assignees (`GET /pulls/{n}`);
  - the reviews, the reviews by ID and the comments of each review (the same review list, and the same GraphQL query);
  - the review comments, each by ID and their reactions;
  - the issue comments, each by ID and their reactions;
  - the repository's labels and each label by name.
- **Result.** Of 058's 74,555 memo hits, the shards keep all but 25.
- **Measured again inside the shards** (serial, full / short): org 5.1 / 2.9, pulls 4.1 / 3.4, pull 4.8 / 2.9, reviews 4.6 / 2.8, reviewcomments 4.8 / 3.2, comments 5.2 / 3.3, issues 4.6 / 3.1, pullparts 5.1 / 3.1, and the whole-suite package 1.4 / 1.4. That is 40.3 s of serial CPU in full, against 38.9 s for 058's one package. The comments in `shards.go` record these numbers.
- **Parallel subtests.** With go test's default `-parallel` (18), `org`, with 22 entities, was the straggler: every comparison running at once builds a twin of its own. `Main` now sets `-parallel` to twice the Ps unless it is given. That took org from 6.2 s to 5.3 s in full, and the CPU spent from 84 s to 79 s.

**How many Ps per process.** Eight shards plus the whole-suite package ran as prebuilt binaries all at once, two passes each (wall and CPU, `-parallel` = 2P), at load 7 to 18:

| P per process                      | full                  | `-short`              |
| ---------------------------------- | --------------------- | --------------------- |
| 1                                  | 7.1, 7.2 s (54 s CPU) | 4.6, 4.6 s (36 s)     |
| **2**                              | **5.7, 5.8 s (81 s)** | **3.8, 3.8 s (55 s)** |
| 3                                  | 6.0, 6.0 s (96 s)     | 4.0, 4.1 s (64 s)     |
| 4                                  | 6.3, 6.4 s (103 s)    | 4.2, 4.5 s (70 s)     |
| 6 (with go test's own `-parallel`) | 7.4, 7.6 s (117 s)    | 5.3, 5.8 s (84 s)     |

I also ran `bench.sh` (in a scratch copy) with the cap at 1, 2 and 3, back to back. `go test ./...` after the edit took 9.7 s, 8.0 s and 8.1 s; `-short` took 6.9 s, 6.2 s and 6.4 s; the agreement packages took 9.3 s, 7.8 s and 8.0 s. So `maxProcs` is 2. One P leaves cores idle at the end, and more than 2 only spends CPU on the locks.

**Timings after the one-line edit** (`bench.sh`, the rows in `bench-results.txt`). "Before" is 058, run on this branch before any change at 18:21, with load 4 before it started. Each `load` below is the 1-minute average at the end of a step, and most of it is the run itself.

|  | 058 | 059, trial pass (P = 2) | 059, final passes |
| --- | --- | --- | --- |
| `go test ./...` (full) | 26.8 s | 8.0 s | 10.2, 12.7, 12.6, 12.9, 12.6 s |
| `go test -short ./...` | 20.5 s | 6.2 s | 9.5, 11.0, 10.5, 10.8, 10.6 s |
| the agreement packages, full | 23.7 s | 7.8 s | 8.1, 8.2, 8.2, 8.2, 8.1 s |
| `mise run check` | 22.5 s | (failed on lint, then fixed) | 11.3, 13.0, 13.0, 12.7, 15.5 s (the last failed: see below) |

- **Why the final passes are slower than the trial.** They ran right after the 8½-minute mutants run, at 1,400% CPU, and back to back, at load 16 to 23. The trial ran on a cool machine.
- **Which pass is official.** The official "059 branch" row is the first final pass. The other four used a scratch copy of `bench.sh` that shifts the edit by 10, 20, 30, 40 and 50 more lines (one of those passes isn't in the table: its full run failed, see below). A repeat of the official script hits go test's cache, because it makes the same edits, so I deleted the two cached repeats it appended.
- **The critical path.** In `go test -short ./...` the shards take about 7.5 to 8.5 s each, against 3.8 s alone. Running beside them, `rest` takes 9.0 s and `cmd/github-twin` 8.8 s. So agreement is no longer the one long pole: at this size the loop is bound by total CPU (about 130 s after the edit) and by linking nine 80 MB test binaries.
- **The cache.** A second `go test ./internal/github/agreement/...`, full or `-short`, prints `(cached)` for every package, so 058's cache-key fix holds.

**Requests** (`AGREEMENT_STATS=DIR`, summed over the nine packages):

| Run           | Requests | REST    | GraphQL | Control | Memo   | Asked for |
| ------------- | -------- | ------- | ------- | ------- | ------ | --------- |
| full, 058     | 205,479  | 124,157 | 80,643  | 679     | 74,555 | 279,355   |
| full, 059     | 205,838  | 124,182 | 80,643  | 1,013   | 74,530 | 279,355   |
| `-short`, 058 | 114,278  | 74,588  | 39,093  | 597     | 34,835 | 148,516   |
| `-short`, 059 | 114,704  | 74,608  | 39,093  | 1,003   | 34,815 | 148,516   |

- Asked for is REST plus GraphQL plus memo, which is the same. The memo loses 25 hits (20 under `-short`) to the shard boundaries, and those become REST requests.
- Control rises by about 400: each package's pools build twins and make the steps themselves, and the whole-suite package makes them again for the `then` checks.
- The ~5.5k cross-entity hits 058 warned about are kept, because of how the shards were dealt.

**`mise run mutants`** (`-j 2`, the new default: `NumCPU/9`, since one run is now the nine processes, about 9 cores between them). Each run took 29 to 32 s, and all 34 took 8m37s, at load up to 54. The baseline alone took 19 s. `scores.txt` is byte-identical to 058's:

```
Killed of 30 realistic: exhaustive 27, verify 27, check at seed 1 27, check over 200 seeds 27.0 expected
Killed of 3 adversarial: exhaustive 3, verify 2, check at seed 1 2, check over 200 seeds 2.0 expected
Requests after a change: exhaustive 726325, verify 196963, check at seed 1 66124 (the base world, 55045, runs whole in every tier)
The exhaustive matrix is 309268 cells.
```

The rows are 058's (`scores.txt`), and the gate passes.

How the harness changed:

- `-agreement.cells` is now a directory: each package writes `DIR/<package>.jsonl` with its name in the meta line.
- `runOne` runs `go test ./internal/github/agreement/...`, and fails a run as unbuilt if any package that `go list` lists wrote no file.
- The scorer reads every file in `<id>.cells/`.
- `AGREEMENT_STATS` likewise takes `1` (each package prints) or a directory (`DIR/<package>.txt`, first line the totals).

**The membership test, shown failing.** I took `"viewer"` out of `org` and added `"pull request files"` to `pullparts` as well as `issues`:

```
--- FAIL: TestEveryEntityIsInOneShard (0.00s)
    shards_test.go:31: entity "viewer" is in no shard, so nothing compares it: add it to one in shards.go
    shards_test.go:34: entity "pull request files" is in 2 shards (issues, pullparts): it must be in one
```

`shards/org` passed with `viewer` missing, which is why the test is needed. I reverted the change. The test also fails on a shard without a `shards/<name>` package, a package that doesn't call `agreement.Main(m, "<name>")`, a directory under `shards/` that is no shard, and a name that is no entity.

**Lint.** The harness is now non-test code, so `goconst` would have flagged 145 repeated literals. `.golangci.yml` extends the agreement directory's exclusion to `goconst`, with the reason: test code in non-test files, which spells out GitHub's values as the tests do. Nothing else needed changing.

**Verified.** `mise run verify` passes.

**Caveats.**

- **A flaky gh test, more likely now.** Twice in about 25 loaded runs of `go test ./...` (one full run in a benchmark pass, and one `mise run check`), `cmd/github-twin`'s `TestGhCLI` failed with `the twin: shut down: context deadline exceeded`. I caught it by looping `TWIN_GH_REQUIRED=1 go test -count=1 -short ./...` (the third run failed).
  - It isn't this card's code. The binary gives `http.Server.Shutdown` 5 s, and `Shutdown` waits up to 5 s for a connection gh opened but hasn't used yet.
  - The suite's nine processes now load the machine harder at their peak, so it fires more often.
  - The backlog idea [gh test shutdown race](../backlog/gh-test-shutdown-race.md) has the cause and the options. Every agreement run passed.
- **The machine wasn't quiet for the final passes.** Load came from my own runs. The trial pass is the cool-machine number, and the final passes are pessimistic.

**For card 060.**

- **Traces have no cross-shard state to share.** Each shard's pool and memo are per process, so the per-step record of verified statements will be per shard too. All twins at a step hold the same data within a shard, so dedup still works there. Across shards, the same statements will be verified up to eight times, about 4 to 5k distinct statements per step per shard at most.
- **The cross-check keeps the cell rule.** Whatever 060 skips, the cell recorder must still write each cell (or mark it skipped) in its shard's file. The scorer already merges the packages.
- **Balance will shift.** Traces skip most change-step work, which is ~60% of each shard's full time, and the base world, which isn't skipped, then dominates. `repository pull requests` is mostly base world (2.0 of its 4.4 s). Re-measure and re-deal `shards.go` after 060, perhaps to fewer shards.
- **The loop is now CPU-bound across packages.** `rest` and `cmd/github-twin` are as long as a shard in `go test -short ./...`. 060's savings show more in CPU and in the agreement packages alone than in wall time.
- **A new domain adds a shard, or several.** `TestEveryEntityIsInOneShard` names every new entity until it is placed.

**Backlog.** [The gh test's shutdown race](../backlog/gh-test-shutdown-race.md), added. [Twin read hotspots](../backlog/twin-read-hotspots.md) still says the agreement package runs best on about 6 Ps. That held for one process; the shards now run 2 each.
