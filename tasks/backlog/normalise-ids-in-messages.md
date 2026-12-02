# Normalise IDs inside error messages

The fidelity normaliser replaces node IDs and database IDs under ID keys (`id`, `node_id`, `databaseId`, ...) with placeholders, but not inside strings. GitHub's REST 404 for someone else's pending review (captured 2026-12-02, `review-extras` step 21) carries a GraphQL-shaped error whose message names the review: `Could not resolve to a node with the global id of '<node ID>'.` The twin gives the same message with its own node ID, so the step diverges on `body.errors[0].message` and card 034 declares it.

Replacing a known node ID wherever it appears in a string (the normaliser already knows the recording's IDs) would remove that declaration, and any later one like it. Check first that it doesn't hide a real difference, such as a message naming the wrong object.
