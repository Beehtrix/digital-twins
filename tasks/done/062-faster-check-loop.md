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

## Outcome

Done 2026-12-03. **The machine was never quiet:** cards 057 and 061 ran heavy tests alongside, at a load average of 18 to 37 on 18 cores, mostly about 30. So every wall time below is noisy. Each "before" was measured back to back with its "after", on a copy of `main` at 175704f (`git archive` into a scratch directory) against this branch, with the same one-line edit to `internal/github/rest/rep_repo.go`, the method of `notes/agreement-suite-plan/bench.sh`. CPU time (user plus system) is the steadier measure.

**After the one-line edit, `go test -short ./...`** (two pairs):

|                      | Before (main)  | After          |
| -------------------- | -------------- | -------------- |
| wall                 | 32.4 s, 28.4 s | 28.4 s, 21.4 s |
| CPU                  | 190 s, 179 s   | 158 s, 146 s   |
| `agreement`          | 30.8 s, 26.8 s | 26.7 s, 19.8 s |
| `gitserve`           | 14.5 s, 14.4 s | 5.7 s, 5.3 s   |
| `rest`               | 10.4 s, 10.1 s | 8.3 s, 7.8 s   |
| `cmd/github-twin`    | 6.6 s, 6.6 s   | 8.3 s, 7.8 s   |
| `world`              | 3.7 s, 3.6 s   | 3.1 s, 3.3 s   |
| `server`, `fidelity` | about 2 s each | about 2 s each |

The packages it re-runs are agreement, gitserve, rest, cmd/github-twin, world, server, fidelity and the root. **The critical path is the agreement package**, before and after: the rest finish well inside it, and the wall time is agreement plus about 2 s of linking. Before, gitserve was second at 14 to 29 s; now nothing else takes more than 9 s. So the 30 s goal is met at load 18 to 25 (21 to 28 s), and what is left above it is agreement, which cards 058 to 060 own. The full `go test ./...` after the edit went from 42.0 s and 74.7 s to 61.4 s and 63.5 s wall, with load jumping to 37 during one of them, so it shows only noise. Its CPU went from 252 s and 308 s to 246 s and 253 s.

**Every package, uncached, `-short`** (wall and CPU of each test binary, two pairs, load 22 to 29):

| Package                 | Before: wall, CPU        | After: wall, CPU        |
| ----------------------- | ------------------------ | ----------------------- |
| `github/agreement`      | 49.3 s, 124 s; 35.1, 109 | 36.5 s, 101 s; 28.5, 91 |
| `gitmodel`              | 32.6 s, 53 s; 27.5, 50   | 31.5 s, 52 s; 24.5, 48  |
| `projection/prproj`     | 15.7 s, 24 s; 12.9, 25   | 11.8 s, 21 s; 10.0, 23  |
| `github/graphql`        | 11.4 s, 23 s; 9.5, 25    | 9.9 s, 20 s; 7.5, 20    |
| `github/rest`           | 15.5 s, 22 s; 13.4, 24   | 11.3 s, 18 s; 8.7, 16   |
| `cmd/github-twin`       | 13.7 s, 16 s; 13.2, 16   | 14.1 s, 16 s; 12.6, 14  |
| `github/gitserve`       | 29.6 s, 13 s; 27.4, 12   | 8.4 s, 10 s; 7.7, 10    |
| `world`                 | 5.7 s, 7.6 s; 4.4, 7.4   | 4.5 s, 6.2 s; 3.0, 5.8  |
| all packages, total CPU | 288 s; 275 s             | 250 s; 235 s            |

**`mise run check`'s other steps, after the edit:** `golangci-lint run` on the changed packages took 3.3 s and 3.6 s wall at load 35, `golangci-lint fmt --diff` 0.3 s and `oxfmt --check` 0.2 s. That is about a tenth of the loop, so lint isn't worth changing. If it ever grows, mise could run it alongside the tests rather than after them. The whole `mise run check` took 41 s at load 34, against the tech lead's 29 s on a quiet machine, so I can't compare it.

**What the profiles showed.**

- **Building twins was most of every package's CPU** except agreement's. The share of each package's serial CPU (`-cpu 1 -cpuprofile`) in `twin.New` was 70% in graphql, 59% in rest, 52% in world and 41% in server. A base world twin took 60 to 80 ms. A third of that was SQLite parsing the tick's statements again on every call, and about 17% was the runtime's `madvise` from heap churn.
- **gitserve was waiting, not working:** 27 s wall for 12 s CPU. Its tests ran one after another, and each compared commit cost two to four `git` processes (`cat-file -e`, `log -1`, `symbolic-ref`): 343 `git` runs in all.
- **In agreement's serial profile** (43 s CPU), `ReviewCommentByID` was 11%, `rest.decodeInto` 11% (`diffJSON` 2.6 s, nested `json.Marshal` 2.0 s), `twin.New` 9% and `Projection.Read`'s read-clock `UPDATE` about 5%.
- **gqlgen's `worker_limit`** only limits list elements, not fields. I built agreement with `worker_limit: 1` (the generated constant changed by hand, for the trial only) and ran it against the current code in two pairs. CPU was 102/94 s before and 97/101 s with the limit, and wall 37/38 s before and 41/40 s with it: no difference. So I didn't set it or regenerate.

**What changed, and how each keeps coverage.** No test was removed or sampled.

