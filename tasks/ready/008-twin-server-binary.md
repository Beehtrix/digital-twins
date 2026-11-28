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
