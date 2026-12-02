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

## Outcome

All nine captures replay as scenarios of the same names, with nothing unexplained and no stale declarations; the earlier ten scenarios' scores are unchanged (97.0% together). `mise run fidelity`: merge-gate 94.6%, push-lag 90.7%, new-repos 57.1%, merge-ok 76.6%, pr-orders 45.9%, review-extras 80.9%, org-reads 53.0%, forks 72.4%, validation 79.4%; total 87.8% over 1405 steps. Scores, causes and per-card declaration counts are in [fidelity](../../docs/fidelity.md#declared-divergences); what each capture shows is in [raw captures](../../docs/raw-captures.md).

Built:

- **Lab chapters**, one file each in `internal/fidelity/lab/` (`merge_gate.go`, `push_lag.go`, `new_repos.go`, `merge_ok.go`, `review_extras.go`, `org_reads.go`, `forks.go`) with shared helpers in `dec02.go`. A contents API push is told at the response's `Date` with its commit dated as GitHub's commit (a second earlier). Branch protection is `RequireReviews`, as in `review-decision`; removing it is `RequireReviews(main, 0, false)`. Mergeability is seeded when GitHub first showed it. Refused merges change nothing, so nothing stands for them.
- **Stand-ins**: bravo's pending review, submitted 23 s later, is told as one review at the submission. The fork is made with `RepoForked`, but a PR can't take a head in a fork, so PR #11's head is a branch of the same name in `sandbox-a`, pushed when the fork's is. Left out with a comment: the pending reviews, the file-level comment, the label and issue #1, label and repository deletions, the invitation (the collaborator added and removed stand for it) and the fork's deletion.
- **Declarations** in one file per card, `internal/fidelity/declarations_0NN_*.go`, each with its causes, listed one line per card in `Declarations()`, so 030 to 037 can each change or delete their own file. Causes shared with earlier captures are in `declarations_dec02.go`. `causeTestMerge`, `causeValidation`, `causeAutoInit` and `causeLabels` moved to their card's file; their earlier declarations stay in `declarations.go`.
- **`SkipPaths`** on a scenario: `pr-orders` skips its 11 `cli/cli` reads, as `page-cap` is skipped whole, and the report prints "partly replayed".
- **A harness fix**: when every root field of a GraphQL query is `NOT_IMPLEMENTED`, the prune no longer asks again with an empty query (that gave `GRAPHQL_PARSE_FAILED` on `pr-orders`' comment orders).

For the later cards:

- **031**: merge refusals are writes, and the replay skips writes, so they can't be checked by replay. Test them directly. Also, merge-gate's last attempt (file 152) sent `merge_method: "nope2"`, so it is another 422. It doesn't test whether an approval made before the push still counts. merge-ok #3's merge commit has a custom title, which the twin's merge event can't take.
- **032**: GitHub's `pushed_at` is the commit's date, not the push's.
- **033**: GitHub gives ten default labels, `accessibility` among them. An empty repository's `pushed_at` and `updated_at` are 2 s after `created_at`, not equal to it as [empty-repository-reads](../backlog/empty-repository-reads.md) believed. `contents/` with an empty path is an unknown route in the twin. Deleting a branch through git refs moves `pushed_at`, which shows in `pr-orders`.
- **036**: the normaliser takes `/user/repos`' `before`, a timestamp, for a cursor. That is a harness fix.
- **037**: this card listed forks as having no event, but `RepoForked` exists. What is missing is a PR head in a fork.

New backlog idea: [issues-domain](../backlog/issues-domain.md), for `new-repos`' issue #1.
