# 081: Apps

Depends on: 072

Needs test org: to record as an App (its JWT and installation tokens), which needs card 048's library and a run with the App key from 1Password. Modelling it from the docs doesn't. Split the recording into its own card if 048 isn't done when this one starts.

## Goal

An App authenticates as it does against GitHub: a JWT for the App's own operations, installation access tokens made and revoked through the API, and its installation's permissions deciding what each token may read. The 10 milestone 1 App operations are served, with GraphQL's `App` and `Bot`.

## Context

- Recorded in `org-users`, both versions, as personas: `apps/get-org-installation`, `get-repo-installation`, `get-user-installation`, `orgs/list-app-installations` (persona tokens, so mostly refusals). Unrecorded: `apps/get-authenticated`, `list-installations`, `get-installation`, `create-installation-access-token`, `revoke-installation-access-token`, `get-by-slug`. `apps/list-repos-accessible-to-installation` is implemented but has no recording.
- Today an App's bot gets a bearer token from `token_issued` events, standing in for the JWT exchange ([server](../../docs/server.md#callers), `internal/eventlog/orgdomain/events_token.go`); permissions are coarse (`orgdomain.Domain.Permission`). Events exist: `AppRegistered`, `AppInstalled`, `AppInstallationChanged`, `AppUninstalled`, `TokenIssued`.
- [Domain: viewers](../../docs/domain.md#viewers) and the visibility matrix's "App, not permitted" column, all believed. [Test org](../../docs/test-org.md): the reader App has read on every permission.
- Backlog folded in here: the milestone's part of `github-app-auth` (JWTs, installation tokens, per-token permissions, `X-Accepted-GitHub-Permissions`, the bot's GraphQL scope gates), `app-bot-permissions` (deleted: per-resource installation permissions), and the bot user from `rest-organisation-extras` (`GET /users/{slug}[bot]`, type `Bot`). What `github-app-auth` keeps: user-to-server tokens (out of milestone 1) and recording with a narrower App.

## In scope

