# 066: Organisation and repository settings fields

Depends on: 063

Needs test org: only for settings the recordings show at one value (every lab setting is still its default); a change to each is in `org-writes.sh` (card 073 confirms them).

## Goal

The organisation and repository fields the twin leaves out today, and lists in `X-Twin-Omitted-Fields`, are served from events or derived, so milestone 1's organisation and repository reads have no omitted field left that a lab recording shows.

## Context

- `internal/github/rest/omitted_gen.go` lists, per operation, the description's fields the twin doesn't serve. For `repos/get`: `allow_auto_merge`, `allow_forking`, `allow_update_branch`, `anonymous_access_enabled`, `code_of_conduct`, `custom_properties`, `delete_branch_on_merge`, `license`, `master_branch`, the merge commit title and message settings, `network_count`, `pull_request_creation_policy`, `security_and_analysis`, `size`, `subscribers_count`, `temp_clone_token`, `template_repository`, `use_squash_pr_title_as_default`, `web_commit_signoff_required`. The repository lists omit most of the same, plus `role_name`. `orgs/get` omits the organisation settings below.
- `internal/fidelity/declarations.go` declares `causeNested` for the nested repository's `size`, `license`, `allow_forking`, `web_commit_signoff_required` and `pull_request_creation_policy`.
- Recorded values: `reads`, `scopes`, `new-repos`, `forks`, `org-reads` and `org-users`. [REST organisation](../../docs/rest-organisation.md) says how each body is made: modelled, derived or a documented constant, never filler.
- Backlog folded in here (deleted): `rest-organisation-extras` (its organisation settings, owner-only values and repository settings; its bot user goes to card 081, its 2FA filter and `since` to card 065, its timestamps and headers to card 063) and `rest-merge-settings` (the merge settings group on `fullRepoObj`, under the declared difference `mergeSettingsBelowPush`).

## In scope

- **Repository settings** as fields of `repo_settings_changed` (`RepoSettingsChanged`): `allow_forking` (derived for a private repository from the organisation's `members_can_fork_private_repositories`), `web_commit_signoff_required` (and the organisation's), `pull_request_creation_policy`, `allow_auto_merge`, `delete_branch_on_merge`, `allow_update_branch`, `use_squash_pr_title_as_default` (null on `2026-03-10`, as recorded), and the four merge commit title and message settings, each with GitHub's default when no event sets it. Who sees them follows the recordings (push for the merge group).
- **Derived**: `network_count` (the fork network's size), `role_name` (the viewer's role on the repository in lists), `master_branch` where the version has it, `template_repository` (null: no event makes a template yet, guarded by the reviewed-events list), `anonymous_access_enabled`, `code_of_conduct`, `custom_properties` (`{}` with no properties: custom properties are later, [scopes](../../docs/milestones-scope.md#milestone-1-organisations-and-users)), `security_and_analysis` (the Free plan's values, owner and admin only, as recorded).
- **`size` and `license`**: from the bare repository's content where the twin has it ([git](../../docs/git.md)); a lab repository with no files is 0 and null. If GitHub's `size` can't be derived (it is storage, in KB), declare a nothing-to-fix cause for its value with the reason and keep its type compared.
- **`temp_clone_token`**: GitHub's per-viewer token for a private repository, `null` or `""` as recorded; deterministic from the seed where it's a value.
- **Organisation settings** on `org_setting_changed`: `has_organization_projects`, `has_repository_projects`, `members_allowed_repository_creation_type`, `members_can_create_public_repositories` and its siblings, `members_can_delete_repositories`, `readers_can_create_discussions`, `default_repository_branch`, the `*_enabled_for_new_repositories` family, and the owner-only `billing_email`, `disk_usage`, `collaborators` and `private_gists`.
- GraphQL's equivalents where milestone 1 lists them: `Repository.forkingAllowed`, `webCommitSignoffRequired`, `pullRequestCreationPolicy`, `autoMergeAllowed`, `deleteBranchOnMerge`, `allowUpdateBranch`, the merge commit title and message fields, `diskUsage`, `tempCloneToken`, `templateRepository`, `RepositoryConnection.totalDiskUsage`, `Organization.organizationBillingEmail`. Add them to the agreement suite, and narrow `mergeSettingsBelowPush`'s list to the fields it may hide.
- Remove `causeNested` and every omitted field this card serves; [REST organisation](../../docs/rest-organisation.md) and [GraphQL organisation](../../docs/graphql-organisation.md) list each field's source.

## Out of scope

- `subscribers_count` (card 069, with watching). Writes that change these settings (card 073). Rulesets and custom properties (later milestones).

## Done when

- [ ] `repos/get`, the repository lists and `orgs/get` omit no field that a milestone 1 recording shows, and `causeNested` is gone.
- [ ] The GraphQL fields above are in `fields.txt` and compared by the agreement suite.
- [ ] This card's share of milestone 1's divergences is fixed or declared, no new unexplained divergence appears, and `mise run verify` passes.
