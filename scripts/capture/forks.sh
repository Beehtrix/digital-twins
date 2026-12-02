#!/usr/bin/env bash
# Capture: a pull request from a fork (backlog: pull-request-forks). admin
# forks sandbox-a into its own account (admin's token can delete it again),
# pushes a branch to the fork and opens a PR against ghtwin-lab/sandbox-a;
# both repositories and the PR are read on both APIs, as admin, alpha and
# anonymously. The PR is closed and the fork deleted at the end. See
# docs/raw-captures.md.
set -euo pipefail
here=$(dirname "$0")
. "$here/lib.sh"
. "$here/pr.sh"

RUN=$(date -u +%Y%m%dT%H%M%SZ)
capture_start "$RUN-forks"
FORK=ghtwin-admin/sandbox-a
BRANCH=capture/fork-$RUN
b64() { printf '%s' "$1" | base64 | tr -d '\n'; }

note "fork"
rest admin POST /repos/ghtwin-lab/sandbox-a/forks '{"default_branch_only":true}'
expect 202
for i in 1 2 3 4 5 6; do
  sleep 3
  rest admin GET "/repos/$FORK"
  [ "$CAPTURE_STATUS" = 200 ] && break
done
rest admin GET "/repos/$FORK/branches"
rest admin GET "/repos/$FORK/commits?per_page=3"
rest alpha GET "/repos/$FORK"
rest anon GET "/repos/$FORK"
rest admin GET /repos/ghtwin-lab/sandbox-a
rest admin GET /repos/ghtwin-lab/sandbox-a/forks
rest admin GET /users/ghtwin-admin/repos
rest admin GET /user/repos
gql admin 'query Fork { repository(owner: "ghtwin-admin", name: "sandbox-a") { nameWithOwner isFork forkCount createdAt pushedAt
  parent { nameWithOwner } defaultBranchRef { name target { oid } } viewerPermission } src: repository(owner: "ghtwin-lab", name: "sandbox-a") { forkCount forks(first: 5) { totalCount nodes { nameWithOwner } } } }'

note "branch on the fork, PR against the source"
rest admin GET "/repos/$FORK/git/ref/heads/main"
expect 200
rest admin POST "/repos/$FORK/git/refs" "$(jq -nc --arg r "refs/heads/$BRANCH" --arg s "$(last -r .object.sha)" '{ref: $r, sha: $s}')"
expect 201
rest admin PUT "/repos/$FORK/contents/capture/fork-$RUN.txt" "$(jq -nc --arg b "$BRANCH" --arg c "$(b64 $'from a fork\n')" '{message: "From the fork", branch: $b, content: $c}')"
expect 201
rest admin POST /repos/ghtwin-lab/sandbox-a/pulls "$(jq -nc --arg h "ghtwin-admin:$BRANCH" '{title: "Capture: from a fork", head: $h, base: "main", maintainer_can_modify: true}')"
expect 201
PR=$(last .number)
sleep 6
probe admin ghtwin-lab/sandbox-a "$PR"
probe alpha ghtwin-lab/sandbox-a "$PR"
rest anon GET "/repos/ghtwin-lab/sandbox-a/pulls/$PR"
rest alpha GET "/repos/ghtwin-lab/sandbox-a/pulls/$PR/files"
rest alpha GET "/repos/ghtwin-lab/sandbox-a/pulls/$PR/commits"
rest alpha GET "/repos/ghtwin-lab/sandbox-a/pulls?state=open&head=ghtwin-admin:$BRANCH"
gql alpha "query Head { repository(owner: \"ghtwin-lab\", name: \"sandbox-a\") { pullRequest(number: $PR) {
  isCrossRepository maintainerCanModify headRefName headRepositoryOwner { login } headRepository { nameWithOwner isFork }
  baseRepository { nameWithOwner } } } }"

note "push to the fork's branch"
rest admin GET "/repos/$FORK/contents/capture/fork-$RUN.txt?ref=$BRANCH"
rest admin PUT "/repos/$FORK/contents/capture/fork-$RUN.txt" "$(jq -nc --arg b "$BRANCH" --arg s "$(last -r .sha)" --arg c "$(b64 $'from a fork\nagain\n')" '{message: "Again", branch: $b, sha: $s, content: $c}')"
expect 200
sleep 6
probe alpha ghtwin-lab/sandbox-a "$PR"

note "teardown: close, delete the fork, read the PR once more"
rest admin PATCH "/repos/ghtwin-lab/sandbox-a/pulls/$PR" '{"state":"closed"}'
expect 200
rest admin DELETE "/repos/$FORK"
expect 204
sleep 3
rest alpha GET "/repos/ghtwin-lab/sandbox-a/pulls/$PR"
gql alpha "query Head { repository(owner: \"ghtwin-lab\", name: \"sandbox-a\") { pullRequest(number: $PR) {
  isCrossRepository headRefName headRepositoryOwner { login } headRepository { nameWithOwner } } } }"
