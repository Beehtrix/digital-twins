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
