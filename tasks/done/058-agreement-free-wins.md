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

- [x] Requests fall by about a quarter or more, full and `-short`, with the counts in the Outcome.
- [x] `mise run mutants` passes, and `check` kills every mutant `verify` kills at each of at least 20 seeds (report the per-seed table).
- [x] `go test ./internal/github/agreement/` run twice with nothing changed prints `(cached)` the second time.

## Outcome

Done 2026-12-03. `check` kills every mutant `verify` kills at all 200 seeds scored, and so at each of seeds 1 to 20. Requests fall 31% in full and 22% under `-short`: the waste cuts take 24% off `-short`, and the step actors put back 3%. The agreement package takes 30% less wall time in full and 21% less under `-short`. A second `go test ./internal/github/agreement/` prints `(cached)`. See [api-agreement.md](../../docs/api-agreement.md) (the memo, `-short`, how it runs) and [mutation.md](../../docs/mutation.md) (how the recorder stays true, and the counts).

**Requests** (`AGREEMENT_STATS`). The "before" counts were taken on this branch before any change, on 057 rebased on 061 and 062, so they include 061's 12 viewers, `Link` targets and conditions. "Memo" counts the reads the memo answered. They are not requests: the server never sees them.

| Run | Before | After | Change | Memo |
| --- | --- | --- | --- | --- |
| full | 296,888 (REST 174,123, GraphQL 122,095, control 670) | 205,479 (124,157, 80,643, 679) | −30.8% | 74,555 |
| `-short` | 145,812 (91,685, 53,462, 665) | 114,278 (74,588, 39,093, 597) | −21.6% | 34,835 |

| Test, full                        | Before         | After                       |
| --------------------------------- | -------------- | --------------------------- |
| `TestAgreementUnderChange`        | 163,460        | 121,713                     |
| `TestBaseWorldAgrees`             | 55,046         | 34,644 (−37%)               |
| `TestAgreementAtTheSameClockTime` | 50,957         | 25,720                      |
| `TestRESTVersionsAgree`           | 23,844         | 19,810                      |
| a change step                     | 15.8k to 17.1k | 11.7k to 12.9k (−26%)       |
| "a second before"                 | 16,908         | 15 (only its `then` checks) |

- **`-short` is short of a quarter.** That is the step-actor rule. A build without the actors (for the measurement only) counted about 110.7k `-short` requests, which is −24%. The actors add about 3,600 requests, because they add a viewer at 4 of the 10 change steps.
- **The clock test also costs more per compared step under `-short`.** It now deals its 11 other viewer kinds over 2 compared steps, not 3, so 7 viewers are compared per step instead of 5. Every kind must still be compared once.
- In the base world, all of what is left is distinct requests. That includes the page-size-1 reads of real lists and the `Link` targets, which differ from the first page's URL by a byte (`?page=1&per_page=1`).

**Timings.** Each measurement is the test binary run back to back on the same machine, two pairs, at load 7 to 9. Pass 1 and pass 2:

| Run      | Before: wall, user CPU       | After: wall, user CPU      |
| -------- | ---------------------------- | -------------------------- |
| full     | 29.9 s, 133 s; 29.8 s, 133 s | 20.6 s, 92 s; 21.0 s, 93 s |
| `-short` | 18.7 s, 80 s; 18.5 s, 79 s   | 15.0 s, 62 s; 14.3 s, 59 s |

**What was built.**

- **The memo** (`internal/github/agreement/memo_test.go`, wired into `client.send` and the pool in `harness_test.go`).
  - **Key and scope.** It is keyed on the whole request: method, path and query, token, API version and body. It holds one state: the pool keeps a memo per number of steps made. `borrow` takes the twin's memo away while it makes its steps, and gives it the memo of its new state after. All of a pool's twins after n steps are in the same state, because the same events are appended on the same manual clock. `TestRESTVersionsAgree` gets a memo once its clock has moved.
  - **What is never memoised.** A request that could change the state (anything but a GET or a GraphQL query) fails the test on a twin with a memo. The control plane is never memoised, and neither are reads of the budget (`GET /rate_limit`, GraphQL `rateLimit`).
  - **Budgets and faults.** The harness's `ratelimit.Raised(1<<30)` means no read is refused for lack of budget, and no agreement test scripts a fault. The headers that report spending (`X-RateLimit-*`, `X-GitHub-Request-Id`) differ between twins of a state, and only `Link` is read from headers. So nothing a read spends changes what is compared.
  - **Exact counts.** The first caller sends a request and any concurrent caller of the same request waits for its answer, so counts are exact run to run.
  - **Fresh copies.** Each caller gets the bytes decoded afresh, so no caller sees another's changes.
  - **Test.** `TestMemoAnswersAsTheServerDoes` compares memoised answers (status, body, `Link`), asked twice, with a twin that has no memo. It also pins which requests are memoised and which change state.
