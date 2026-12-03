# 058: Agreement waste and the step-actor sample

Depends on: 057

## Goal

The agreement suite stops making requests that can't learn anything, and `check`'s sample covers what each change step's own actors see. Fewer requests, and the mutation gate shows no loss: `check` kills everything `verify` kills, at every seed tried.

## Context

See [agreement scaling](../../docs/agreement-scaling.md). Measured by branch `inv-measure` (report in `/Users/jack.rose/repos/jay-aye-see-kay/digital-twins/notes/agreement-suite-plan/inv-measure.md`) and branch `inv-sampling`:

- **Repeated requests.** 37% of the base world's requests, and 25% of the change tests', repeat one already made in the same world state. For example: anonymous's stand-in re-sends erin's GraphQL, variants share one query, page-size-1 reads of lists that never paginate, and several entities fetch the same pull request.
- **A step that changes nothing.** `TestAgreementAtTheSameClockTime`'s "a second before" step is 100% unchanged, 12.3k requests. Its `then` assertions are the point; the full re-check isn't.
- **A wrong sampling assumption.** Card 055's `sampleViewers` always includes the entity's first viewer (usually the owner), assuming the owner sees all a change can show. Three mutants (`rest-fork-false`, `gql-fork-false`, `rest-pr-maintainer`) are wrong only for alice in her private fork. `check` kills them at only 20–69% of seeds. Adding each step's actors kills them at every seed, for 11% more requests.
- **An unstable cache key.** The twin pool builds a varying number of twins, so the number of git lookups in the test's log varies, and Go's test cache misses on an unchanged package. Look `git` up once.

## In scope

- **A memo of responses** keyed on the twin's state (the step, or the log position and the clock) and the whole request (method, URL, headers including the token and API version, body).
  - Only within one state, so it can never serve a stale answer.
  - Requests that change state (the control plane) are never memoised. Neither are requests whose answer depends on something a read spends (rate-limit budgets, fault counters): confirm the harness's raised budgets make that a non-issue, or exclude them.
- **The page-size-1 and variant repeats** that are the same request, which the memo covers, plus anything left that is structurally redundant. Don't drop a read that differs in any byte of the request.
- **"A second before":** keep its `then` checks, drop its `checkAll`.
- **Step actors in the `-short` sample.** Take each step's actors from its events: the event's actor and every login its payload names, such as a collaborator's user or a fork's owner. Add them to that step's sampled viewers. Extend `TestSampleCoversEveryViewerAndStep`, or add a test, to pin the rule.
- **`git` looked up once** per test process, so the cache key is stable. Show a second `go test ./internal/github/agreement/` hitting the cache.
- Before and after request counts (057's counter) and timings in the Outcome.

## Out of scope

- Process sharding (card 059) and verified traces (card 060).

## Done when

- [ ] Requests fall by about a quarter or more, full and `-short`, with the counts in the Outcome.
- [ ] `mise run mutants` passes, and `check` kills every mutant `verify` kills at each of at least 20 seeds (report the per-seed table).
- [ ] `go test ./internal/github/agreement/` run twice with nothing changed prints `(cached)` the second time.
