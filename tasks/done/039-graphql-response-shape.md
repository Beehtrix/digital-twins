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

## Outcome

gh's queries now validate. gqlgen's backstop validates with `backstopRules` (`graphql.go`): gqlparser's defaults less `OverlappingFieldsCanBeMerged`, whose `SameResponseShape` compared return types under two object types and refused gh's `PullRequestByNumber`. The narrower rule is the twin's own, from card 030 (`validate_merge.go`): nothing compared under two object types, at any depth, and every same-parent check kept (fields, arguments, return types, between an interface and its object too), in graphql-ruby's words. With the twin's rule doing the job, the backstop had nothing left to catch. `docs/graphql-codegen.md` "Rules that differ from the spec" has the details.

- **Fidelity:** unchanged. `validation` stays at 100.0%, step 068 included, with nothing unexplained (total 94.3% rebased onto 031). No recorded step sent a query the old backstop refused.
- **The gh sweep.** `scripts/gh-queries.sh` runs gh 2.105.0's read commands against a local twin with `GH_DEBUG=api`: `pr view`, `pr list`, `pr status`, `pr checks`, `pr diff`, `repo view`, `repo list`, `repo clone` and `auth status`, by number, branch and URL, with filters, and each `--json` field alone and all together. It keeps the 243 distinct queries in `internal/github/graphql/testdata/gh-queries.json`. It talks only to the twin: `GH_HOST=github.localhost` through `HTTP_PROXY`, HTTPS to a closed port, and a base-world fake token. `TestValidationAcceptsGhQueries` sends them all to the base world: each runs, failing only with "not implemented". `TestBackstopRulesStricterThanGitHub` runs them through each of gqlparser's default rules. **Only `OverlappingFieldsCanBeMerged` refuses any**, 7 queries in all: `pr view` (default, by branch, `--json reviewRequests`, all fields) and `pr list --json` with `reviewRequests`. A gqlparser upgrade or a new gh query that trips another rule fails that test. gh sends no introspection, so `MaxIntrospectionDepth` (already in backlog `graphql-validation-believed`) wasn't hit.
- **gh now:** `gh pr view 1 -R acme/api --json reviewRequests` resolves. Default `gh pr view` (and `--comments`) gets past validation and fails with "not implemented" on `PullRequest.autoMergeRequest`, `maintainerCanModify`, `headRepositoryOwner` (037), `IssueComment.includesCreatedEdit`, `isMinimized`, `minimizedReason`, `viewerDidAuthor`, and `Commit.statusCheckRollup`. Every other command in the sweep either succeeds or fails with "not implemented". Card 041's table should add `IssueComment.viewerDidAuthor` to the `--comments` row, and add the default `pr view` to the rows for those fields.
- **Tests (believed):** `TestValidationAcceptsShapesAcrossObjectTypes` covers gh's shape and the same thing a level down, through the twin's rules and the backstop. `TestValidationRefusesConflictsUnderOneParent` pins the same-parent refusals: one type twice, an interface's `String` against its object's `String!` (`return_type`), an interface and an object, and a conflict a level down.
- **Card 043:** `scripts/capture/graphql-shape.sh` is written but not run. Admin makes a team with read on `sandbox-a`. Alpha opens a PR and requests bravo and the team. As alpha, it then sends gh's exact query and the smallest forms of each case. Teardown deletes the team and the branch and closes the PR. Its queries were checked against the twin only, not GitHub. Still uncertain until it runs: under two object types, a leaf against an object, different arguments and a deeper shape (all accepted); under one parent, an interface and its object differing in nullability (refused, as the spec says). It's listed in `docs/raw-captures.md`.
