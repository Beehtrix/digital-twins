# 003: GraphQL codegen spike

Depends on: 001, 002

## Goal

Decide how the twin's GraphQL server is generated from GitHub's public schema, and land a skeleton where every operation returns "not implemented".

## Context

The plan is `gqlgen`, schema-first, from GitHub's public schema, so the API's shape (names, types, nullability, enums, connections, interfaces and unions like `Node` and `Actor`) comes from the spec. The risk: the schema is very large (around 70k lines), and gqlgen may struggle with it or generate an unmanageable amount of code. The fallback is to trim the schema to the types reachable from the domain in [domain.md](../../docs/domain.md) and generate from that, keeping unimplemented fields as "not implemented" rather than dropping them where possible.

## In scope

- Try gqlgen on the full schema: does it generate, how long does it take, how big is the output, and does it compile in reasonable time.
- If needed, try trimming, and compare.
- Decide, and record the decision and the numbers in `docs/` (e.g. `graphql-codegen.md`), including how regeneration works when the vendored schema is refreshed.
- A skeleton GraphQL handler, served at `/graphql`, where every resolver returns a GraphQL error saying the field isn't implemented yet. Decide the exact error shape and record it.
- A test that sends a query and gets the "not implemented" error.

## Out of scope

- Real resolvers, the projection, and the server binary (card 008).

## Done when

- [ ] Decision recorded with the evidence.
- [ ] Generation is reproducible from a mise task or `go generate`.
- [ ] The skeleton compiles, generated code is excluded from linting, and `mise run check` passes.

## Outcome

- **Decision** ([GraphQL codegen](../../docs/graphql-codegen.md), with the numbers):
  - gqlgen generates the server from GitHub's **whole** schema, so validation and introspection match GitHub's schema exactly. No trimming.
  - A field gate (`internal/github/graphql/gate.go`) answers `NOT_IMPLEMENTED` for every field not listed in `fields.txt` (schema coordinates, empty for now). gqlgen runs field middleware for every field, including fields it reads straight from model structs, so an unimplemented field can't come back as a zero value. A test proves it for a model field.
  - The 316 resolvers gqlgen asks for (`Query` and `Mutation` fields) are generated from `unimplemented.gotpl` as `Unimplemented*` types that real resolvers embed. Nothing gqlgen writes is hand-edited.
  - Everything generated is committed (about 545k lines, 21 MB, about 1.35 MB compressed), so a clone builds without fetching specs.
- **Why not the alternatives:**
  - Forcing a resolver onto every field (the obvious way to stop silent zero values) doesn't build: the compile was stopped after 33 CPU-minutes at 16.5 GB.
  - Trimming to the organisation domain builds in 3 s, but out-of-domain fields become validation errors ("doesn't exist") instead of "not implemented", and introspection differs from GitHub's.
- **One schema patch:** gqlgen can't handle `type Query implements Node`, so `gen` drops `implements Node` from `Query` and fails if that line ever changes.
- **Error shape:** HTTP 200, the field `null`, `{"type": "NOT_IMPLEMENTED", "path", "locations", "message": "not implemented: Type.field"}`. That's GitHub's execution-error shape, with a `type` GitHub never sends. GitHub's `NOT_FOUND` shape and key order were observed on 2026-11-29. A small POST transport moves gqlgen's `extensions.type` to the top level. Recorded in domain.md's error table and decisions.
- **Costs to know about:**
  - Regenerating takes about 45 s and peaks at about 4.5 GB.
  - Rebuilding the generated package takes about 40 s and peaks at about 5 GB. Lint after a regeneration takes about 4.5 min once.
  - Edits to hand-written code are unaffected: tests and lint take a second or two, and the binary grows to about 10 MB with both APIs.
- **Regeneration:** `mise run gen`, which `verify` runs, is now also `go generate ./internal/github/graphql/...`. It's byte-stable. gqlgen is pinned as a `tool` in `go.mod`.
- **For later cards:**
  - Card 010: a field with arguments (connections such as `Organization.repositories`) is read from the model struct by default, with its arguments ignored. Mark it `resolver: true` in `gqlgen.yml`.
  - Card 010: implement a type's non-null fields together, because an unimplemented non-null field nulls its parent.
  - Card 010: list fields on concrete types, and use `extensions["type"]` for `NOT_FOUND` and `FORBIDDEN`.
  - Card 010: each `gqlgen.yml` change regenerates the exec package, so expect the regeneration costs above on each one.
  - Card 008: mount `graphql.New()` at `/graphql`. The 401 for anonymous callers and the viewer come with the callers work there.
- **New backlog idea:** `graphql-validation-errors.md`. gqlparser's validation messages and extensions differ from GitHub's graphql-ruby ones (observed).
