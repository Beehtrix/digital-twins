# Mergeable timing toggles

`mergeable` and `mergeStateStatus` computed in the tick but visible as null until N seconds later; plus other consistency toggles (search lag, REST issues including PRs).

The [fidelity replay](../../docs/fidelity.md) declares `mergeable` reading a value where GitHub read `null` after a push or reopen ("mergeable doesn't reset to null after a push or reopen").
