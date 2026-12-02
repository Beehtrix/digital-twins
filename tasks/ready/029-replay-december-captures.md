# 029: Replay the 2026-12-02 captures

Depends on: 028

Needs test org: no. The nine captures were taken on 2026-12-02 with the persona gh tokens and are committed under `captures/20261202T*`. Nothing here calls GitHub.

## Goal

Every 2026-12-02 capture replays as a scenario against the lab world, with each divergence either matched or declared with a root cause, so `mise run fidelity` reports an honest baseline before cards 030 to 037 model what the captures show.

## Context

The captures, their scripts in `scripts/capture/`, and what each writes to the test org:

| Capture | Script | Writes |
| --- | --- | --- |
| `20261202T041348Z-validation` | `validation.sh` | none: GraphQL parse and validation errors, body shapes |
| `20261202T040121Z-merge-gate` | `merge-gate.sh` | sandbox-b: main protected (one approval), PR #2 by alpha, two commits to main (one conflicting), bravo approves, a head push, closed; protection removed, branch deleted |
| `20261202T040335Z-push-lag` | `push-lag.sh` | sandbox-a: PR #9 by alpha, three pushes each watched for 8 s, closed |
| `20261202T040356Z-new-repos` | `new-repos.sh` | `cap-empty-…` (public, empty, then a first commit) and `cap-init-…` (private, auto_init) created by admin; a label made, put on issue #1 with `bug`, both labels deleted; both repositories deleted |
| `20261202T040527Z-merge-ok` | `merge-ok.sh` | sandbox-b, protected: PR #3 approved and merged by bravo (merge commit), PR #4 squash-merged by admin with no approval, PR #5 approved and rebased by bravo |
| `20261202T040720Z-pr-orders` | `pr-orders.sh` | none: PR sorts and cursors on both sandboxes, and cli/cli's deep pages |
| `20261202T040836Z-review-extras` | `review-extras.sh` | sandbox-a PR #10: bravo's pending review then submitted, admin's file-level and multi-line comments, admin's pending review deleted, bravo's change request dismissed by admin, closed |
| `20261202T041114Z-org-reads` | `org-reads.sh` | private-collab: charlie invited as a read collaborator, accepted, removed |
| `20261202T041227Z-forks` | `forks.sh` | admin forks sandbox-a to `ghtwin-admin/sandbox-a`, PR #11 from it, a second push, closed, fork deleted |

Captures run in that order (times in the directory names), and `merge-gate` and `push-lag` overlapped. PR numbers depend on every chapter being in the lab: sandbox-a #9 to #11 and sandbox-b #2 to #5.

## In scope

- A lab chapter per writing capture, at GitHub's times, using the events the twin has. A write with no event (branch protection, labels deleted, repositories deleted, forks, repository invitations, pending reviews, file-level comments) is left out with a comment, as earlier chapters do, and its effect declared.
- The nine scenarios in `internal/fidelity/scenarios.go`, with recordings from `mise run gen`. `pr-orders`' cli/cli reads are out of the lab world: replay the sandbox steps and skip or declare the cli/cli ones, as `page-cap` does.
- Declarations grouped by root cause, each pointing at the card (030 to 037) or backlog idea that would fix it. Don't edit a capture or a recording.
- `docs/raw-captures.md`: the nine scripts in the scenario table, the runs table, and a short "what they show" per capture (the facts listed in cards 030 to 037). `docs/fidelity.md`: the scenario table and the new root causes.

## Out of scope

Modelling what the captures show; that is cards 030 to 037.

## Done when

- [ ] `mise run fidelity` replays all nine with nothing unexplained and no stale declarations, and earlier scenarios' scores don't drop.
- [ ] The docs list the captures and the new root causes.
