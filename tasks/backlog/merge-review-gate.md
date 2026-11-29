# Merge review gate

GitHub refuses a merge into a protected branch whose review rule is unmet (a `reviewDecision` other than `APPROVED`), except for an admin bypassing it (unless the rule includes administrators). The twin's `pr_merged` doesn't check: a story can merge anything that is open, not a draft and not marked conflicting.

- Refuse `pr_merged` by a non-admin when the base branch's rule needs more approvals or a change request stands. The domain would need the decision in its index (or a shared function with the projection's `decide`, as `orgdomain.Access` is shared for permissions).
- Record the refusal's shape (REST 405 `"At least 1 approving review is required by reviewers with write access."`, believed) on the test org first.
- Check the base world: merges into `acme/api` main must have their approvals.
