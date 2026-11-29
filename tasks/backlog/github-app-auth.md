# GitHub App auth

Needs test org: for the recordings and the minimal App. Modelling App auth in the twin from the docs doesn't.

App JWTs, installation access tokens, and per-token permissions, so consumers authenticate as they do against GitHub. Includes 401/403/404 behaviour by permission.

The test org's reader App has read on every permission (see [test-org.md](../../docs/test-org.md)), so it never hits a missing permission. To record the "no permission" side (the REST 403 "Resource not accessible by integration", GraphQL errors with partial data, and fields that only appear with extra permissions), add a minimal App alongside it, for example metadata and pull requests only, and record the same reads with both.
