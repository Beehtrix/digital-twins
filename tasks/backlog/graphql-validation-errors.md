# GraphQL validation errors in GitHub's shape

Needs test org: yes. Each rule's answer is recorded first.

GitHub's GraphQL API runs on graphql-ruby; the twin validates queries with gqlparser (through gqlgen). They agree on what's valid, because both use GitHub's schema, but not on how they say it. Observed 2026-11-29, for `query { viewer { login noSuchField } }`:

```json
{
  "errors": [
    {
      "path": ["query", "viewer", "noSuchField"],
      "extensions": { "code": "undefinedField", "typeName": "User", "fieldName": "noSuchField" },
      "locations": [{ "line": 1, "column": 24 }],
      "message": "Field 'noSuchField' doesn't exist on type 'User'"
    }
  ]
}
```

gqlparser says `Cannot query field "noSuchField" on type "User".`, with no `path` and no `extensions`. A consumer that matches on `extensions.code` or the message would see the difference.

Idea: record GitHub's answer for each validation rule a consumer is likely to hit (unknown field, unknown argument, missing required argument, wrong argument type, unknown type in a fragment, parse error), then map gqlparser's rule to GitHub's code, message and path in the twin's transport (`internal/github/graphql/graphql.go`), where errors are already rewritten into GitHub's shape. Also record the HTTP status for each, and for GET and for a non-JSON body.

The [fidelity replay](../../docs/fidelity.md) declares these for `reads` ("GraphQL validation errors are gqlgen's, not GitHub's"): message wording, `extensions.code` (`undefinedField` and friends against `GRAPHQL_VALIDATION_FAILED`), the `path` that starts with the operation, and `extensions.typeName`, `name`, `argumentName`, `className`.
