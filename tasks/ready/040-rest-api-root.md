# 040: The REST API root

Depends on: none

Needs test org: to record `GET /` as each persona (the headers depend on the token). The anonymous body can be recorded without it.

## Goal

`GET /` (`meta/root`) answers as GitHub's API root does, so `gh auth status` reports the twin's viewer as logged in, with scopes.

## Context

Found 2026-12-02, pointing the `gh` CLI at the twin (card 041). `gh auth status --hostname github.localhost` says "The token in GH_TOKEN is invalid. Error: HTTP 501: not implemented (http://api.github.localhost/)". gh runs `query UserCurrent{viewer{login}}`, which works, and then `GET /` to read `X-OAuth-Scopes` off the answer. The twin's route table has `meta/root` answering not implemented (`internal/github/rest/routes_gen.go`).

On GitHub the root is a fixed object of URL templates (`current_user_url`, `repository_url`, …) rooted at the API's origin, with the usual auth, rate-limit and scope headers. Other consumers call it too, as a cheap auth and scope check or a health probe.

## In scope

- Record `GET /` anonymously and as alpha, admin and charlie: status, every header (`X-OAuth-Scopes`, `X-Accepted-OAuth-Scopes`, rate-limit resource and cost), body and ETag. Also `HEAD /` if a consumer uses it, and a bad token.
- Serve it through ogen like other implemented operations. The body is a documented constant rooted at `-api-url` or the origin each request reached, like other REST URLs ([REST organisation domain](../../docs/rest-organisation.md#decisions)). Add its line to `accepted_scopes.txt`.
- Docs: a line in [server.md](../../docs/server.md) or [rest-organisation.md](../../docs/rest-organisation.md).

## Done when

- [ ] `gh auth status --hostname github.localhost` against the twin shows alice logged in, with her token's scopes.
- [ ] The capture replays with nothing unexplained.
