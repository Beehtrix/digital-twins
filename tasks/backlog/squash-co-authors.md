# Squash co-authors

GitHub's squash merge adds a `Co-authored-by:` trailer for each other author of the squashed commits (believed, from GitHub's docs on squash merging), so GraphQL's `Commit.authors` (card 041) lists them on the squash commit. The twin's `prdomain.PlanMerge` writes the squash body from the commits' messages only. Add the trailers (and check the order and dedup against a capture), then `Commit.authors` of a squash follows by itself.

Also unconfirmed for `Commit.authors` itself: whether GitHub dedups by email, whether a trailer outside the last paragraph counts, and a co-author's `date`. Card 045's gh comparison, or a capture of a commit with trailers, settles them.
