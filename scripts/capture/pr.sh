# Pull request helpers for the capture scenarios. Source after lib.sh.
#
#   probe <persona> <owner/repo> <number>   # read the PR every way a sync would
#   pause                                   # step into a new second

# PROBE_QUERY reads everything about one PR whose updatedAt or derived state
# a cause might change: the PR, its children's own times, and review state.
PROBE_QUERY='query Probe($owner: String!, $name: String!, $number: Int!) {
  repository(owner: $owner, name: $name) {
    pullRequest(number: $number) {
      id databaseId number state isDraft locked title
      createdAt updatedAt lastEditedAt closedAt mergedAt
      mergeable mergeStateStatus reviewDecision
      headRefName headRefOid baseRefOid totalCommentsCount authorAssociation
      commits(first: 20) { totalCount nodes { commit { oid authoredDate committedDate pushedDate } } }
      labels(first: 10) { nodes { name } }
      milestone { title }
      assignees(first: 5) { nodes { login } }
      reviewRequests(first: 5) { nodes { requestedReviewer { ... on User { login } } } }
      latestOpinionatedReviews(first: 10) { nodes { author { login } state submittedAt } }
      latestReviews(first: 10) { nodes { author { login } state submittedAt } }
      reviews(first: 30) { totalCount nodes { id databaseId author { login } authorAssociation state body createdAt submittedAt publishedAt updatedAt lastEditedAt commit { oid }
        reactionGroups { content createdAt reactors { totalCount } } } }
      comments(first: 30) { totalCount nodes { id databaseId author { login } authorAssociation createdAt updatedAt lastEditedAt publishedAt
        reactionGroups { content createdAt reactors { totalCount } } } }
      reviewThreads(first: 10) { totalCount nodes { id isResolved isOutdated isCollapsed resolvedBy { login } path line originalLine
        comments(first: 10) { nodes { id databaseId author { login } createdAt updatedAt lastEditedAt publishedAt outdated line originalLine
          replyTo { databaseId } pullRequestReview { databaseId }
          reactionGroups { content createdAt reactors { totalCount } } } } } }
      reactionGroups { content createdAt reactors { totalCount } }
    }
  }
}'

probe() { # <persona> <owner/repo> <number>
  local p=$1 repo=$2 n=$3
  rest "$p" GET "/repos/$repo/pulls/$n"
  rest "$p" GET "/repos/$repo/issues/$n"
  rest "$p" GET "/repos/$repo/issues/$n/comments"
  rest "$p" GET "/repos/$repo/pulls/$n/comments"
  rest "$p" GET "/repos/$repo/pulls/$n/reviews"
  gql "$p" "$PROBE_QUERY" "$(jq -nc --arg o "${repo%/*}" --arg r "${repo#*/}" --argjson n "$n" '{owner: $o, name: $r, number: $n}')"
  last -e '.errors == null' >/dev/null || {
    last -c .errors >&2
    exit 1
  }
}

# Whole-second timestamps: wait so the next action lands in a later second
# than the last read, and a bump is visible as a change.
pause() { sleep "${PAUSE:-2}"; }
