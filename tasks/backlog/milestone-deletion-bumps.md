# Milestone deletion and bumps

Two milestone behaviours the twin doesn't model, found by the [fidelity replay](../../docs/fidelity.md) (`pr-bumps`, `issues`):

- **Deletion.** GitHub deleted `pr-bumps`' milestone #1 in its cleanup; the twin has no `milestone_deleted` event, so the lab world keeps it and `issues`' `milestone=1` is a 200, not GitHub's 422. Declared ("milestone deletion is not modelled").
- **Milestoning bumps the milestone.** Putting the pull request in milestone #1 (03:48:53) moved the milestone's own `updated_at` to that moment; the twin's `pr_milestoned` bumps the pull request only. Declared ("milestoning a pull request moves the milestone's updated_at on GitHub"). Whether unmilestoning, closing or merging a pull request in it does the same is open (its counts change too).

Card 033 modelled label deletion (`label_deleted`, which this used to share a card with); milestone deletion would follow it: a tombstone so the delayed bump can find the pull requests, then a purge, and `pulls.milestone_id` is already `ON DELETE SET NULL`.
