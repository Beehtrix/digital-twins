#!/usr/bin/env bash
# Capture: pull request orders the twin doesn't implement yet, with their
# cursors and Link headers (backlog: rest-pull-request-extras,
# graphql-pull-request-extras), and the deep-page cap on a large public
# repository. Read-only, as alpha. See docs/raw-captures.md.
set -euo pipefail
here=$(dirname "$0")
. "$here/lib.sh"

RUN=$(date -u +%Y%m%dT%H%M%SZ)
capture_start "$RUN-pr-orders"
for r in sandbox-a sandbox-b; do
  for s in popularity long-running created updated; do
    for d in asc desc; do
      note "REST $r sort=$s direction=$d"
      rest alpha GET "/repos/ghtwin-lab/$r/pulls?state=all&sort=$s&direction=$d&per_page=3"
    done
  done
  rest alpha GET "/repos/ghtwin-lab/$r/pulls?state=all&sort=popularity&per_page=3&page=2"
done

page() { # <repo> <orderBy> [after]
  local vars
  vars=$(jq -nc --arg r "$1" --argjson o "$2" --arg a "${3:-}" '{name: $r, o: $o} + (if $a == "" then {} else {after: $a} end)')
  gql alpha 'query Order($name: String!, $o: IssueOrder!, $after: String) { repository(owner: "ghtwin-lab", name: $name) {
    pullRequests(first: 3, states: [OPEN, CLOSED, MERGED], orderBy: $o, after: $after) { totalCount
      pageInfo { hasNextPage hasPreviousPage startCursor endCursor }
      edges { cursor node { number createdAt updatedAt totalCommentsCount comments { totalCount } } } } } }' "$vars"
}
for r in sandbox-a sandbox-b; do
  for f in COMMENTS CREATED_AT UPDATED_AT; do
    for d in ASC DESC; do
      note "GraphQL $r pullRequests $f $d, two pages"
      o=$(jq -nc --arg f "$f" --arg d "$d" '{field: $f, direction: $d}')
      page "$r" "$o"
      page "$r" "$o" "$(last -r '.data.repository.pullRequests.pageInfo.endCursor')"
    done
  done
done

note "GraphQL PR comments orderBy UPDATED_AT (sandbox-a #6 has 101)"
for d in ASC DESC; do
  gql alpha "query Comments { repository(owner: \"ghtwin-lab\", name: \"sandbox-a\") { pullRequest(number: 6) {
    comments(first: 3, orderBy: {field: UPDATED_AT, direction: $d}) { totalCount pageInfo { endCursor hasNextPage }
      edges { cursor node { databaseId createdAt updatedAt } } } } } }"
  gql alpha "query Comments { repository(owner: \"ghtwin-lab\", name: \"sandbox-a\") { pullRequest(number: 6) {
    comments(first: 3, after: $(last '.data.repository.pullRequest.comments.pageInfo.endCursor'), orderBy: {field: UPDATED_AT, direction: $d}) { pageInfo { endCursor hasNextPage }
      edges { cursor node { databaseId createdAt updatedAt } } } } } }"
done

note "deep-page cap: cli/cli issue comments"
rest alpha GET "/repos/cli/cli/issues/comments?per_page=1"
rest alpha GET "/repos/cli/cli/issues/comments?per_page=100"
for p in 300 301 3000 30000 30001 100000; do
  rest alpha GET "/repos/cli/cli/issues/comments?per_page=1&page=$p"
done
rest alpha GET "/repos/cli/cli/issues/comments?per_page=100&page=301"
rest alpha GET "/repos/cli/cli/pulls?state=all&per_page=1"
rest alpha GET "/repos/cli/cli/pulls?state=all&per_page=100&page=1000"
