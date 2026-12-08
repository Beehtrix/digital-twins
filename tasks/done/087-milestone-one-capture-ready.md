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

- [x] Every unrecorded in-scope operation has a step in both versions, checked by a test or a script that lists them.
- [x] Every milestone 1 capture script dry-runs green against the twin.
- [x] The runbook is in `docs/test-org.md`.

## Outcome

Done 2026-12-09. Nothing was run against GitHub: every run here was a dry run against a local twin.

- **The listing.** `go run ./cmd/fidelity coverage [CAPTURE_DIR...]` (`internal/fidelity/coverage.go`, tested in `coverage_test.go`) reads every replayed scenario's recorded REST calls, as `mise run fidelity` counts them, and lists milestone 1's in-scope operations without a recorded call in both versions, marking each version `recorded`, `planned` (called by the given captures) or `MISSING`, and exits 1 on a `MISSING`. Recorded: 55 of 139 are not in both versions (the 55 of card 049's note; 9 of them are recorded in `2022-11-28` only). With the dry run's captures: **0 missing**.
- **The missing steps, and where each is now.** 7 App operations: the new `scripts/capture/org-apps.sh`. `orgs/update`, `repos/create-for-authenticated-user`, `repos/accept-invitation-for-authenticated-user` (charlie accepting, then removed as an outside collaborator, the happy `orgs/remove-outside-collaborator`) and `orgs/remove-member` refusals: added to `org-writes.sh`. The invitation lifecycle (`create-invitation`, `cancel-invitation`, `remove-membership-for-user`, `remove-member`, `convert-member-to-outside-collaborator`, `remove-outside-collaborator`, `update-membership-for-authenticated-user`, each succeeding): the new `org-lifecycle.sh`, with charlie and bravo standing in for the personas that can't be made. The other 44 were already in `org-writes.sh` (repositories, collaborators and invitations, stars, watching, follows, teams, blocks, card 080's profile writes); the dry run confirmed each is called in both versions.
- **The dry run.** `scripts/capture/dry-run.sh SCRIPT...` serves the lab world (plus the runbook's tokens, a key for the reader App and a writer App) on a wall clock on 127.0.0.1 and runs the scripts in order on it; `lib.sh` with `CAPTURE_TWIN` sends everything there, `gh` included, refuses any other origin and sends HTTPS to a closed port. `restore-org.sh` (new) checks the tokens' scopes and restores the leftovers. `lab_id` replaces the hard-coded account IDs where a script sends one (the twin's differ). Final dry run, in the runbook's order: `restore-org.sh` ok (1 invitation-type change: charlie's lab invitation had expired), `org-lifecycle.sh` ok (128 exchanges, 10 changes: the twin let charlie accept), `org-writes.sh` ok (579 exchanges, 4 changes), `org-apps.sh` ok (76), `search.sh` ok (73, no rate-limit refusals once its minute waits are kept), `org-users.sh` ok (1,270), `restore-org.sh` again ok (0 changes, nothing left over); 15 in all, and `fidelity coverage` 0 missing.
- **Script bugs the dry run found, fixed** (each would have stopped or spoiled the real run): `restore_profile` failed under `set -e` (deleting an already-deleted social account answers 422), killing `org-writes.sh` after its first pass; it put alpha's profile back with nulls, which a string field may refuse, and `hireable`, never set, can't be put back to null at all (no longer changed); `member_pass` let charlie try to accept his org invitation, which, if GitHub allows the flagged account through the API (the twin does), makes him a member for the rest of the run (moved to `org-lifecycle.sh`, which handles it); alpha's public membership needs `write:org` (believed, `accepted_scopes.txt`), which her token lacked; members may create teams (GitHub let alpha on 2026-12-03); `search.sh`'s trap replaced the library's cleanup.
- **Invitation budget: one sitting.** As the twin counts (invitations made, role changes): `restore-org.sh` 2 at most, `org-lifecycle.sh` 8 (10 if the flagged charlie can accept), `org-writes.sh` 4, the rest 0: 16 at most; about 38 if GitHub also counts refused attempts. Both fit one 24-hour window, with `org-lifecycle.sh` first. [The runbook](../../docs/test-org.md#runbook-milestone-1s-captures) has the order, the tokens and scopes (alpha adds `admin:public_key`, `admin:ssh_signing_key`, `user`, `write:org`; bravo `user`), the restore, and what to run after.
- **The twin in the dry run.** No answer was found wrong. Where a script probes a refusal GitHub hasn't shown (a bad enum or type in a body: `role: owner`, `state: bogus`, `visibility: nope`, `default_repository_permission: bogus`, `permissions: bogus`, `bio: 5`, a key without a title, a user token revoking `/installation/token`), the twin answers 501 "not implemented: GitHub's answer to this body", which is what the capture is for. Two lab gaps, not the twin's code: the lab tells no persona an email address, so `PATCH /user/email/visibility` is a 422 "You must have a primary email address" in the dry run (alpha has one on GitHub), and it tells the reader App without a key, homepage or App permissions (the dry run adds them). The twin doesn't model charlie's flag, so in the dry run he can accept his invitation (`causeFlagged`, nothing to fix).
- **Next:** card 049 runs the sitting, adds `org-lifecycle`, `org-writes`, `org-apps` and `search` to `Scenarios()` with their lab chapters (and the personas' new scopes in the lab's `Scopes`), then `mise run gen` and `mise run fidelity`.
