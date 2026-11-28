# 008: Twin server binary

Depends on: 003, 004, 007

## Goal

A single binary that serves the GitHub twin: GraphQL and REST on one host like `api.github.com`, plus the `/_twin` control plane.

## Context

Brings together the GraphQL skeleton (003), the REST skeleton (004) and the projection (007). Every source of events goes through the one append function, including the control plane.

## In scope

- `cmd/<name>/`: choose and record the name. Flags or env for the listen address, the seed file, the clock mode and step, and the random seed.
- Routing: `/graphql`, REST paths, and `/_twin/...`.
- Control endpoints: `POST /_twin/events` (append JSONL events), `GET`/`POST /_twin/clock` (read, set or advance), and something to read the current sequence.
- Loading a seed JSONL at startup.
- Callers: the organisation domain answers differently depending on who's asking, so the server must know the viewer. Map each bearer token to an actor declared in the event log: a user, or an App installation. No token means an anonymous caller. An unknown token gets GitHub's 401. Real App JWTs and installation token minting are a backlog idea (`github-app-auth`).
- An end-to-end test: start the server in-process, seed events, advance the clock, call as two different viewers, and get "not implemented" from both APIs.

## Out of scope

- Real GraphQL resolvers and REST handlers (010, 011).
- Fault injection (backlog).

## Done when

- [ ] The binary runs locally with a documented command in `README.md`.
- [ ] Control plane endpoints are tested.
- [ ] `mise run check` passes.

## Outcome

Built, all in [docs/server.md](../../docs/server.md) (linked from AGENTS.md):

- **`cmd/github-twin`**: flags, each with a `GITHUB_TWIN_*` environment fallback, for the listen address, seed file, clock mode (`step`, `manual`, `wall`), start and step, and random seed. Graceful shutdown. README.md has the run command and a curl walk-through.
- **`internal/twin`**: assembles the log, clock, projection and random source. The projection is bound to the log (`Bind(Log.Release)`), and every read goes through `Projection.Read`; there is no bypass.
- **`internal/server`**: `/graphql`, `/_twin/...`, and REST for everything else. API requests run in `Twin.Exclusive` and their responses are buffered until the lock is released.
- **`internal/github/auth`**: resolves the viewer for both APIs; REST and GraphQL call it.
- **Control plane**: `GET /_twin/status` (sequence, clock, pending, dropped count, broken), `GET`/`POST /_twin/events` (JSONL out and in), `GET`/`POST /_twin/clock` (set or advance), `GET /_twin/dropped` (`Log.Dropped()`). Errors map to 400, 409, 413, 422 or 500 by class.
- **Eventlog additions**: `Log.DecodeDraft` (strict JSONL line to a draft, `at` optional, `seq` refused) and `Event.MarshalJSON`.

Decisions (recorded in docs/server.md):

- **One mutex**, held for each whole API request and control operation, not a goroutine owning the twin. A handler reads the twin directly and sees one consistent state for its whole request. Tests run many goroutines under `-race`.
- **Tokens are `token_issued` events** (organisation domain; holder a user or an App's bot; users issue their own, the harness issues bot tokens), stored in a `tokens` table and read with `Reader.ViewerForToken`. A future-dated token isn't a credential until the clock gets there. They never expire or get revoked, and a bot's token survives its App's uninstall (believed, not like GitHub; new backlog idea `token-lifecycle`).
- **Observed against real GitHub on 2026-11-29**, copied by the twin and recorded as "observed, not yet a recording": a bad or empty token is 401 `Bad credentials` on any known route (public data too), after route resolution and before the version check (no version header on the 401); a bare-word or Basic header is 401 `Requires authentication`; `/graphql` answers a bad token with the same 401 before reading the body, and **no token with a 403 `API rate limit exceeded for <ip>` and a graphql rate limit of 0**. domain.md said anonymous GraphQL was a 401; it is corrected there (error shapes, the viewer table, open question 26).
- **The default clock start is the seed's last event** (else 2026-01-01), so a seed is fully visible unless `-clock-start` is earlier. A fixed default would silently schedule a seed dated after it.
- **A broken twin answers 500** (not 503, which consumers retry as transient) with the cause, logs it once, and still serves `/_twin/status`.
- **The binary is `github-twin`**, so a Buildkite twin on the same engine is `buildkite-twin`.
- `POST /_twin/events` is not atomic: it stops at the first bad line and keeps the earlier ones, since the log is append-only. A seed at startup is all or nothing.

Deferred: real resolvers and handlers (010, 011), anonymous REST per operation (011: the twin passes anonymous callers through to the operation), fault injection, rate-limit and scope headers, Basic auth, token expiry and revocation (backlog `token-lifecycle`), a request log.

For later cards:

- **009**: the builder should emit `token_issued` for each persona (the user for its own, `twin` for a bot), and seed files need no blank lines (`Load` rejects them, found while testing; a leading or trailing blank line fails with a decode error). Run the base world with the default clock start, or `-clock-start` to schedule its later stories.
- **010 and 011**: add a `*orgproj.Reader` parameter to `graphql.New` and `rest.New`; `server.New` passes `Twin.Reader()`. The viewer is `auth.ViewerFrom(ctx)`. Handlers run under the lock, so they need none. `TestHandlerSeesViewerAndReader` is the pattern. `rest.New` and `graphql.New` already take the `*auth.Authenticator`, so those signatures changed from 003 and 004 (`rest.New(clock, authn)`, `graphql.New(authn)`).
- **017**: add the PR domain to `twin.domains()` and its module to `twin.New`'s `projection.New(...)`.
- No card needs correcting. `.golangci.yml` gained a `_test.go` exclusion for gosec G101, because test tokens like `alice-token` look like credentials.
