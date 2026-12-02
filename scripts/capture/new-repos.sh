#!/usr/bin/env bash
# Capture: a repository from creation to deletion (backlog:
# empty-repository-reads, auto-init-commit-time, label-deletion-and-defaults).
# admin creates an empty public repository and an auto_init private one in
# ghtwin-lab, both are read on both APIs straight away and a few seconds
# later, a label is added, put on an issue and deleted, and both repositories
# are deleted and read once more. See docs/raw-captures.md.
set -euo pipefail
here=$(dirname "$0")
. "$here/lib.sh"

RUN=$(date -u +%Y%m%dT%H%M%SZ)
EMPTY=cap-empty-${RUN,,}
INIT=cap-init-${RUN,,}
capture_start "$RUN-new-repos"

RQ='query Repo($owner: String!, $name: String!) { repository(owner: $owner, name: $name) {
  id databaseId name isEmpty isPrivate visibility createdAt updatedAt pushedAt hasWikiEnabled hasIssuesEnabled
  defaultBranchRef { name target { oid ... on Commit { authoredDate committedDate history(first: 5) { totalCount } } } }
  refs(refPrefix: "refs/heads/", first: 10) { totalCount nodes { name } }
  labels(first: 20) { totalCount nodes { name color description isDefault createdAt updatedAt } }
  pullRequests(first: 1) { totalCount } issues(first: 1) { totalCount } } }'
read_repo() { # <name>
  local r=ghtwin-lab/$1
  rest admin GET "/repos/$r"
  rest alpha GET "/repos/$r"
  rest admin GET "/repos/$r/branches"
  rest admin GET "/repos/$r/commits"
  rest admin GET "/repos/$r/contents/"
  rest admin GET "/repos/$r/readme"
  rest admin GET "/repos/$r/labels?per_page=100"
  rest admin GET "/repos/$r/pulls"
  rest admin GET "/repos/$r/issues"
  rest admin GET "/repos/$r/collaborators"
  gql admin "$RQ" "$(jq -nc --arg n "$1" '{owner: "ghtwin-lab", name: $n}')"
}

note "create: empty, public"
rest admin POST /orgs/ghtwin-lab/repos "$(jq -nc --arg n "$EMPTY" '{name: $n, visibility: "public", auto_init: false}')"
expect 201
read_repo "$EMPTY"
note "create: auto_init, private"
rest admin POST /orgs/ghtwin-lab/repos "$(jq -nc --arg n "$INIT" '{name: $n, private: true, auto_init: true}')"
expect 201
read_repo "$INIT"
sleep 5
note "both again, 5 s later"
read_repo "$EMPTY"
read_repo "$INIT"
rest admin GET /orgs/ghtwin-lab/repos
gql admin 'query Org { organization(login: "ghtwin-lab") { repositories(first: 20) { totalCount nodes { name isEmpty pushedAt } } } }'

note "first push to the empty repository"
rest admin PUT "/repos/ghtwin-lab/$EMPTY/contents/README.md" '{"message":"First","content":"aGkK"}'
expect 201
read_repo "$EMPTY"

note "labels: add one, put it on an issue, delete it"
rest admin POST "/repos/ghtwin-lab/$INIT/labels" '{"name":"capture","color":"123456","description":"A capture label"}'
expect 201
rest admin POST "/repos/ghtwin-lab/$INIT/issues" '{"title":"Capture: labelled","labels":["capture","bug"]}'
expect 201
ISSUE=$(last .number)
rest admin GET "/repos/ghtwin-lab/$INIT/issues/$ISSUE"
sleep 2
rest admin DELETE "/repos/ghtwin-lab/$INIT/labels/capture"
expect 204
rest admin GET "/repos/ghtwin-lab/$INIT/issues/$ISSUE"
rest admin GET "/repos/ghtwin-lab/$INIT/labels/capture"
rest admin DELETE "/repos/ghtwin-lab/$INIT/labels/bug"
expect 204
rest admin GET "/repos/ghtwin-lab/$INIT/issues/$ISSUE"
rest admin GET "/repos/ghtwin-lab/$INIT/issues/$ISSUE/events"
rest admin GET "/repos/ghtwin-lab/$INIT/issues/$ISSUE/timeline"

note "delete both, then read"
rest admin DELETE "/repos/ghtwin-lab/$EMPTY"
expect 204
rest admin DELETE "/repos/ghtwin-lab/$INIT"
expect 204
rest admin GET "/repos/ghtwin-lab/$EMPTY"
rest alpha GET "/repos/ghtwin-lab/$INIT"
gql admin "$RQ" "$(jq -nc --arg n "$EMPTY" '{owner: "ghtwin-lab", name: $n}')"
rest admin GET /orgs/ghtwin-lab/repos
