# 057: Agreement meters and a mutation gate

Depends on: none

## Goal

The agreement suite's power and cost are measured, not assumed. A mutation harness scores what each tier catches, and a gate fails when `check` misses a mutant `verify` kills. A request counter reports the suite's size per test, entity and step.

## Context

See [agreement scaling](../../docs/agreement-scaling.md). The prototypes exist on local, never-merged branches; read them with `git show <branch>:<path>`:

- **Mutation harness:** branch `inv-sampling`, commit 15a4544.
  - `scripts/mutants/`, with the mutant list in `mutants.go`.
  - `internal/github/agreement/cells_test.go` and `mutants_score_test.go`.
  - Report: `/Users/jack.rose/repos/jay-aye-see-kay/digital-twins/notes/agreement-suite-plan/inv-sampling.md`.
  - How it works: each mutant is built with `go test -overlay`, so the tree is never edited. It runs once over the exhaustive matrix, which records every comparison cell as passing or failing. Any selection (`check` at a seed, `verify`) is then scored offline by whether it contains a failed cell.
- **Request counter:** branch `inv-measure`, commit ad900c2.
  - `internal/github/agreement/stats_test.go` (`AGREEMENT_STATS`).
  - Report: `notes/agreement-suite-plan/inv-measure.md`, in the same folder as above.

This card folds in [agreement-mutation-check](../backlog/agreement-mutation-check.md).

## In scope

- Port the mutation harness, cleaned up to the repo's lint and error rules.
  - The 33 mutants as the starting list, each with a one-line note of the real bug class it stands for.
  - `mise run mutants` runs them all and prints a table: killed by exhaustive, by `verify`, by `check` at the shipped seed, and `check`'s kill rate over N seeds.
- **The gate:** `mise run mutants` fails if any mutant that `verify` kills survives `check` at the shipped seed.
  - It also records the scores in a checked-in file, so a fall is visible in review.
  - Mutants known to be unkillable (the design gaps card 061 closes) are listed with their reason, and the gate fails if one becomes killable without the list being updated.
- **The request counter:** opt-in (`AGREEMENT_STATS=1`), printing requests per test, entity and step, split by API and page size.
- **Docs.** A section in [api-agreement.md](../../docs/api-agreement.md), or a new `docs/mutation.md` linked from AGENTS.md, covering:
  - how to run it;
  - how to add a mutant;
  - the rule that a card changing what the agreement suite selects, samples or skips runs `mise run mutants` and records the result in its Outcome. Put that rule in AGENTS.md's feedback loop too.

## Out of scope

- Running mutants inside `check` or `verify`. They take minutes, so they stay their own task.
- Changing what `check` samples (card 058).

## Done when

- [ ] `mise run mutants` runs, prints the table and passes at the shipped seed (24 of the 30 realistic mutants killed by `verify`, as measured on 2026-12-03, or better).
- [ ] A deliberately weakened `check` fails the gate. For example, sample one viewer per step and see it fail, then revert.
- [ ] `AGREEMENT_STATS=1 go test ./internal/github/agreement/` prints the counts, and they match `inv-measure`'s: 233,397 full, 107,760 `-short`.

## Outcome

Done 2026-12-03. The mutation harness and the request counter are ported from `inv-sampling` and `inv-measure`, with the scoring rebuilt so that it reads what the suite actually does rather than a copy of its rules. `mise run mutants` passes at the shipped seed: `check` kills 24 of the 30 realistic mutants, as `verify` and the exhaustive matrix do. These are the same scores, and the same per-tier request costs, that `inv-sampling` measured. See [agreement meters](../../docs/mutation.md).

**What was built.**

