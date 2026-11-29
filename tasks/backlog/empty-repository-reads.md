# Empty repository reads

Found in card 021: `GET /repos/{owner}/{repo}` on a repository created without `auto_init` (no push yet) answers 500, because the projection's `pushed_at` is NULL and `full-repository.pushed_at` is a required, non-null string in GitHub's OpenAPI description, so the generated encoder refuses the body. The base world and the lab auto-initialise every repository, so nothing caught it.

Believed: GitHub sets an empty repository's `pushed_at` to its creation time. Settle it with a read-only capture of an empty repository in the test org, then fix `applyRepoCreated` (or the representation), and check every other representation that carries `pushed_at` (minimal repository in lists, GraphQL `pushedAt`).
