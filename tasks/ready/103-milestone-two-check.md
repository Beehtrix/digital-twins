# 103: Check milestone 2 at 100%

Depends on: 089, 090, 091, 092, 093, 094, 095, 096, 097, 098, 099, 100, 101, 102, and the recording cards 046 and 050

Needs test org: yes, unless card 050 and every card's confirming capture is done. MET needs every in-scope operation recorded in both API versions (`issues/list-dependencies-blocking` in `2026-03-10` is missing at planning), so it can't be reached offline.

## Goal

Milestone 2 is shown to be at 100% by card 047's definition, or the gap to it is listed card by card.

## Context

- [How a milestone is scored](../../docs/milestones-scope.md#how-a-milestone-is-scored): MET when every in-scope REST operation is in `operations.txt`, every in-scope GraphQL field and mutation is in `fields.txt`, every in-scope operation has a recorded call in both versions, and the milestone's scenarios (`issues-rest`, `issues-graphql`) replay with no unexplained, not-implemented or fixable divergence (only `nothingToFix` causes remain, `internal/fidelity/milestones.go`).
- At planning (card 088, 2026-12-09): REST 9 of 65 implemented, recorded 65 in `2022-11-28` and 64 in `2026-03-10`; GraphQL 67 of 563 fields and 0 of 38 mutations; values 86,931 compared, 16,805 matched, 0 not implemented, 70,122 fixable (all under `causeM2`), 4 nothing to fix, 0 unexplained. Writes 23,167 compared, 9,197 matched (39.7%).
- `causeM2` (`declarations_050_milestone2.go`) is the blanket each card's own declarations come before. Charlie's shadowed content is `causeFlagged`, nothing to fix.

## In scope

- Run `mise run fidelity` and read milestone 2's block. For each shortfall, say which card owns it and why it's left, or fix it if it's small.
- Remove `causeM2`. Every divergence it still covers is either fixed or declared under its own cause, and each declaration in milestone 2's scenarios is a `nothingToFix` cause with a reason that still holds.
- Re-record any scenario a card changed the twin's understanding of (with the human, against the test org), and check no recording was edited to make the twin pass.
- Check the believed rules the cards wrote down: each is confirmed by a recording now, or listed in `docs/domain-issues.md`'s open questions as still believed.
- Update the milestone 2 row in [milestones](../milestones.md) (status, coverage, MET) and the milestone's open items in [milestone scopes](../../docs/milestones-scope.md).

## Out of scope

- Fixing large gaps: they go back to their card, or a new card.

## Done when

- [ ] Milestone 2's block reads MET, or every shortfall is listed with its owning card.
- [ ] `causeM2` is gone, `tasks/milestones.md`'s milestone 2 row is up to date, and `mise run verify` passes.
