# 030: GraphQL validation errors in GitHub's shape

Depends on: 029

Needs test org: no. The `validation` capture (2026-12-02) holds GitHub's answer to each rule.

## Goal

A malformed or invalid GraphQL request gets GitHub's exact error: message, `extensions.code` and its fields, `path`, `locations`, and whether `data` is present.

## Context

Backlog: [graphql-validation-errors](../backlog/graphql-validation-errors.md). gqlgen's validator answers in its own words. What the capture shows:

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
