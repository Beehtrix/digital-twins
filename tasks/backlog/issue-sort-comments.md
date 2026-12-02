# REST issues `sort=comments` count

Found by card 035: the REST issue list's `sort=comments` (card 026) orders pull requests by `totalCommentsCount`, while pulls `sort=popularity` and GraphQL `pullRequests(orderBy: COMMENTS)` order by issue comments only (captured in `pr-orders`). Record `GET /repos/{o}/{r}/issues?sort=comments` on sandbox-a, where #2 has review comments and no issue comments, to see which count GitHub's issue list uses, then align 026 with it.