- **Page-size-1 and variant repeats.** The memo covers these: the requests are the same bytes. Nothing that differs in any byte was dropped.
- **"A second before"** is `thenOnly`: its `then` checks run, and its `checkAll` doesn't. Steps are now data (`step{events, advance, then, thenOnly}`), and the two change tests' lists are `underChangeSteps()` and `sameClockSteps()`.
- **Step actors.** `step.actors()` collects the viewers a step's events name: each event's actor, and every payload string that is a viewer's login or an `owner/name` whose owner is one. `sampleViewers` adds them to the step's sample, deals the others over the compared steps only, and gives a `thenOnly` step an empty sample.
  - `TestSampleCoversEveryViewerAndStep` now runs on the real step lists and on synthetic ones that include a `thenOnly` step. It requires the first viewer and the actors at every compared step, and nothing at a `thenOnly` step.
  - `TestStepActorsAreWhoTheEventsName` pins the actors of all 13 steps: frank for the grant, bob for the removal, alice for the fork and the pull request from it, owen for the rest. zed is no viewer.
- **`git` looked up once per process** (`gitserve.gitPath`, a `sync.OnceValue`). Before, the test log of two full runs had 82 and 80 `stat` lines for git (one per server the pool built). After, it has one. `go test ./internal/github/agreement/` ran in 56.7 s and then printed `ok ... (cached)`. Later, `mise run verify` also got the cached result.

**How the scores stay true** (the rule in mutation.md).

- **The memo** returns the bytes the server gave, so every comparison and every cell still runs. A cell's `Requests` counts what it asked for, memo hits included, so the recorded costs and `scores.txt` don't depend on which cells ran first. The tier costs in `scores.txt` are therefore requests asked for, not requests served.
- **A `thenOnly` step** is compared only under `-agreement.exhaustive`. Its cells (22,562 in the baseline) are recorded with `verify` false, so neither `verify` nor `check` is credited with them.
- **The step actors** are inside `sampleViewers`, which `-agreement.samples` records through the same closure `checkThrough` uses. The baseline's samples show them: frank at UnderChange step 3, bob at 4, alice at 8 and 9.

