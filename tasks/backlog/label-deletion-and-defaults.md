# Label deletion and default labels

Two label behaviours the lab story can't express, found by the [fidelity replay](../../docs/fidelity.md) (`pr-bumps`):

- **Deletion.** The capture deletes a label that is on a PR (03:48:46); GitHub removes it from the PR without bumping the PR's `updatedAt`. The twin has no `label_deleted` event, so the label stays.
- **Default labels.** A new GitHub repository gets ten default labels (`bug`, `documentation`, `duplicate`, …, observed on `sandbox-a`) with `default: true`. The twin creates none, and a label the story creates is never default.

Both are declared ("label deletion and default labels are not modelled"). Default labels would be a repository-creation system, with the names, colours and descriptions recorded from a new repository.
