# 043: Record where GitHub's field-conflict check stops

Depends on: 039

Needs test org: yes, all of it. Run the capture script that card 039 wrote (`scripts/capture/`) as alpha.

## Goal

Card 039's narrower `OverlappingFieldsCanBeMerged` rule, which is "believed", is checked against GitHub's answers, and those answers replay in `mise run fidelity`.

## Context

Card 039 dropped gqlparser's shape check across fragments on disjoint object types, so that gh's `PullRequestByNumber` (`...on User{name}` next to `...on Team{name}`) validates. It kept every same-parent check, following the spec where graphql-ruby's line was unknown.

## In scope

- As alpha: gh's `reviewRequests` query against a lab pull request with a team and a user requested; the smallest form (`...on User{name} ...on Team{name}` under a union field); a same-parent nullability conflict (`x: name` under `... on User` twice, once from a `String!` field); and whatever else card 039's Outcome lists as uncertain.
- Two variable cases (review fixes, 2026-12-02): whether `$s: IssueState!` passed where `[IssueState!]` is expected is accepted (the spec and the twin refuse it as a list dimension mismatch; if graphql-ruby coerces the item to a list, it is the one place the twin may refuse a query GitHub runs); and where a variable's type mismatch inside a fragment is reported (the twin: at the argument in the fragment, once per operation that reaches it; graphql-ruby may check a fragment against the operation before it in the document instead, or not at all when the fragment comes first).
- Commit the capture, add it to the `validation` scenario or a new one, and fix the rule wherever GitHub disagrees.
- [graphql-codegen.md](../../docs/graphql-codegen.md): move what's confirmed from believed to captured.

## Done when

- [ ] The capture replays with nothing unexplained, and the `validation` scenario still matches.

## Outcome

Done 2026-12-03 on a machine with the persona tokens (admin made a team, alpha did the rest). Capture: `captures/20261203T121125Z-graphql-shape` (70 exchanges); scenario `graphql-shape`, lab chapter `internal/fidelity/lab/graphql_shape.go`. `mise run fidelity`: 0 unexplained; the scenario scores 95.4% (the rest is the missing team, declared), total 95.4% across 21 scenarios (was 95.4% across 20; `validation` still 100.0%). Three earlier runs of the script (sandbox-a #12 to #14, aborted while the script was still being fixed) took PR numbers the lab now tells too, so #15 matches.

**Settled** ([graphql-codegen.md](../../docs/graphql-codegen.md#rules-that-differ-from-the-spec)):

- Card 039's rule was right: gh's `PullRequestByNumber`, the same name as `String` and `String!`, different fields under one alias (nullable and not), a leaf against an object, and different arguments or a deeper shape under two object types are all accepted; two different fields, a level down, and two argument lists under one parent are refused.
- **One fix, argument text:** GitHub prints the conflict's arguments `{first:"1"}`, quoted whatever the type; the twin printed `{first: 1}`. Fixed in `printArguments`.
- `IssueState!` where `[IssueState!]` is expected is refused, as the twin does: no coercion, so the twin refuses nothing GitHub runs.
- **A fragment's variable mismatch** is not checked per operation that reaches it. GitHub checks it once, against the operation before the fragment in the document (reached or not), and not at all if the fragment comes first or a good operation sits between the bad one and the fragment. The twin did it per reaching operation (an extra error with two bad operations, an error with the fragment first). `validate` now follows GitHub, and the backstop drops gqlparser's `VariablesInAllowedPosition`, which has the spec's behaviour. Pinned by the replay and a unit test.
- **Not askable:** an interface field retyped by an implementer (nullability) doesn't exist anywhere in GitHub's schema (checked all 711 pairs), so that case is dropped from the script; the twin's check stays, believed.

**Declared:** the team requested next to bravo (`causeTeams`, 41 values: REST `teams` and GraphQL's `Team` node), since the twin has no teams (new backlog: [teams-domain](../backlog/teams-domain.md)). The capture lib's `gql` now takes `OPNAME=` for `operationName`.

**For a later card:** a variable used in a fragment that no operation precedes is never checked for being undeclared or mismatched; only the mismatch case was captured, so `variableNotDefined` in that position is still believed.
