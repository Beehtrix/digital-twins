# 087: Milestone 1's captures, ready to run

Depends on: 077, 079, 080, 085

Needs test org: no. This card makes card 049's remaining run one sitting on the personal machine.

## Goal

Every milestone 1 REST operation not yet recorded in both `2022-11-28` and `2026-03-10` (55 at card 049's progress note; `mise run fidelity` prints "recorded 93 … 84 …" of 139) has a capture script step that records it in both versions, and every script has been dry-run against the twin so the real run won't fail half-way.

## Context

- Card 049's progress: `org-writes.sh` is written but never ran (GitHub's 50 invitation-type changes per org per 24 hours); [raw captures, card 049 progress](../../docs/raw-captures.md#card-049-progress) lists what remains. Cards 077, 079 and 080 added steps for teams, social and profile writes. `search.sh` exists, unrun.
- The twin now implements all 139 operations, so a dry run against it (`mise run gh-twin`, [test org](../../docs/test-org.md)) exercises every step.

## In scope

- List, from `operations.txt`, the scope and the recordings (the fidelity milestone code knows which calls are recorded), every in-scope operation missing a recorded call in either version, and check each has a script step in both versions. Add the missing steps.
- Budget the invitation-type changes: count them per script and order the scripts so one 24-hour window is enough, or split them across two sittings and say so.
- Dry-run every milestone 1 script against the twin; fix the script (not the twin) where a step is wrong, and file a card or backlog note where the twin is wrong.
- A runbook in `docs/test-org.md`: the order to run the scripts in, the tokens and scopes each persona needs (card 080: alpha needs `admin:public_key`, `admin:ssh_signing_key`, `user`), how to restore the org first (its leftovers), and what to run after (`mise run gen`, `mise run fidelity`, card 084).

## Out of scope

- Running anything against GitHub.

## Done when

- [ ] Every unrecorded in-scope operation has a step in both versions, checked by a test or a script that lists them.
- [ ] Every milestone 1 capture script dry-runs green against the twin.
- [ ] The runbook is in `docs/test-org.md`.
