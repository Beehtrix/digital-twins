# GraphQL codegen

> How the twin's GraphQL API is generated from GitHub's public schema: gqlgen on the whole schema, a field gate that answers "not implemented" for everything not listed, and why (card 003).

## Decision

- **gqlgen on GitHub's whole schema.** The twin serves exactly GitHub's schema: every type, field, argument, enum, interface and union, and the same introspection. A query that's valid against GitHub is valid against the twin, and one that isn't fails validation the same way (with a different message; see [validation errors](#validation-errors)). One patch is needed (below).
- **A field gate decides what's served.** `internal/github/graphql/fields.txt` lists the implemented fields as schema coordinates (`Organization.login`). gqlgen runs field middleware for every field it resolves, including fields read straight from a model struct, so the gate (`gate.go`) answers `NOT_IMPLEMENTED` for every field not listed, before a resolver or struct field is read. An unimplemented field can't come back as a zero value, an empty list or a default.
- **Generated "unimplemented" resolvers as a backstop.** gqlgen asks for resolvers only for the fields of `Query` and `Mutation` (316 of them), and for the fields `gqlgen.yml` marks `resolver: true`. They're generated from `unimplemented.gotpl` as `Unimplemented`, `UnimplementedQuery` and `UnimplementedMutation`, which answer "not implemented" too. Real resolvers embed them and override what they implement, like ogen's `UnimplementedHandler` or gRPC's `Unimplemented…Server`. They're never hand-edited, so a schema refresh regenerates them.
- **Everything generated is committed**, so a clone builds and `go install` works without fetching specs.

```mermaid
flowchart LR
  req[POST /graphql] --> v{Valid against GitHub's schema?}
  v -- no --> ve[200, errors, no data]
  v -- yes --> f[Each field] --> g{In fields.txt?}
  g -- no --> ni[null + NOT_IMPLEMENTED error]
  g -- yes --> r[Resolver or model field]
  r --> u[Unimplemented backstop until written]
```

## Evidence

Measured 2026-11-29 on the pinned schema (76,600 lines: 1,051 object types, 50 interfaces, 48 unions, 273 enums, 432 input types, 332 mutations), gqlgen v0.17.98, Go 1.27.4, on an Apple Silicon laptop.

|  | Whole schema, gqlgen defaults (chosen) | Whole schema, a resolver forced on every field | Trimmed to the organisation domain |
| --- | --- | --- | --- |
| Generates as published | No: one patch (`Query implements Node`) | same | same |
| Generated Go | 545k lines, 21 MB (exec 491k, models 52k, resolvers 1.3k), about 1.35 MB gzipped | 547k lines, plus 6,688 resolver stubs | 24k lines |
| Generation | 43 s, 4.6 GB peak; a few seconds when nothing changed, so `mise run verify` takes about 12 s | finished, then gqlgen's closing compile ran away (next row) | 4 s |
| Build of the generated package | 26 s alone, 38 s with the package's tests, 4.9 GB peak; 35 s cold | not finished: stopped after 33 CPU-minutes at 16.5 GB | 3 s |
| Lint after a regeneration | 37 s (generated packages left out; 268 s with them) | n/a | n/a |
| Binary (with the REST API) | 10 MB; 7 MB heap after `New` | n/a | n/a |
| Out-of-domain fields | `NOT_IMPLEMENTED` | `NOT_IMPLEMENTED` | validation error: the field doesn't exist |

What it means day to day: editing hand-written code costs nothing extra (tests and lint in a second or two, as the generated packages are cached). Regenerating (a schema refresh, or a change to `gqlgen.yml`, such as marking a field `resolver: true`) costs about 45 s to generate, 40 s to rebuild and 40 s to lint, and needs about 5 GB of memory. The cost is in gqlgen's execution code, which grows with the schema, not with what's implemented.

Forcing a resolver onto every field is the obvious way to stop gqlgen reading unimplemented fields from structs. The generated code is barely bigger, but the compiler can't cope, probably because every object's marshaller becomes hundreds of concurrent resolver closures (not investigated further). The gate gets the same guarantee without that.

`mise run check` and `verify` leave `exec` and `model` out of the packages they lint. Lint ignores issues in generated code anyway, but it still analyses it, which is most of the 268 s.

## The patch

GitHub declares `type Query implements Node`. gqlgen can't use the root query type as an implementation of an interface: the generated `Node` marshaller calls the root marshaller with an object it doesn't take, and binding `Query` to a hand-written type that implements `Node` fails the same way. `gen` drops `implements Node` from `Query`, and fails if that line no longer appears exactly once, so a schema refresh can't drift past it silently.

The visible difference: introspection doesn't list `Node` among `Query`'s interfaces, and `... on Node` inside `relay` doesn't match. `Query.id` is still there. No consumer is known to rely on this.

## Not implemented

```json
{
  "data": { "organization": null },
  "errors": [
    {
      "type": "NOT_IMPLEMENTED",
      "path": ["organization"],
      "locations": [{ "line": 1, "column": 3 }],
      "message": "not implemented: Query.organization"
    }
  ]
}
```

- It's shaped like GitHub's own execution errors. GitHub's `NOT_FOUND` (observed 2026-11-29) is `{"type", "path", "locations", "message"}` with HTTP 200, and `type` is a top-level key, not an extension. `NOT_IMPLEMENTED` is a `type` GitHub never sends, so a consumer can't mistake it for GitHub. The message names the field by its schema coordinate.
- The field is `null` and GraphQL's usual rules follow: when the field is non-null (`login: String!`, `viewer: User!`), the `null` moves up to the nearest nullable parent, so `{ viewer { login } }` gives `"data": null`. That's correct GraphQL, and it's what GitHub does for its own errors on non-null fields, but it means one unimplemented non-null field blanks its whole parent. Implement the non-null fields of a type together.
- gqlgen puts custom keys in `extensions`. The twin's POST transport (`graphql.go`) moves an error's `type` to the top level, with GitHub's key order. Later GitHub errors (`NOT_FOUND`, `FORBIDDEN`) use the same route: set `extensions["type"]`.

## Validation errors

A query that isn't valid against the schema doesn't execute: no `data`, just `errors`, as on GitHub. But gqlgen validates with gqlparser and GitHub with graphql-ruby, so the messages and extensions differ. GitHub says `Field 'noSuchField' doesn't exist on type 'User'` with `extensions.code: "undefinedField"` and a `path`; gqlparser says `Cannot query field "noSuchField" on type "User".` without them. Mapping them is [a backlog idea](../tasks/backlog/graphql-validation-errors.md).

One rule is intentionally not the spec: GitHub lets fields that share a response name differ in nullability (and even in named type) when they sit on **distinct concrete object types** in inline fragments (`User.name: String` against `Team.name: String!` in gh's `PullRequestByNumber` query). gqlparser's `OverlappingFieldsCanBeMerged` rejects that. The twin replaces that rule per executor (`overlapping_fields.go`) so it skips the shape check for mutually exclusive parents, matching GitHub, while still rejecting same-parent conflicts such as `{ viewer { x: login x: name } }`.

## The one ungated field

`Query.relay` isn't gated: gqlgen writes it as "return an empty root object" with no middleware, so `{ relay { ... } }` resolves, to the same `Query`. Everything under it is gated like any other field, and GitHub's `relay` is the same value, so nothing wrong can come back through it. It is the only field known to skip the gate.

## Directives are no-ops

The schema's three directives (`@docsCategory`, `@preview`, `@possibleTypes`) are GitHub's documentation metadata. gqlgen runs a directive wherever the schema puts one (on an input object or an enum as an argument is read, on a field as it is resolved) and fails with "directive ... is not implemented" if the `DirectiveRoot` has no function for it, so `directives()` in `graphql.go` passes each through. Card 003's tests never queried a field with an input object argument, so this surfaced in card 010 with `orderBy`.

## Running one field at a time

gqlgen resolves the fields of a selection in goroutines. The twin is single-threaded: every read releases due events from the log, which isn't safe to call concurrently, and the server's lock covers the request, not the fields inside it. The gate holds a mutex around each field it lets through, so resolvers run one at a time, and `writeResponse` sorts the errors into document order (by the location of the field, then the list index) so a response doesn't depend on which goroutine finished first. A test with two failing root fields fails without it.

## Implementing a field

1. Add its coordinate to `fields.txt`, on the concrete type (`Organization.login`, not `Actor.login`). `New` fails if a listed field isn't in the schema.
2. If it's a field of `Query` or `Mutation`, override the method on a type that embeds `UnimplementedQuery` (the organisation domain's are in `resolver.go`).
3. Otherwise gqlgen reads it from the model struct, so the code that builds the model sets it (`convert.go`). A field with arguments (connections such as `Organization.repositories(first:, after:, orderBy:)`), or one that reads the projection or depends on the viewer, is also read from the struct by default, ignoring the arguments, so mark it `resolver: true` in the `models:` section of `gqlgen.yml`, regenerate, and implement the generated method on a type that embeds its `Unimplemented...`. Forcing a resolver on a handful of fields is fine; forcing it on every field doesn't build (above). Card 010 marked 17; regenerating after the change took about the time above.

## Regenerating

    mise run gen    # refresh.sh (verify the pinned specs), then go generate

- `go generate ./internal/github/graphql/...` runs `gen` (patch the schema into `schema.graphql`, remove the old resolvers), then gqlgen, then `gen -mark` (gqlgen writes its notice after the `package` clause, where Go doesn't see a file as generated, so `-mark` puts the standard header above it and formats the file).
- To move the schema pin: `specs/github/refresh.sh update`, then `mise run gen`, and review the diff of `schema.graphql` and the generated code.
- `mise run verify` runs `gen` first, so the generated files can't drift from the pin. The output is byte-stable.
- gqlgen is pinned in `go.mod` as a `tool`. Generated Go files carry the `DO NOT EDIT` header, so lint skips them. `schema.graphql` is excluded from oxfmt.