**`mise run mutants`** (`-j 3`, 38m53s at a load average of 20 to 71 from other agents, about 120 to 150 s a run). The exhaustive matrix is now 309,268 cells (250,248 at 057, before 061's personas).

The first run failed the gate in two ways:

- **Expected:** four listed gaps are now killed: `rest-merge-methods-admin`, `rest-permissions-maintain`, `rest-link-last` and `proj-membership-self`. I took their `gap` out of `mutants.go`, with the three gap constants only they used. 061's other two (`proj-fork-count-public`, `proj-shared-private-fork`) are still gaps for the agreement package: 061 kills them in `orgproj`, which the harness doesn't run.
- **Not expected:** `rest-needs-push-readers` now survives the exhaustive matrix. This is 061's doing, not this card's. I ran it on an untouched copy of this branch's base (6facdb9) and it survives there too.
  - **Why.** The mutant gives a reader of a private repository 403 where GitHub gives 404. That is GraphQL's `FORBIDDEN`, so the APIs agree. At 057 it was killed only because `restHidesBelowPush` then went stale. 061's tom (triage on private `acme/ops`) keeps that difference in use.
  - **What kills it.** The rest package's own tests: `TestCollaborators`, `TestCollaboratorPermission` and `TestRepositoryInvitation`.
  - **What I did.** I listed it as a known gap (`gapAgreesWithGraphQL`) and re-scored (`mise run mutants -- -score`; a gap changes only the scoring). The gate passes.

```
Killed of 30 realistic: exhaustive 27, verify 27, check at seed 1 27, check over 200 seeds 27.0 expected
Killed of 3 adversarial: exhaustive 3, verify 2, check at seed 1 2, check over 200 seeds 2.0 expected

mutant                            class        exhaustive  verify  check s=1  check 200 seeds  failing cells
rest-archived-false               rest         K           K       K          100.0%           UnderChange:10; 3 viewer kinds
rest-archived-readers             rest         K           K       K          100.0%           UnderChange:10; app installation
rest-fork-false                   rest         K           K       K          100.0%           UnderChange:08 UnderChange:09 UnderChange:10; member with a public membership
rest-link-last                    rest         K           K       K          100.0%           base world
rest-merge-methods-admin          rest         K           K       K          100.0%           base world
rest-needs-push-readers           rest         -           -       -            0.0%           none
rest-org-location                 rest         K           K       K          100.0%           UnderChange:07 UnderChange:08 UnderChange:09 UnderChange:10; 12 viewer kinds
rest-page-offset                  rest         K           K       K          100.0%           base world
rest-permissions-maintain         rest         K           K       K          100.0%           base world
rest-pr-maintainer                rest         K           K       K          100.0%           UnderChange:09 UnderChange:10; member with a public membership
rest-pr-updated                   rest         K           K       K          100.0%           base world
rest-private-readers              rest         K           K       K          100.0%           base world
rest-review-association           rest         K           K       K          100.0%           base world
gql-archived-false                graphql      K           K       K          100.0%           UnderChange:10; 3 viewer kinds
gql-archived-readers              graphql      K           K       K          100.0%           UnderChange:10; app installation
gql-association                   graphql      K           K       K          100.0%           base world
gql-can-administer-write          graphql      K           K       K          100.0%           base world
gql-cross-repo-private            graphql      K           K       K          100.0%           UnderChange:09 UnderChange:10; member with a public membership
gql-fork-false                    graphql      K           K       K          100.0%           UnderChange:08 UnderChange:09 UnderChange:10; member with a public membership
gql-org-updated                   graphql      K           K       K          100.0%           base world
gql-pageinfo-stop                 graphql      K           K       K          100.0%           base world
gql-permission-write-read         graphql      K           K       K          100.0%           base world
gql-reactions-total-page          graphql      K           K       K          100.0%           base world
proj-check-member-pending         proj-rest    K           K       K          100.0%           base world
proj-installation-order           proj-rest    K           K       K          100.0%           base world
proj-membership-self              proj-rest    K           K       K          100.0%           base world
proj-viewer-repos-pending         proj-rest    K           K       K          100.0%           base world
proj-fork-count-public            proj-shared  -           -       -            0.0%           none
proj-shared-private-fork          proj-shared  -           -       -            0.0%           none
proj-tiebreak-asc                 proj-shared  K           K       K          100.0%           base world
adv-gql-location-members          adversarial  K           K       K          100.0%           UnderChange:07 UnderChange:08 UnderChange:09 UnderChange:10; 6 viewer kinds
adv-rest-location-members         adversarial  K           K       K          100.0%           UnderChange:07 UnderChange:08 UnderChange:09 UnderChange:10; 6 viewer kinds
adv-rest-private-filter-archived  adversarial  K           -       -            0.0%           UnderChange:10; 3 viewer kinds
```

At 057, three mutants were wrong only for alice in her private fork, and `check` killed them at only some seeds: `rest-fork-false` and `gql-fork-false` at 69.0%, `rest-pr-maintainer` at 20.5%. All three are now killed at 100%. Realistic mutants: 22.6 of 24 expected over seeds at 057, now 27.0 of 27.

**Per seed.** The 29 mutants `verify` kills, by `check` at seeds 1 to 20. I recomputed this from `.mutants/` with the scorer's rules: a failed `verify` cell in the seed's sample, or a failure outside the matrix. Every row is the same, and the same holds at all 200 seeds, as the scorer's 100.0% column says:

```
mutant                             1  2  3  4  5  6  7  8  9 10 11 12 13 14 15 16 17 18 19 20
every one of the 29                K  K  K  K  K  K  K  K  K  K  K  K  K  K  K  K  K  K  K  K   20/20 (200/200)
```

The mutants are `adv-gql-location-members`, `adv-rest-location-members`, the 10 killed `gql-*`, `proj-check-member-pending`, `proj-installation-order`, `proj-membership-self`, `proj-tiebreak-asc`, `proj-viewer-repos-pending`, and the 12 killed `rest-*`.

**Caveats.**

- The mutants timings were under heavy load from other agents (up to 71).
- `scripts/mutants/mutants.go`: the tech lead is changing 057's gap list on 057's branch, so expect a small conflict there. This branch drops the four killed gaps and adds `rest-needs-push-readers` as a gap.
- For card 060: the memo removes repeats within a state, so a trace-based skip will see fewer requests per comparison. A memoised read makes no SQL reads at all, so traces should be recorded on the request that was actually served.
- For card 059: the memo is per process and per pool. Sharding entities across processes loses the cross-entity hits, such as several entities reading the same pull request. In the base world those were about 5.5k of the repeats.
