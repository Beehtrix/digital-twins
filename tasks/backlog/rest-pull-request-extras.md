# REST pull request extras

Needs test org: for the items marked "record first".

Left by card 019 ([REST pull requests](../../docs/rest-pull-requests.md#deferred)), roughly by how often consumers ask:

- `mergeable_state` on `GET /pulls/{n}`: needs mergeability modelled beyond the seeded event (draft, behind); card 014's `reviewDecision` is there to read (and `mergeStateStatus` on GraphQL with it). `rebaseable` with it.
- `merge_commit_sha` for an open pull request: GitHub sends the SHA of its test merge (observed); the twin has none and sends `null`. Needs a test-merge commit in the git model, with mergeability.
- `GET /repos/{o}/{r}/issues/{n}` for a pull request (the issue `id`, the PR's `node_id`, its `comments` count, labels and the `reactions` rollup), so the agreement tests can compare GraphQL's `PullRequest.reactionGroups`; and `GET /issues` listing pull requests, behind the consistency toggle.
- `sort=popularity` and `sort=long-running` on `GET /pulls` (501 now): record how GitHub orders them first.
- `performed_via_github_app`, `minimized` and `pin` on issue comments; `stack` on pull requests.
- Label `archived_at`: GitHub sends it, its description doesn't have it, so `fields.txt` can't list it; needs a description patch in `gen`.
- The deep-page cap: `issues/comments` reported `last` as page 30000 at `per_page=1` on a large repository. Record the rule before modelling it.
- `previous_filename` and the `renamed` status on files, once renames are detected (see diff-fidelity).