- **The projection's connection keeps its statements** (`internal/projection/conn.go`). `projection.open` uses `sql.OpenDB` with a connector that wraps modernc's driver. The wrapped connection's `ExecContext` and `QueryContext` (which is what every `*sql.Tx` and `*sql.DB` call reaches) take an idle prepared statement for the text, or prepare one. They give it back when the run ends or the rows close. A statement whose rows are still open isn't reused, so a nested query of the same text gets one of its own, and one that failed is closed, not kept. Everything else is modernc's, forwarded, and `stmts.go` is unchanged.
  - Why the answers are unchanged: modernc's own `ExecContext` is prepare, the statement's `exec`, then close, so this is the same code without the parse.
  - Tests: `TestKeptStatementsArePreparedOnce`, `TestNestedQueriesOfOneText`, `TestKeptStatementErrorsAreTheDrivers` (errors match a plain modernc connection) and `TestDriverIsModerncs`, which fails if a modernc upgrade adds an interface the wrapper would hide.
  - Effect: parsing went from 31% to 5% of building a twin, and a twin's build CPU fell about 40% in paired benchmarks.
  - It also covers what the hotspots card called the write-side statement cache.
- **A per-request memo for `ReviewCommentByID`** (`prproj/memo.go`). The GraphQL handler puts a `prproj.Memo` in each request's context. A comment read again is returned from the memo only under the same `Projection.ReadState`: the last event applied, the read clock, the viewer and the ID. So it matches a fresh read even when a wall clock releases an event, or moves, mid-request. Only successes are kept. The memo dies with the request, so each request still makes every read once, which keeps card 060's per-request traces whole.
  - Tests: `TestMemoAnswersAsAFreshRead` compares the memo with fresh reads in the same state, after an edit event, after the clock moves, and for a viewer who can't see the comment. Making the key ignore the state fails it.
  - Effect: `ReviewCommentByID` left the top of the agreement profile.
- **The read clock is written only when it moves** (`Projection.Read`). The value is reset with the database on `Rebuild`. `TestReadNowFollowsEveryRead` covers repeated, forward and backward moments and a `Rebuild`, and it fails without the reset.
- **REST's representation check is cheaper, with the same answers** (`rest/rep.go`).
  - `obj.MarshalJSON` writes nested objs and `[]*obj` into one buffer, where encoding/json checked and compacted each level again at every level above it. The bytes are identical, and on any encoding error it falls back to the old per-value path, so the error text is unchanged too (`TestObjEncodesAsEachValueDoes`).
  - `diffJSON` first compares the two documents' RFC 8785 canonical forms (`jsontext.Value.Canonicalize`). That says "same" only where `json.Unmarshal` plus `reflect.DeepEqual` would, and leaves every other case to the old comparison. The canonical form rejects duplicate names and invalid UTF-8. Numbers past float64's range canonicalise to the largest float64 where Unmarshal fails, so a document holding that value goes to the old path. `TestSameJSONOnlyWhenUnmarshalAgrees` covers these cases.
  - Nothing tested a mismatch before, so I added `TestDecodeIntoFailsOnWhatTheTypeChanges`.
  - The comparison is about twice as fast with a tenth of the allocations, on a 16 KB pull request body. `decodeInto` went from 11% to 8% of agreement's serial CPU.
- **gitserve's tests** (`gitserve_test.go`) still clone through the whole server and use REST and GraphQL as the oracle: not linking the server would drop the API agreement, which is the point of `TestCloneAgreesWithAPIs`.
  - Every test and every `TestWhoMayClone` case runs in parallel. Each repository of `TestCloneAgreesWithAPIs` is checked in a parallel subtest on the shared server. The "at least 30 and 4 commits compared" checks moved to a cleanup that runs after the subtests.
  - Commits are checked in two `git` runs per clone instead of two to four per commit: `cat-file --batch-check` with `<sha>^{commit}` (what `cat-file -e` asked) and `log --no-walk=unsorted` with the same format `readCommit` uses. The same comparisons and error messages are made.
  - `git` runs fell from 343 to 154. Mutating a GraphQL message, a REST date, a `base.sha` and a merge commit SHA in the test still failed it, with 46, 36, 21 and 10 errors.
- `mise run verify` passes. The touched packages (`projection/...`, `twin`, `server`, `rest`) pass under `-race -short`.

**Not done, and why.**

- `gitmodel` is now the slowest package after agreement in an uncached run (25 to 33 s wall, about 50 s CPU, mostly system time forking `git` for its oracle tests). It re-runs only when gitmodel changes (6 of the last 40 commits), and isn't in this edit's loop.
- `cmd/github-twin` is about 15 s of CPU, mostly the 9 viewers' gh processes, one command after another within each viewer. Those are the coverage, and the package isn't on the critical path.
- [Twin read hotspots](../backlog/twin-read-hotspots.md) is rewritten with what is left:
  - gqlgen's goroutine per field, with the `worker_limit` trial result;
  - GC and heap churn, about 18%;
  - reading a pull request;
  - the rest of `decodeInto`;
  - the allocator lock;
  - the schema made twice per twin.

**For later cards.**

- Card 060's read tracing goes in `stmts.go`, which this card left alone. Two things to know:
  - `Projection.Read` no longer runs the read-clock `UPDATE` when the clock hasn't moved;
  - a memoised `ReviewCommentByID` makes no reads the second time in a request.
- Cards 058 to 060 will see the agreement package about 17% cheaper in CPU from the twin changes alone, so their "before" numbers should be taken after rebasing on this card.
