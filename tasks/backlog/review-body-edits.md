# Review body edits

GitHub lets a review's author edit its body (`PUT /repos/{o}/{r}/pulls/{n}/reviews/{id}`, or `updatePullRequestReview`), which moves the review's own `updatedAt` and not the PR's (captured in `pr-bumps` at 03:52:04). The twin has no event for it, so after that point the replay sees the old body: declared as "review body edits are not modelled" in the [fidelity replay](../../docs/fidelity.md). Needs a `review_edited` event (author only, a submitted review), and its effect on `updatedAt` of the review per [the pull request domain](../../docs/domain-pull-requests.md).
