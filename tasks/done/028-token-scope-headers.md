# 028: Token scopes the personas can show

Depends on: 008, 020, 025

Needs test org: the `scopes` capture, made with the persona gh tokens only (no 1Password, no App key, no new tokens).

## Goal

A classic OAuth token in the twin carries scopes. The twin answers with GitHub's `X-OAuth-Scopes`, `X-OAuth-Client-Id` and `X-Accepted-OAuth-Scopes`, and enforces the GraphQL scope checks that the persona tokens can show. Every rule comes from a capture, and the coverage we don't have is written down as such.

## Context

`mise run fidelity` declares the three missing headers as "token scopes are not modelled": 1,863 values, the largest root cause. The captures show:

- `X-OAuth-Scopes` is the token's granted scopes. There are two persona sets: `gist, read:org, repo`, and `admin:org, delete_repo, gist, repo` for admin.
- `X-OAuth-Client-Id` is gh's OAuth app.
- `X-Accepted-OAuth-Scopes` depends on the operation (`repo`, empty, `public_repo, repo`) and sometimes on the outcome. A 404 on `/orgs/{org}` lists five scopes. The OpenAPI description doesn't have it.
- About 12 of the 39 implemented REST operations have the header captured.

GraphQL refuses a field that needs a scope the token lacks, before anything executes, with `INSUFFICIENT_SCOPES` and no `data`. This was seen by hand for `User.email`, `Organization.requiresTwoFactorAuthentication` and `pendingMembers` ([token-scopes](../backlog/token-scopes.md)), but never captured.

The persona tokens all have `repo` and `read:org`, and none has `user`, `read:user` or `user:email`. Only admin has `admin:org`. So they can show refusals for the `user` and `admin:org` families, but not what a token without `repo` or `read:org` gets.

## In scope

- A read-only `scopes` capture (`scripts/capture/scopes.sh`):
  - every implemented REST operation except the App's, as alpha, admin and charlie, with a 404 where one is easy to reach, and a few anonymously;
  - GraphQL queries for every implemented field of `User`, `Organization` and `Repository`, as alpha and admin;
  - the scope-gated fields alone, mixed with allowed fields, and two at once.
- `token_issued` carries `scopes` (validated against GitHub's classic scopes) and an optional `oauth_client_id`. User tokens must give their scopes; bot tokens can't have any. The base world, the lab and the stories say what each token holds.
- The three headers, sent where GitHub sends them (users' tokens, not anonymous callers, and only the 304s that have them). `X-Accepted-OAuth-Scopes` comes from a per-operation table taken from the captures. An implemented operation never captured has no entry, and the twin doesn't invent one: it sends no header, and the gap is listed in the docs.
- GraphQL `INSUFFICIENT_SCOPES` for the fields the capture shows gated, checked before execution, in GitHub's shape and message.
- Replay the capture as a scenario. Fix the divergences it finds, or declare them with root causes.

## Out of scope

All of these are in backlog cards:

- Tokens with fewer scopes than the personas', e.g. without `repo` or `read:org` ([token-scopes](../backlog/token-scopes.md)). They need a person to approve a new token as a persona.
- Fine-grained personal access tokens ([fine-grained-tokens](../backlog/fine-grained-tokens.md)).
- App installation tokens and `X-Accepted-GitHub-Permissions` ([github-app-auth](../backlog/github-app-auth.md)).
- Expiry and revocation ([token-lifecycle](../backlog/token-lifecycle.md)).

## Done when

- [x] The `scopes` capture is committed and replayed, with nothing unexplained.
- [x] The `causeScopes` declarations are gone or narrowed to what the twin can't know.
- [x] Scope rules are documented as captured, and what isn't captured is listed as such, in `docs/server.md` and `docs/domain.md`.
- [x] The backlog cards hold what this card couldn't do.

## Outcome

Done 2026-12-02. Fidelity went from 95.6% to 97.0% over 830 steps, with nothing unexplained. The "token scopes are not modelled" cause (1,863 values) is gone. Those values now match, except where GitHub sends `X-OAuth-Client-Id` twice on pull request reads. That has no rule, so it's declared (87 values).

- **Capture.** `scripts/capture/scopes.sh` → `captures/20261201T131250Z-scopes` (184 files, reads only, persona gh tokens), replayed as the `scopes` scenario (96.5%).
- **Model.** `token_issued` takes `scopes` (required for a user, validated against GitHub's classic scopes, refused for a bot) and an optional `oauth_client_id`. `orgproj.CredentialForToken` resolves them, and `auth.Credential` carries them to the handlers. Scope implications (`orgdomain.Grants`) are believed, from the docs.
- **REST.** `X-OAuth-Scopes`, `X-Accepted-OAuth-Scopes` and `X-OAuth-Client-Id` are sent on a user's answers, but not on a 304, a redirect, or to anonymous callers and bots. The accepted values are in `accepted_scopes.txt`, checked against `operations.txt` at start-up; a 404 never captured gets no header.
- **GraphQL.** The same headers, plus `INSUFFICIENT_SCOPES` before execution for `User.email`, `requiresTwoFactorAuthentication` and `pendingMembers`: one error per selection, no data, abstract fragments skipped. Every captured refusal matches byte for byte.
- **Other fixes the capture found.** Each is a real fix, not a declaration:
  - the personas' bios (a user's bio is now modelled);
  - the org's description, visibility setting and plan, and real account times in the lab;
  - `Last-Modified` on `/user`, `/users/{u}`, `/orgs/{o}` and a pull request's commits;
  - `Vary` on a 204;
  - a redirect's headers;
  - a non-member asking about their own membership gets the 404, not the 302;
  - `Organization.name` defaults to the login in GraphQL;
  - `filled_seats` counts pending invitations;
  - a member past the scope check gets `pendingMembers`, not FORBIDDEN.
- **Replay bug fixed.** The replay's HTTP client followed the twin's 302 to `https://api.github.com/...`, so step 102 was calling real GitHub. It now never follows redirects and refuses any host but the twin's (`TestReplayStaysOffline`).
- **Declared, with causes.** Charlie is flagged (lower limits on minor resources, its invitation hidden from `pendingMembers`). Also declared: a legacy node ID for the commit dated 2020, the invitation `created_at` format, `secret_scanning_validity_checks_enabled` (not in the spec), and the shared budgets, weak ETags and `auto_init` causes in this scenario.
- **Not done, now in the backlog.**
  - [token-scopes](../backlog/token-scopes.md) (rewritten): REST enforcement, fields gated by `repo` or `read:org`, `public_repo`-only and scope-less tokens, 404 headers not captured, cost and order. All of these need new narrow tokens that a person approves.
  - [fine-grained-tokens](../backlog/fine-grained-tokens.md) (new).
  - [github-app-auth](../backlog/github-app-auth.md): installation tokens and `X-Accepted-GitHub-Permissions`. These need the App key from 1Password.
  - [token-lifecycle](../backlog/token-lifecycle.md): a classic PAT's headers compared with an OAuth app token's.
  - [spec-gaps](../backlog/spec-gaps.md) and [graphql-legacy-node-ids](../backlog/graphql-legacy-node-ids.md) (commit IDs).
- **Changed for later cards.** Every user token in a seed or test now needs `scopes`. The agreement tests read a GraphQL `INSUFFICIENT_SCOPES` as its own outcome (`adminOrgScope`).
