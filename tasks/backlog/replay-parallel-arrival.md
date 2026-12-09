# Replay parallel creates in GitHub's arrival order

Captures send some writes in parallel (ties: five comments at once; edges: 101 comments in batches of ten) and GitHub numbers them in arrival order, which a recording shows only through later lists. The lab used to tell those comments in that order; since card 094 the replay sends them itself, in step order, so the twin's IDs and same-second order differ and the lists are declared (`causeParallelArrival`).

Idea: let a scenario give the arrival order of a parallel batch (read from the first list that holds it) and have the replay send the batch's steps in it. That would also re-expose whether same-second order on the repository-wide comment lists follows a rule (the `causeTieOrder` declaration, edges 116 to 123, went stale because those lists no longer line up item by item).
