# 102: Milestone 2's captures, ready to run

Depends on: 099, 101

Needs test org: no. This card makes card 050's remaining run one sitting on the personal machine, as card 087 did for milestone 1.

Shared files: `scripts/capture/issues-rest.sh`, `issues-graphql.sh` and any new script, `scripts/capture/lib.sh` and `dry-run.sh`, `internal/fidelity/coverage.go` and `cmd/fidelity`, `docs/test-org.md` (the runbook). Card 100 runs beside this one and touches the twin's GraphQL timeline, not the scripts.

## Goal

Everything card 050 still has to record for milestone 2 has a script step, every script has been dry-run against the twin so the real run won't stop half-way, and the runbook says how to run them.

## Context

- Card 050's [progress](../../docs/raw-captures.md#card-050-progress): what is not recorded yet and the next batch. At planning (card 088) the milestone's only operation without a call in both versions is `issues/list-dependencies-blocking` in `2026-03-10` (`mise run fidelity`: recorded 65 in `2022-11-28`, 64 in `2026-03-10`).
- The cards' `Needs test org:` lines name the confirming captures: the permitted cases of `closeIssue` as a duplicate, `unmarkIssueAsDuplicate`, `reopenIssue`, `minimizeComment`, `unminimizeComment` and `createIssueType` (cards 090, 092, 094); a non-member's visible issue and comment; the read-only member, outside collaborator and App viewers (card 046's personas); the timeline events other actors cause and `since` on events (card 099); field-by-field GraphQL reads per type (cards 100, 101); subscriptions (card 101).
- Card 087 built the tools: `go run ./cmd/fidelity coverage` (with `MILESTONE=2`), `scripts/capture/dry-run.sh`, `restore-org.sh`, and the runbook in [test org](../../docs/test-org.md#runbook-milestone-1s-captures). The twin implements every milestone 2 operation by now (card 100's timeline aside, which a dry run doesn't need), so a dry run exercises every step.
- GitHub's secondary rate limit on content creation stopped card 051's captures after about 330 writes in 13 minutes ([card 051 progress](../../docs/raw-captures.md#card-051-progress)). The issue scripts write a lot.

## In scope

- `fidelity coverage` for milestone 2: every in-scope operation missing a recorded call in either version, `planned` by the dry run's captures; 0 missing after this card.
- Fix `issues-graphql.sh` as card 050's notes ask (the duplicate and minimize steps use bravo's issue and comment; `createIssueType` with a token that has the scope), add the missing `2026-03-10` step for `list-dependencies-blocking` as `admin`, a field-by-field GraphQL read per milestone 2 type, the timeline events other actors cause, subscriptions, and the steps the personas would take (left out, with the reason, while they can't be made: [new-personas](../backlog/new-personas.md)).
- Budget the writes against the secondary limit: count each script's content-creating writes and space them (or split the sitting) so none is refused; say so in the runbook.
- Dry-run every milestone 2 script against the twin; fix the script (not the twin) where a step is wrong, and file a card or backlog note where the twin is wrong.
- A runbook section in `docs/test-org.md`: order, tokens and scopes, restoring the org, and what to run after (`mise run gen`, `mise run fidelity`, card 103).

## Out of scope

- Running anything against GitHub.

## Done when

- [ ] `MILESTONE=2 go run ./cmd/fidelity coverage` with the dry run's captures lists nothing missing.
- [ ] Every milestone 2 capture script dry-runs green against the twin.
- [ ] The runbook is in `docs/test-org.md`, and `mise run verify` passes.
