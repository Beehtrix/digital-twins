# GitHub App auth

Needs test org: for the recordings and the minimal App. Modelling App auth in the twin from the docs doesn't.

App JWTs, installation access tokens, and per-token permissions, so consumers authenticate as they do against GitHub. Includes 401/403/404 behaviour by permission.

The test org's reader App has read on every permission (see [test-org.md](../../docs/test-org.md)), so it never hits a missing permission. To record the "no permission" side (the REST 403 "Resource not accessible by integration", GraphQL errors with partial data, and fields that only appear with extra permissions), add a minimal App alongside it, for example metadata and pull requests only, and record the same reads with both.

What card 028 found but couldn't capture (2026-12-01): the App's private key is in 1Password, so `scripts/capture/scopes.sh` skipped `apps/list-repos-accessible-to-installation` and every read as the installation. Still to record with an installation token:

- The headers: no `X-OAuth-Scopes` or `X-OAuth-Client-Id` (believed; the twin sends none for a bot), and `X-Accepted-GitHub-Permissions` on each operation (e.g. `contents=read; pull_requests=read`), which the twin doesn't send yet. Its values belong in a table beside `acceptedScopes` in `internal/github/rest/scopes.go`.
- GraphQL fields that the persona tokens find gated by a scope: `User.email`, `Organization.requiresTwoFactorAuthentication`, `pendingMembers`. The twin skips the scope check for a bot, and keeps the believed FORBIDDEN on `pendingMembers` for a bot that isn't an owner (`orgproj.Reader.PendingMembers`).
- A user-to-server token (an App acting for a user), whose access is the intersection of the user's and the App's.