- **App JWTs**: RS256, signed with a key the App registration carries (a key pair generated deterministically from the seed, its public half in the event, never a real key), `iat` and `exp` checked against the simulated clock (at most 10 minutes, as the docs say), `iss` the App's ID or client ID. A JWT may call only the App's own operations; GitHub's 401 shapes for a bad or expired JWT, believed.
- **Installation tokens**: `POST /app/installations/{id}/access_tokens` (with `repositories`, `repository_ids` and `permissions` narrowing, refused when wider than the installation), appending `token_issued` with the token's repositories, permissions and expiry (one hour on the clock); `DELETE /installation/token`. Tokens are deterministic from the seed and the sequence.
- **Per-resource permissions**: the installation's permissions (`metadata`, `contents`, `pull_requests`, `issues`, `members`, `administration`, ...) decide each read, replacing the coarse level. "Resource not accessible by integration" 403s, GraphQL `FORBIDDEN` with partial data, and `X-Accepted-GitHub-Permissions` on every REST answer (a table beside `acceptedScopes` in `internal/github/rest/scopes.go`), all believed until recorded.
- The ten operations: `apps/get-authenticated`, `list-installations`, `get-installation`, `get-by-slug`, `get-org-installation`, `get-repo-installation`, `get-user-installation`, `create-installation-access-token`, `revoke-installation-access-token`, `orgs/list-app-installations`, and the recording-less `apps/list-repos-accessible-to-installation` checked against the docs.
- `GET /users/{slug}[bot]` (type `Bot`) and GraphQL `App` (`slug`, `name`, `description`, `url`, `logoUrl`, `logoBackgroundColor`, `clientId`, `createdAt`, `updatedAt`, `databaseId`, `id`) and the `Bot` fields in scope.
- [Server](../../docs/server.md) and [domain](../../docs/domain.md#viewers) rewritten for real App auth; the harness can still issue a bot's token directly for tests.

## Out of scope

- User-to-server tokens, OAuth Apps, manifests, suspending and deleting installations, webhooks ([milestone scopes](../../docs/milestones-scope.md#milestone-1-organisations-and-users)).

## Done when

- [x] A consumer can authenticate with a JWT, make an installation token and read with it, against the twin, as against GitHub's docs.
- [x] The ten operations are implemented; the four recorded ones match `org-users`.
- [x] This card's share of milestone 1's divergences is fixed or declared, no new unexplained divergence appears, and `mise run verify` passes.

## Outcome

Done 2026-12-08, offline from GitHub's docs and the `org-users` recordings. Card 048 isn't done and no run had the App key, so nothing was recorded as the App: the recording work is split into [record App auth](../backlog/record-app-auth.md). The work was rebased onto 069, then 074. It was resumed after a laptop crash.

- **The JWT** (`internal/github/auth/jwt.go`). It is RS256, with `iss` the App's ID or client ID. `iat` and `exp` are checked against the simulated clock: `exp` at most 10 minutes ahead, `iat` not in the future. The 401 messages are GitHub's (believed, except "A JSON web token could not be decoded", which `org-users` shows). A JWT may call only the App's own operations (`jwtOp`). A user's or an installation's token on those operations gets the recorded 401.
- **Keys are deterministic.** `internal/appkey` derives an App's RSA key from its slug, with no crypto rand. `app_registered` carries the public half, plus `client_id`, `url` and the `permissions` it asks for. `go run ./cmd/app-key <slug>` prints the private key, so no PEM is committed. The base world's `acme-reader` and the lab's `ghtwin-app-reader` both have keys.
- **Installation tokens.**
  - `POST /app/installations/{id}/access_tokens` can be narrowed by `repositories`, `repository_ids` and `permissions`. A request wider than the installation gets a 422.
  - It appends `token_issued` with the installation, repositories, permissions and `expires_at`, an hour from the clock. The token is `ghs_` plus a value from the seed and the sequence.
  - `DELETE /installation/token` appends the new `token_revoked`, which the harness can also append.
  - A token dies when it expires, is revoked, or its installation goes. This closes the `token-lifecycle` items for installation tokens.
  - The projection's new tables are `app_details`, `app_permissions`, `installation_tokens`, `installation_token_permissions`, `installation_token_repos` and `revoked_tokens`.
- **Per-resource permissions** replace the coarse "can the bot read" check for installation tokens.
  - **REST:** `accepted_permissions.txt` (from GitHub's permissions page) gives each operation the permission sets it accepts. Any one set will do, levels rank, and `metadata` read is always held. A token without them gets a 403 "Resource not accessible by integration". `X-Accepted-GitHub-Permissions` is on every answer to an installation token.
  - **GraphQL:** `installationGate` and `reachable` gate each field, giving `FORBIDDEN` with partial data.
  - **Narrowed tokens:** a private repository outside the narrowing is a 404 (`NOT_FOUND` on GraphQL). A write to a public one is a 403. A list across repositories is "not implemented".
  - **git:** clones follow the same rules (`gitserve.reaches`).
- **Writes** (`auth.MayWrite(cred, BotWrite, needs)`, one rule for both write gates).
  - A user may try any write. A JWT may make only `AppOwn` writes, which means making a token.
  - An installation token's ability depends on the operation's `BotWrite`:
    - `BotAllowed` with the permission: a repository's settings, topics, deletion, collaborators and invitations, and GraphQL `updateRepository`, archive/unarchive, the web-commit-signoff setting and `updateTopics`.
    - `BotUnmodelled` gets a 501: creating a repository, an organisation's settings and its blocks. These need a bot's rules the domain lacks.
    - `BotRefused` gets the 403: a user's own writes.
  - `TestEveryWritePassesTheWriteGate` checks that every write is in `botWrites`. It sends each write as the base bot (403, nothing appended, except revoke 204 and create-token 401), then again as an App holding every permission (501 for unmodelled, 403 for refused). The domain's `BotLevel` still decides a bot's role on the repository.
- **The ten operations** are served: `apps/get-authenticated`, `list-installations`, `get-installation`, `get-by-slug`, the three installation lookups, `create-` and `revoke-installation-access-token`, and `orgs/list-app-installations`. `apps/list-repos-accessible-to-installation` follows the narrowing. `GET /users/{slug}[bot]` serves the Bot. GraphQL `App` has its 11 fields and `node(id:)` (`A_`), seen by the bot and the owner.
- **Recordings matched.** The four recorded operations match `org-users`, including the persona-token 401s and `orgs/list-app-installations` (steps 23 and 624). For this, the lab now registers and installs `ghtwin-app-reader` and widens it at the recorded time (`lab/app.go`). The normaliser keeps a `client_id` as it is, because its letters had been read as an ID: 355 values were unexplained until it did. `installation.created_at` and `updated_at` keep their milliseconds and offset through ogen (`gen/trim.go` `localTimes`).
- **Decisions.**
  - **"App, not permitted":** the domain.md matrix's cells for an App without permission are now answered from per-operation permissions, not the user-viewer tiers they guessed. A members list is a 403 / `FORBIDDEN`; open question 32 is updated.
  - **`viewerCanUpdateTopics`** for a bot follows its repository permission (believed).
- **Docs:** server (a new Apps section), domain, REST and GraphQL organisation, base world, event log, projection, fidelity and API agreement.
- **Backlog:**
  - new: [record-app-auth](../backlog/record-app-auth.md);
  - [github-app-auth](../backlog/github-app-auth.md) keeps user-to-server tokens, the narrower App and the bot writes marked "not implemented";
  - [token-lifecycle](../backlog/token-lifecycle.md) keeps a user's token expiring.
- **Believed, not captured:** everything as the App (the JWT's operations and refusals, the token's body and 422s, `X-Accepted-GitHub-Permissions` values, the FORBIDDENs, the bot user, the App node). [record-app-auth](../backlog/record-app-auth.md) lists the captures that would settle them.
- **Checks.** `mise run check`, `mise run verify` and `mise run fidelity` all pass; fidelity has 0 unexplained.
- **Fidelity, milestone 1:**
  - before (main at 074): REST 96 of 139; GraphQL 321 of 501 fields, 8 of 19 mutations; values 147,818 of 156,044 matched, 7,095 not implemented, 396 fixable, 735 nothing to fix, 0 unexplained; `org-users` 94.7%, total 76.9%;
  - after: REST 106 of 139 (recorded 93 and 84); GraphQL 332 of 501, 8 of 19 mutations; values 148,284 of 155,594 matched, 6,179 not implemented, 396 fixable, 735 nothing to fix, 0 unexplained; `org-users` 95.3%, total 77.1%;
  - not MET.
- **Agreement suite.** It gains one writes test (`writes_apps_test.go`), the `token_revoked` bump case, and eight `restUnmatched` lines for the App's reads. What the suite selects, samples and skips is unchanged: no entity or shard was added. Mutants: run by the orchestrator after merge.

**Security fixes** (2026-12-08, after a security review; believed, all of it, from GitHub's docs on installation tokens: nothing was recorded as an App):

- **A token reaches its own installation's account only (H2).** The bot is one actor for every installation of its App, so a token for acme's installation reached zeta's private repositories where the App was installed too. Now the projection keeps each live installation token's own permission rows (`systems.go` `tokenAccess`: its installation's organisation, the repositories the installation covers and the token was narrowed to), and every read made with the token binds them (`orgproj.AccessKey`, from the credential `auth.WithCredential` puts in the context; `ViewerJoin`, team and member visibility through the `viewer_installations` view). `Grant.Reaches(owner, id)` bounds REST's `installationGate`, GraphQL's `reachable` and git's `reaches` by the account too. A write's event names its installation (the envelope's new `installation`, filled by `twin.Writer.Append` from the credential), and the domain checks the bot's role through that installation only (`orgdomain.CheckActing`, `botPermission`).
- **Installing Apps.** An App is private unless `app_registered` says `public`. A private App installs only on its owner (`ErrNotAllowed`), as `SeesApp` assumed; a public one installs anywhere and anyone sees it.
- **Repository mutations follow the token (H1).** `writableRepo` reads through the token's rows, so a private repository it doesn't reach is NOT_FOUND and a public one FORBIDDEN (its permission there is read). Any future mutation's repository lookup gets the same.
- **Lists across repositories are narrowed (H3).** The projection narrows them, so a narrowed token's `/orgs/{org}/repos`, search, stars and the GraphQL connections list only what it reaches, instead of answering "not implemented" (`listsRepos` and `acrossRepositories` are gone).
- **A narrowed token loses what its installation loses (M1):** `orgdomain.Capped`, in `CredentialForToken` and the token's rows.
- **Permissions follow the object (M2).** GraphQL gates what a field resolves to by its type (`typePermissions`: a team needs `members`, a pull request `pull_requests`, a label or issue comment `issues` or `pull_requests`), so `node(id:)` and nested fields can't get round the entry field; teams and concealed members are shown by the token's own `members` permission.
- **L1:** the domain keeps a selected installation's repositories by ID, as the projection does (deletion already cleared both, so they never disagreed). **L2:** a team's `repos_count` counting private repositories is documented as believed.
- Tests: `rest/security_test.go`, `graphql/security_test.go`, `orgdomain/security_test.go` and the envelope round trip; all but L1's failed on main.

For card 083: the `App` fields are in `fields.txt` and served, so 083 needn't count them. `Bot` was already there. A field an installation token reads now passes `installationGate`, so one needing a permission needs a line in `fieldPermissions` (`internal/github/graphql/apps.go`), and a new object type needing one a case in `typePermissions` (since the security fixes; a field reaching across repositories needs nothing, as the projection narrows it).
