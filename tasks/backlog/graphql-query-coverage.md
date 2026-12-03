# GraphQL query coverage

`mise run fidelity` counts GraphQL scope by implemented fields (`fields.txt` against `docs/scope/graphql.txt`), not by recorded queries, so a milestone could read MET with a field never recorded. Parse each recorded query with gqlparser, resolve its selections against the schema, and report the in-scope fields and mutations no recording selects, the way the REST side reports operations with no recorded call. Then add it to the MET condition.
