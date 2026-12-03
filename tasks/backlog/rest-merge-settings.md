# REST merge settings

Card 041 serves `allow_merge_commit`, `allow_squash_merge` and `allow_rebase_merge` on `GET /repos/{o}/{r}` to a viewer with push (all true, `orgproj.Repo.MergeMethods`, as GraphQL's `mergeCommitAllowed` and the others). The rest of the group GitHub shows a viewer with push isn't served.

Captured (reads, scopes, new-repos, forks): `allow_auto_merge`, `delete_branch_on_merge`, `allow_update_branch` false, `use_squash_pr_title_as_default` false (null on `2026-03-10`), `squash_merge_commit_title` `COMMIT_OR_PR_TITLE`, `squash_merge_commit_message` `COMMIT_MESSAGES`, `merge_commit_title` `MERGE_MESSAGE`, `merge_commit_message` `PR_TITLE`. Add them to `full-repository` in `internal/github/rest/fields.txt` and set them in `fullRepoObj` next to the merge methods. GraphQL's `autoMergeAllowed` and `deleteBranchOnMerge` come with them, as agreement columns under the same declared difference (`mergeSettingsBelowPush`), whose `mergeSettings` list names exactly the fields it may hide (card 061), so add them there too. The fidelity replay then scores the fields it now omits.

Later, a `repo_settings_changed` that sets them, and a merge by a method that isn't allowed refused (`TestNoMergeMethodCause` names the limit). GraphQL's `viewerDefaultMergeMethod` comes with that.
