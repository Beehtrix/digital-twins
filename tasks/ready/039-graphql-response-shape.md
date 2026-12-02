# 039: GraphQL accepts what GitHub accepts

Depends on: none (touches the same code as 030; do it after 030 if both are in flight)

Needs test org: no. Recording the queries below, to turn "believed" into "known", is card 043.

## Goal

The twin doesn't refuse a GraphQL query that GitHub runs. The first case is gh's own `PullRequestByNumber`, which `gh pr view` sends.

## Context

Found 2026-12-02, pointing the `gh` CLI at the twin (card 041). `gh pr view 1 -R acme/api`, and `--json reviewRequests`, fail before anything runs:

    GraphQL: Fields "name" conflict because they return conflicting types "String" and "String!". Use different aliases on the fields to fetch both if this was intentional.

gh 2.105.0 sends (from `GH_DEBUG=api`):

```graphql
reviewRequests(first: 100) { nodes { requestedReviewer {
  __typename, ...on User{login,name}, ...on Bot{login}, ...on Team{organization{login} name, slug}
} } }
```

`User.name` is `String` and `Team.name` is `String!` (`specs/github/schema.docs.graphql`). The spec's `OverlappingFieldsCanBeMerged` has a `SameResponseShape` check that compares fields even when their parents are different object types, so the query is invalid by the spec. gqlparser (v2.5.64, `validator/rules/overlapping_fields_can_be_merged.go`) enforces it. GitHub runs on graphql-ruby, and gh's `pr view` works on github.com for every gh user, so GitHub doesn't enforce it. That is believed, not yet recorded.

GitHub does apply the rest of the rule. The `validation` capture's step 068 (`query Conflict { viewer { x: login x: id } }`) is refused with `fieldConflict`, "Field 'x' has a field conflict: login or id?". So the twin must keep the same-parent and different-fields checks, and drop only the shape check across fragments on disjoint object types. Card 030 maps gqlparser's errors to GitHub's words; this card is about a rule GitHub doesn't apply at all, which 030's "a rule GitHub doesn't apply" line touches but doesn't name.

## In scope

- Replace or wrap gqlparser's rule so the twin accepts what the capture accepts and refuses what it refuses. gqlparser can drop a rule from its default set (`validator.RemoveRule`, `ValidateWithRules`), and gqlgen's executor validates with that set. Write the narrower rule, keeping every same-parent check. Where graphql-ruby's line is uncertain (a nullability conflict under the same parent), follow the spec and mark it believed.
- Run every query gh 2.105.0 can send for the implemented domains through validation, and list any other rule gqlparser applies that GitHub doesn't. Card 041 has the commands. The easy way to get the queries is `GH_DEBUG=api` with `HTTP_PROXY` pointed at a closed port: gh prints each query and nothing reaches a server.
- Write the capture script for card 043 (the queries listed there), following `scripts/capture/lib.sh`; only running it needs the org.
- Docs: [graphql-codegen.md](../../docs/graphql-codegen.md) says which validation rules differ from the spec and why.

## Done when

- [ ] `gh pr view 1 -R acme/api --json reviewRequests` resolves against the twin, given the fields it selects are implemented. Any other failure must be "not implemented", not validation.
- [ ] The `validation` scenario still matches, including step 068.
- [ ] Tests cover the accepted cross-type case and the refused same-parent cases, labelled believed.
- [ ] Card 043's capture script exists under `scripts/capture/`, not yet run.
