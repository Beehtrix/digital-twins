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
- [ ] Generation is reproducible from a devbox script or `go generate`.
- [ ] The skeleton compiles, generated code is excluded from linting, and `devbox run check` passes.
