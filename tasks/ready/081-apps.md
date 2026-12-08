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

- [ ] A consumer can authenticate with a JWT, make an installation token and read with it, against the twin, as against GitHub's docs.
- [ ] The ten operations are implemented; the four recorded ones match `org-users`.
- [ ] This card's share of milestone 1's divergences is fixed or declared, no new unexplained divergence appears, and `mise run verify` passes.