- **The cell recorder** (`internal/github/agreement/cells_test.go`, with the format in `cells.go`). With `-agreement.cells=FILE`, each cell runs in a subtest of its own on a client of its own. The prototype read `t.Failed()` before and after each comparison. That missed a cell when an earlier cell had already failed its subtest and a read then failed with `t.Errorf`. A subtest per cell avoids that and keeps go test's output small, so the harness parses plain output instead of `-json`. `-agreement.exhaustive` compares every part after every step, and each cell records whether `verify` compares it. `-agreement.samples=N` records the viewers `-short` deals at seeds 1 to N and the shipped seed, from the very closure `checkThrough` samples with. So the scorer reimplements no tier: card 058's step actors will show up in the scores without changes to the scorer. Base-world verdicts run in a `verdict` subtest when recording, so they count as "every tier". The hooks in the existing files are small: `compareOne` becomes `compareCell`, `verdict` becomes `verdictCell`, `check` gets the exhaustive parts, the env gets the step it is at and the client a request count, and `TestMain` opens and closes the files.
- **The harness and gate** (`scripts/mutants`: `main.go` runs, `score.go` scores, `mutants.go` lists). There are 33 mutants, each with a `bug` line naming the class of real bug it stands for, and a `gap` reason for the six known gaps. The gate fails when `check` at the shipped seed misses a mutant `verify` kills, when a listed gap is killed, when an unlisted mutant survives the exhaustive matrix, or when the baseline fails, a mutant's text isn't in its file exactly once, or a run doesn't build. The third rule goes past the card: it makes the gap list exact in both directions. `score_test.go` pins the rules on made-up outcomes. `mise run mutants` writes [`scripts/mutants/scores.txt`](../../scripts/mutants/scores.txt), which has no timings, so it changes only when the scores do. The runs go to `.mutants/`, which git ignores.
- **The request counter** (`stats_test.go`). `AGREEMENT_STATS=1` prints requests by test, by test and step, and by entity, each split by REST, GraphQL and the control plane and by page size. `AGREEMENT_STATS=FILE` writes the same to FILE.
- **Docs.** [docs/mutation.md](../../docs/mutation.md) covers how it works, how to run it, the gate, adding a mutant, the rule for cards and the counter. It is linked from AGENTS.md (docs list and feedback loop, with the rule) and from [api-agreement.md](../../docs/api-agreement.md).

**`mise run mutants`** (`-j 4`, load average 10 to 25 from other agents): **27 to 31 minutes** over two full runs, about 190 to 230 s per run, 34 runs (33 mutants and the baseline). The two runs wrote byte-identical scores files. The baseline's matrix has 250,248 cells, none failing, the same count as the prototype's.

```
Killed of 30 realistic: exhaustive 24, verify 24, check at seed 1 24, check over 200 seeds 22.6 expected
Killed of 3 adversarial: exhaustive 3, verify 2, check at seed 1 2, check over 200 seeds 2.0 expected
Requests after a change: exhaustive 558748, verify 167886, check at seed 1 42281 (the base world, 42198, runs whole in every tier)

mutant                            class        exhaustive  verify  check s=1  check 200 seeds
rest-archived-false               rest         K           K       K          100.0%
rest-archived-readers             rest         K           K       K          100.0%
rest-fork-false                   rest         K           K       K           69.0%
rest-link-last                    rest         -           -       -            0.0%   known gap
rest-merge-methods-admin          rest         -           -       -            0.0%   known gap
rest-needs-push-readers           rest         K           K       K          100.0%
rest-org-location                 rest         K           K       K          100.0%
rest-page-offset                  rest         K           K       K          100.0%
rest-permissions-maintain         rest         -           -       -            0.0%   known gap
rest-pr-maintainer                rest         K           K       K           20.5%
rest-pr-updated                   rest         K           K       K          100.0%
rest-private-readers              rest         K           K       K          100.0%
rest-review-association           rest         K           K       K          100.0%
gql-archived-false                graphql      K           K       K          100.0%
gql-archived-readers              graphql      K           K       K          100.0%
gql-association                   graphql      K           K       K          100.0%
gql-can-administer-write          graphql      K           K       K          100.0%
gql-cross-repo-private            graphql      K           K       K          100.0%
gql-fork-false                    graphql      K           K       K           69.0%
gql-org-updated                   graphql      K           K       K          100.0%
gql-pageinfo-stop                 graphql      K           K       K          100.0%
gql-permission-write-read         graphql      K           K       K          100.0%
gql-reactions-total-page          graphql      K           K       K          100.0%
proj-check-member-pending         proj-rest    K           K       K          100.0%
proj-installation-order           proj-rest    K           K       K          100.0%
proj-membership-self              proj-rest    -           -       -            0.0%   known gap
proj-viewer-repos-pending         proj-rest    K           K       K          100.0%
proj-fork-count-public            proj-shared  -           -       -            0.0%   known gap
proj-shared-private-fork          proj-shared  -           -       -            0.0%   known gap
proj-tiebreak-asc                 proj-shared  K           K       K          100.0%
adv-gql-location-members          adversarial  K           K       K          100.0%
adv-rest-location-members         adversarial  K           K       K          100.0%
adv-rest-private-filter-archived  adversarial  K           -       -            0.0%
```

