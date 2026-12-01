# REST pull request extras

Needs test org: for the items marked "record first".

Left by card 019 ([REST pull requests](../../docs/rest-pull-requests.md#deferred)), roughly by how often consumers ask:

- `mergeable_state` on `GET /pulls/{n}`: needs mergeability modelled beyond the seeded event (draft, behind); card 014's `reviewDecision` is there to read (and `mergeStateStatus` on GraphQL with it). `rebaseable` with it.
- `merge_commit_sha` for an open pull request: GitHub sends the SHA of its test merge (observed); the twin has none and sends `null`. Needs a test-merge commit in the git model, with mergeability.
- `sort=popularity` and `sort=long-running` on `GET /pulls` (501 now): record how GitHub orders them first.
- `pin` on issue comments; `stack` on pull requests. (`issues/get`, `performed_via_github_app` and `minimized` are card 026.)
- Label `archived_at`: GitHub sends it, its description doesn't have it, so `fields.txt` can't list it; needs a description patch in `gen`.
- The deep-page cap: `issues/comments` reported `last` as page 30000 at `per_page=1` on a large repository. Record the rule before modelling it.
