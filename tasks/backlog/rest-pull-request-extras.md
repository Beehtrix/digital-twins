# REST pull request extras

Needs test org: for the items marked "record first".

Left by card 019 ([REST pull requests](../../docs/rest-pull-requests.md#deferred)), roughly by how often consumers ask:

- `mergeable_state` on `GET /pulls/{n}`: needs mergeability modelled beyond the seeded event (draft, behind); card 014's `reviewDecision` is there to read (and `mergeStateStatus` on GraphQL with it). `rebaseable` with it.
- `merge_commit_sha` for an open pull request: GitHub sends the SHA of its test merge (observed); the twin has none and sends `null`. Needs a test-merge commit in the git model, with mergeability.
- `stack` on pull requests. (`issues/get`, `performed_via_github_app` and `minimized` were card 026; GitHub sends no `pin`.)
- Label `archived_at`: GitHub sends it, its description doesn't have it, so `fields.txt` can't list it; needs a description patch in `gen`.
- `sort=long-running` with open pull requests (record first): GitHub's docs say it keeps those open more than a month with activity in the last month; card 035's capture had none open and kept every closed one, so the twin keeps all. `cli/cli`'s open pull requests would show it.
- The deep-page cap beyond `issues/comments` (record first): whether `issues/{n}/comments`, `pulls/comments` and the other lists have it, whether a short list 422s past row 30000 too, and the rule for a `per_page` that doesn't divide 30000 (card 035 believes the page that starts before the cap answers).
