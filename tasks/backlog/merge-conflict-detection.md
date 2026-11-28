# Merge conflict detection

`gitmodel.Store.PlanMerge` merges without finding conflicts (head wins where both sides changed a file), and `mergeability_calculated` is seeded. Detect real conflicts: a three-way merge per file against the merge base, so a pull request that conflicts with its base is `CONFLICTING`/`DIRTY` and a merge of it is refused by the log, and make the projection compute `mergeable` itself when the base or head moves (leaving the "unknown for N seconds" rule to the read side). Then the seeded event can go, or stay as a way to say "GitHub hasn't computed it yet".
