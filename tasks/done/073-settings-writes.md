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

## Outcome

Done 2026-12-08, offline: nothing here is recorded, so every answer but the 200's shape is believed and labelled `believed:` in the code. An interrupted agent's WIP (on 066) was rebased onto the tech-health write core and finished.

- **Domain.** `RepoSettingsChange` (card 066's ten settings as pointers, with `Change`) is embedded in `RepoSettingsChanged` and now in `RepoCreated`, so a create records the merge and branch settings it was sent and the domain checks them with `RepoSettings.valid`; the projection's `applyRepoCreated` applies them over `DefaultRepoSettings`. `anySet` (exported as `AnySet`) looks into embedded structs. A new default branch must exist: `orgdomain.KnowBranches` lets the pull request domain answer (`prdomain.hasBranch`), refused as `ErrReference`. The archived rule and the visibility rule were already the domain's.
- **REST** (`service_settings_write.go`): `PATCH /repos/{o}/{r}` and `PATCH /orgs/{org}`, through `s.writeGate` and `command`. The handler compares the body with the resource, drops each field at its current value, and appends at most one event (settings, visibility or archiving; an organisation's profile or settings); nothing left appends nothing; two causes at once is 501. A PATCH's 200 gets the create's cache headers (`conditional.go`). 072's creates now record `allow_auto_merge`, `delete_branch_on_merge`, `use_squash_pr_title_as_default` and the commit titles and messages instead of 501. The generator's `oneErrorBody` keeps orgs/update's 422 generating (ogen can't split its two error bodies). [REST organisation: settings](../../docs/rest-organisation.md#settings) has the table.
- **GraphQL** (`mutation_settings.go`): `updateRepository`, `archiveRepository`, `unarchiveRepository`, `updateRepositoryWebCommitSignoffSetting`, `updateOrganizationWebCommitSignoffSetting` and `updateOrganizationAllowPrivateRepositoryForkingSetting`, through `r.writeGate`; scopes in `fieldScopes` (`repoScopes`, `admin:org`). [GraphQL organisation: mutations](../../docs/graphql-organisation.md#mutations).
- **Timestamps.** Each of the four repository events bumps `updated_at` (already `bump.go`'s rows) and none touches `pushed_at`, written in [domain](../../docs/domain.md#repository); an organisation's profile and settings bump its own.
- **Agreement.** `writes_settings_test.go`: `TestRepoSettingsWritesReadBackAcrossAPIs` and `TestOrgSettingsWritesReadBackAcrossAPIs` send all eight writes and run `entityAgrees` (repository, organization, organization settings, organisation private repositories) after each, with a REST check of the value written. No coverage lines. Selection, sampling and skips are unchanged (two standalone tests; no scenario, sampler or skip changed). Mutants: run by the orchestrator after merge.
- **Deferred** (501, with backlog ideas): a rename with the old name's redirect (`repository-rename`: every domain keys repositories by full name, so it needs an event every module applies or ID keys); turning a merge method off (`merge-method-settings`: not modelled, `MergeMethods` is constant, and a merge would have to obey it), so 066's handover "allow_*_merge at create" is done for the modelled settings only; `security_and_analysis`; a visibility change of a fork or a repository with forks; `members_can_create_internal_repositories` (Enterprise Cloud's; Free's answer unknown); an organisation's `company`, `blog`, `twitter_username`; one body changing two causes.
- **For the test org** (`org-writes.sh`'s settings and GraphQL blocks): every refusal's status and wording (admin 403, archived 403, owner-only visibility 403, the 422s for a missing default branch and unpaired titles, the org 404 for a non-owner and without `admin:org`), the scopes, the 200's headers, whether a no-op PATCH bumps `updated_at`, whether visibility or archiving bumps it, the mutations' errors and the order a scope check comes in, `2026-03-10`, and what GitHub does with a body changing several causes at once (the twin 501s).
- **Checks.** `mise run verify` passes. `mise run fidelity`: 0 unexplained, total 76.7%; milestone 1 REST 84 of 139 implemented, recorded 93 and 84; GraphQL 281 of 501 fields, 7 of 19 mutations; values 146,786 of 156,300 matched, 396 fixable, 0 unexplained; not MET.
- **For 074 and later write cards.** A PATCH that maps to several of the twin's causes copies `repoUpdate` (compare with the current resource, at most one event, 501 for two). 074's topics go through `updateTopics` and `PUT /repos/{o}/{r}/topics`, not `updateRepository`; `adminRepo` and `ownedOrg` in `mutation_settings.go` are the mutation-side lookups (node ID, write gate, NOT_FOUND, FORBIDDEN) to reuse. `writtenRepo` is a repository write's answer.