`scores.txt` has the full table, with where each mutant's failing cells are and the seeds at which `check` misses it.

**A weakened `check` fails the gate.** I changed `sampleViewers` to the owner alone at every step (one viewer per step) and skipped `TestSampleCoversEveryViewerAndStep`, which rightly fails on that sample. The samples come from the baseline, so only the baseline was re-run, into a scratch directory alongside the mutants' runs. `check` at seed 1 fell to 21 realistic and 0 adversarial. The gate failed on `rest-fork-false`, `rest-pr-maintainer`, `gql-fork-false` and both `adv-*-location-members`: `verify` kills them all and `check` misses them. Then I reverted the change.

**Request counts** (`AGREEMENT_STATS`). REST and GraphQL match `inv-measure`'s exactly, and I checked that by re-running that branch. Only the control plane differs. Its count depends on how often the twin pool makes steps, and it varied by about 50 between runs: 574 here and 626 on `inv-measure`'s re-run, whose report said 637.

| Run      | Requests | REST    | GraphQL | Control | `inv-measure` total |
| -------- | -------- | ------- | ------- | ------- | ------------------- |
| full     | 233,334  | 135,338 | 97,422  | 574     | 233,397             |
| `-short` | 107,735  | 67,675  | 39,480  | 580     | 107,760             |

The package takes 31 s in full and 18.5 s under `-short` with the counter on, the same as card 055 measured: when nothing is recorded, the hooks cost nothing measurable.

**Deviations and caveats.**

- `AGREEMENT_STATS=1 go test ./internal/github/agreement/` doesn't print the counts. In package-list mode, go test hides a passing package's output. They show with `-v` or in the package's directory (`cd internal/github/agreement && AGREEMENT_STATS=1 go test -count=1`), or with `AGREEMENT_STATS=FILE`. The doc says so.
- The adversarial `adv-rest-private-filter-archived` is killed only by the exhaustive matrix. The gate doesn't count that against `verify`, but it is in the scores.
- The scores of `check` cover only the viewer sample. A card that makes `check` skip comparisons some other way (058's memo or skipped step, 060's traces) has to make the recorder say what `check` would run. The doc states that rule.
- Card 061 adds personas and tightens differences. When it lands, the gate will fail until its newly killed mutants have their `gap` taken out of `mutants.go`, which is the point. 061's card already says to update the list.
- Timings are under heavy load from parallel agents. Treat them as indicative.

**After rebasing onto cards 061 and 062** (by the tech lead, 2026-12-03). A fresh `mise run mutants` run with 12 viewers gives these kill counts:

| Mutants       | Exhaustive | `verify` | `check`, seed 1 | `check` over 200 seeds |
| ------------- | ---------- | -------- | --------------- | ---------------------- |
| 30 realistic  | 27         | 27       | 27              | 26.2                   |
| 3 adversarial | 3          | 2        | 2               | 2.0                    |

- **Gate failures and fixes:**
  - The gate failed, as designed, on four gaps that card 061 closed. Their `gap` entries are gone.
  - It also failed on one mutant nothing in agreement kills any more, `rest-needs-push-readers`. REST's 403 agrees with GraphQL's `FORBIDDEN`. Before 061 it was caught only because `restHidesBelowPush` went stale, and 061's triage persona keeps that difference applying. REST's own tests, `gh` and the fidelity replay still kill it, so it is now listed as a gap. The backlog idea [required differences](../backlog/required-differences.md) would catch it in agreement.
- **The two shared-projection gaps** are killed outside agreement, by 061's orgproj test.
- **The step-actor fix (card 058) still matters.** `rest-pr-maintainer` is killed at only 39.5% of seeds, and `rest-fork-false` and `gql-fork-false` at 92% each.
