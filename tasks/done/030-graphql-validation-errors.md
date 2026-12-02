# 030: GraphQL validation errors in GitHub's shape

Depends on: 029

Needs test org: no. The `validation` capture (2026-12-02) holds GitHub's answer to each rule.

## Goal

A malformed or invalid GraphQL request gets GitHub's exact error: message, `extensions.code` and its fields, `path`, `locations`, and whether `data` is present.

## Context

Backlog: graphql-validation-errors (removed by this card). gqlgen's validator answers in its own words. What the capture shows:

- Every answer is a 200, except a body that isn't JSON (400 "Problems parsing JSON") or isn't an object (400 "Body should be a JSON object"), both REST-shaped with `documentation_url` `https://docs.github.com/graphql`.
- Static validation errors have no `data` key. Their `path` starts with the operation (`["query UnknownField", "viewer", "nope"]`, `["fragment F"]`, `[]` for document-level rules), and `extensions` carry a camelCase `code` (`undefinedField`, `argumentNotAccepted`, `missingRequiredArguments`, `argumentLiteralsIncompatible`, `missingRequiredInputObjectAttribute`, `selectionMismatch`, `undefinedType`, `cannotSpreadFragment`, `useAndDefineFragment`, `infiniteLoop`, `variableNotDefined`, `variableNotUsed`, `variableMismatch`, `uniquelyNamedOperations`, `fieldConflict`, `undefinedDirective`, `missingSubscriptionConfiguration`) and rule-specific fields (`typeName`, `fieldName`, `argumentName`, …). More than one error comes back together.
- Parse errors have only `message` ("Expected NAME, actual: (none) (\"\") at [1, 31]") and `locations`.
- Variable coercion errors have `extensions.value` and `problems`, no `path`.
- Pagination argument errors are execution errors with `data` (`organization: null`) and a `type`: `MISSING_PAGINATION_BOUNDARIES`, `EXCESSIVE_PAGINATION`, `INVALID_PAGINATION`, and both `first` and `last` (no type). Check what the twin already does with these.
- Body-level: an empty or non-string `query` is "A query attribute must be specified and must be a string."; variables that aren't an object "Failed to parse variables"; an unknown `operationName` "No operation named \"Nope\""; two operations and no name "An operation name is required".
- Introspection (`__typename`, `__type`) works.
- Not kept: `GET /graphql?query=...` answered 200 with the whole introspection schema, ignoring the query (seen, 7 MB, left out of the capture).

## In scope

Map gqlgen's validation, parse and coercion errors to GitHub's shape for every rule in the capture, with tests. Where gqlgen's rule set differs from GitHub's (one error where GitHub gives two, or a rule GitHub doesn't apply), follow the capture. Remove the `validation` declarations this fixes.

## Done when

- [ ] Every `validation` step matches or has a declared root cause.
- [ ] docs/graphql-codegen.md (or a new doc) says how errors are mapped, captured against believed.

## Outcome

A request that shouldn't run now gets GitHub's answer. The POST transport checks it itself, in GitHub's order, before gqlgen sees it: the body (`request.go`), parsing (`parse_errors.go`), choosing the operation, static validation of the whole document with graphql-ruby's rules (`validate.go`, `validate_merge.go` for field conflicts), and the chosen operation's variables (`validate_values.go`). gqlgen still validates after, as a backstop, in its own words and `GRAPHQL_VALIDATION_FAILED` code, so a rule the twin misses shows rather than passing as GitHub's. `docs/graphql-codegen.md` "Validation errors" has the flow and a table of every rule: code, fields, message, captured or believed.

- Fidelity: `validation` 79.4% → 100.0% (no divergences), `reads` 92.0% → 92.9%, total 87.8% → 88.0% on the base this card started from (93.0% → 93.2% rebased onto 034). Removed: both declarations in `declarations_030_validation.go` (file and its `Declarations()` line deleted) and `graphQLDeclarations` in `declarations.go` (the `reads` one). None remain for this cause.
- Tests: `TestValidationCaptureExactly` posts every error exchange of the `validation` and `reads` captures that needs no data and compares status and body exactly; `TestValidationBelieved` pins the believed rules; `TestValidationAcceptsValidQueries` checks tricky valid queries (repeated fields, exclusive inline fragments, variables with defaults, list coercion, introspection) still run.
- Decisions: the twin writes its own validator rather than rewording gqlparser's errors, because GitHub places errors where gqlparser doesn't (a fragment's `...`, a directive's `@`, the field for a bad literal, the argument for a variable mismatch, the operation for an unused variable), reports differently (one error per field for missing arguments, one per fragment in a cycle, one per name for duplicate operations, a nested error instead of the whole literal's), and stops at a scalar with selections or a subscription. Where GitHub gives a field conflict it doesn't also give a return-type one (captured), and return types are compared only under one parent, since GitHub runs gh's `...on User{name} ...on Team{name}` (card 039's evidence). At the end of the document a parse error is at the last token (`reads` 061 settled it).
- Pagination: GitHub names the connection in the "excessive" and "first and last" errors only when `totalCount` is selected ("on the connection" with `nodes` alone, the `validation` capture; named with `totalCount`, `reads` and `limits`). `connArgs` now follows that; `docs/domain.md` says so.
- Found and fixed in the replay: a request body the capture kept as a string (because it wasn't JSON) was sent JSON-encoded, so "not json" reached the twin as a JSON string. It is now sent as it was (`internal/fidelity/replay.go`, noted in `docs/fidelity.md`).
- Believed, not captured, and listed in the doc: argument and return-type conflicts, named impossible spreads, fragments on leaves, directive placement and repeats, duplicate names, enum, input object and list variable explanations, `variables` sent as a JSON string, "anonymous query", the order of errors of different rules, and GitHub's own scalars taking any scalar. Card 039 is now smaller: the twin's own rules already accept gh's cross-type shape (`TestValidationAcceptsShapesAcrossObjectTypes`); what's left is gqlgen's backstop (`OverlappingFieldsCanBeMerged` in gqlparser's default rules) and the gh query sweep. New backlog idea: [graphql-validation-believed](../backlog/graphql-validation-believed.md) to capture them (and `GET /graphql`). The promoted backlog idea graphql-validation-errors is removed.
