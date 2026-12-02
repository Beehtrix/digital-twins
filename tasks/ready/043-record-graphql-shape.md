# 043: Record where GitHub's field-conflict check stops

Depends on: 039

Needs test org: yes, all of it. Run the capture script that card 039 wrote (`scripts/capture/`) as alpha.

## Goal

Card 039's narrower `OverlappingFieldsCanBeMerged` rule, which is "believed", is checked against GitHub's answers, and those answers replay in `mise run fidelity`.

## Context

Card 039 dropped gqlparser's shape check across fragments on disjoint object types, so that gh's `PullRequestByNumber` (`...on User{name}` next to `...on Team{name}`) validates. It kept every same-parent check, following the spec where graphql-ruby's line was unknown.

## In scope

- As alpha: gh's `reviewRequests` query against a lab pull request with a team and a user requested; the smallest form (`...on User{name} ...on Team{name}` under a union field); a same-parent nullability conflict (`x: name` under `... on User` twice, once from a `String!` field); and whatever else card 039's Outcome lists as uncertain.
- Commit the capture, add it to the `validation` scenario or a new one, and fix the rule wherever GitHub disagrees.
- [graphql-codegen.md](../../docs/graphql-codegen.md): move what's confirmed from believed to captured.

## Done when

- [ ] The capture replays with nothing unexplained, and the `validation` scenario still matches.
