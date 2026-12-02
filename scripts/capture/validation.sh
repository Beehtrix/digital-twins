#!/usr/bin/env bash
# Capture: GitHub's GraphQL validation and parse errors, one rule at a time
# (backlog: graphql-validation-errors), and the REST body errors a consumer
# can hit on reads. Read-only, as alpha. See docs/raw-captures.md.
set -euo pipefail
here=$(dirname "$0")
. "$here/lib.sh"

RUN=$(date -u +%Y%m%dT%H%M%SZ)
capture_start "$RUN-validation"

q() { # <label> <query> [variables-json]
  note "$1"
  gql alpha "$2" "${3:-}"
}

q "parse error: unclosed brace" 'query Broken { viewer { login }'
q "parse error: stray token" 'query Stray { viewer { login } } }'
q "parse error: empty document" ''
q "unknown field" 'query UnknownField { viewer { login nope } }'
q "unknown field, two of them" 'query UnknownFields { viewer { nope1 } organization(login: "ghtwin-lab") { nope2 } }'
q "unknown field on the root" 'query UnknownRoot { nope }'
q "unknown argument" 'query UnknownArg { viewer { repositories(first: 1, nope: 1) { totalCount } } }'
q "missing required argument" 'query MissingArg { organization { login } }'
q "missing first and last on a connection" 'query NoFirst { organization(login: "ghtwin-lab") { repositories { nodes { name } } } }'
q "first and last both" 'query FirstLast { organization(login: "ghtwin-lab") { repositories(first: 1, last: 1) { nodes { name } } } }'
q "first over 100" 'query FirstOver { organization(login: "ghtwin-lab") { repositories(first: 101) { nodes { name } } } }'
q "first negative" 'query FirstNeg { organization(login: "ghtwin-lab") { repositories(first: -1) { nodes { name } } } }'
q "wrong argument type: string for Int" 'query WrongType { organization(login: "ghtwin-lab") { repositories(first: "ten") { totalCount } } }'
q "wrong argument type: int for String" 'query WrongType2 { organization(login: 5) { login } }'
q "bad enum value" 'query BadEnum { organization(login: "ghtwin-lab") { repositories(first: 1, privacy: SECRET) { totalCount } } }'
q "enum given as a string" 'query EnumString { organization(login: "ghtwin-lab") { repositories(first: 1, privacy: "PUBLIC") { totalCount } } }'
q "bad input object field" 'query BadInput { organization(login: "ghtwin-lab") { repositories(first: 1, orderBy: {field: NAME, direction: ASC, nope: 1}) { totalCount } } }'
q "missing input object field" 'query MissingInput { organization(login: "ghtwin-lab") { repositories(first: 1, orderBy: {field: NAME}) { totalCount } } }'
q "selection on a scalar" 'query ScalarSel { viewer { login { x } } }'
q "no selection on an object" 'query NoSel { viewer }'
q "unknown type in an inline fragment" 'query UnknownFrag { viewer { ... on Nope { login } } }'
q "fragment on an impossible type" 'query ImpossibleFrag { viewer { ... on Organization { login } } }'
q "unknown named fragment" 'query UnknownSpread { viewer { ...Nope } }'
q "unused fragment" 'query UnusedFrag { viewer { login } } fragment F on User { login }'
q "fragment cycle" 'query Cycle { viewer { ...A } } fragment A on User { ...B } fragment B on User { ...A }'
q "undefined variable" 'query UndefVar { organization(login: $org) { login } }'
q "unused variable" 'query UnusedVar($org: String!) { viewer { login } }' '{"org":"ghtwin-lab"}'
q "missing variable value" 'query MissingVar($org: String!) { organization(login: $org) { login } }'
q "variable of the wrong type" 'query VarType($org: String!) { organization(login: $org) { login } }' '{"org":5}'
q "variable type mismatch with the argument" 'query VarMismatch($n: String) { organization(login: "ghtwin-lab") { repositories(first: $n) { totalCount } } }' '{"n":"1"}'
q "nullable variable for a non-null argument" 'query VarNullable($org: String) { organization(login: $org) { login } }' '{"org":"ghtwin-lab"}'
q "duplicate operation names" 'query Dup { viewer { login } } query Dup { viewer { id } }'
q "two operations, no operationName" 'query One { viewer { login } } query Two { viewer { id } }'
q "conflicting aliases" 'query Conflict { viewer { x: login x: id } }'
q "unknown directive" 'query UnknownDirective { viewer { login @nope } }'
q "skip without if" 'query SkipNoIf { viewer { login @skip } }'
q "mutation, unknown" 'mutation Nope { nope }'
q "subscription" 'subscription Sub { viewer { login } }'
q "introspection: __typename on the root" 'query Typename { __typename }'
q "introspection: __type" 'query TypeIntro { __type(name: "User") { name kind } }'
q "two errors of different kinds" 'query TwoKinds { viewer { nope } organization { login } }'

note "body shapes: not JSON, no query, query not a string, variables not an object"
_load_token alpha
for body in 'not json' '{}' '{"query": 5}' '{"query": "{ viewer { login } }", "variables": "x"}' '{"query": "{ viewer { login } }", "operationName": "Nope"}' '[{"query": "{ viewer { login } }"}]'; do
  _send alpha POST "$API/graphql" "alpha-graphql-body" "$body"
done
# Left out: GET /graphql?query=... answered 200 with the whole introspection
# schema (7 MB), ignoring the query (seen 2026-12-02, not kept).
