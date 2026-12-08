# 073: Repository and organisation settings writes

Depends on: 066, 072

Needs test org: to record every write here. `org-writes.sh` has the REST and GraphQL blocks (update, archive and unarchive, visibility, the settings mutations), not yet run.

## Goal

A repository's and an organisation's settings can be changed through the API: `PATCH /repos/{o}/{r}`, `PATCH /orgs/{org}`, and GraphQL's `updateRepository`, `archiveRepository`, `unarchiveRepository` and the three settings mutations, each appending the events card 066's fields are derived from.

## Context

- Unrecorded in any scenario. `org-writes.sh` notes: "update settings: a read member is refused, the owner changes the description, homepage and features", "archive and unarchive, then visibility public and private again", and "GraphQL: updateRepository, archive, unarchive, updateTopics".
- Events exist: `RepoSettingsChanged`, `RepoVisibilityChanged`, `RepoArchived`, `RepoUnarchived`, `OrgProfileChanged`, `OrgSettingChanged`, extended by card 066.
- The handler pattern and helpers from card 072.

## In scope

- `repos/update`: name (a rename, with the old name redirecting as GitHub does: 301 on REST, believed), description, homepage, `private` and `visibility`, `has_issues`, `has_projects`, `has_wiki`, `has_discussions`, `is_template`, `default_branch` (must exist), every merge and fork setting from card 066, `archived`; `security_and_analysis` changes as "not implemented" unless recorded. Permission: admin for settings, as the docs and recordings say. An archived repository refuses writes other than unarchive, in GitHub's shape (believed).
- `orgs/update`: profile fields and card 066's settings; owner only. Fields Free can't set (for example `members_can_create_internal_repositories`) answer as the docs say.
- Mutations: `updateRepository`, `archiveRepository`, `unarchiveRepository`, `updateRepositoryWebCommitSignoffSetting`, `updateOrganizationWebCommitSignoffSetting`, `updateOrganizationAllowPrivateRepositoryForkingSetting`.
- `updatedAt` and `pushed_at` rules for these changes, believed from the docs until recorded, written in [domain](../../docs/domain.md#repository).
- `WriteEffects` lines.

## Out of scope

- Topics (card 074). Renaming or transferring an organisation. Rulesets and branch protection.

## Done when

- [ ] The two REST operations and six mutations are implemented, believed, each with tests through the twin and an agreement check reading the change back through the other API.
- [ ] This card's share of milestone 1's divergences is fixed or declared, no new unexplained divergence appears, and `mise run verify` passes.
