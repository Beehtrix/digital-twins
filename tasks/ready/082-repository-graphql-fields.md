# 082: The remaining Repository GraphQL fields

Depends on: 066, 069, 074

## Goal

Every `Repository` field in milestone 1's GraphQL list resolves, so `Repository` has no field left that answers "not implemented" in milestone 1.

## Context

- `docs/scope/graphql.txt` lists milestone 1's fields; `internal/github/graphql/fields.txt` the implemented ones ([GraphQL codegen](../../docs/graphql-codegen.md)). Cards 066, 069 and 074 add the settings, star, watch and topic fields.
- What is left after them (check against the lists when starting): `archivedAt`, `assignableUsers`, `mentionableUsers`, `suggestedActors`, `contactLinks` and `RepositoryContactLink`, `fundingLinks` and `FundingLink`, `descriptionHTML`, `shortDescriptionHTML`, `openGraphImageUrl`, `usesCustomOpenGraphImage`, `hasSponsorshipsEnabled`, `hasVulnerabilityAlertsEnabled`, `isBlankIssuesEnabled`, `isInOrganization`, `isLocked`, `lockReason`, `isMirror`, `mirrorUrl`, `isSecurityPolicyEnabled`, `securityPolicyUrl`, `isUserConfigurationRepository`, `issueCreationPolicy`, `projectsUrl`, `projectsResourcePath`, `viewerCanCreateIssues`, `viewerCanSeeIssueFields`, `viewerDefaultCommitEmail`, `viewerDefaultMergeMethod`, `viewerPossibleCommitEmails`.
- Recorded where `org-users`' GraphQL queries select them; the rest are believed from the schema's descriptions.

## In scope

- Each field derived from the projection or a documented constant (for example `isMirror` false: the twin makes no mirrors; `contactLinks` and `fundingLinks` from `.github` files would need content, so empty with the reason in [GraphQL organisation](../../docs/graphql-organisation.md), guarded by the reviewed-events list), never a silent default.
- `archivedAt` from `RepoArchived`; `assignableUsers` and `mentionableUsers` from permissions (push, and readers plus participants: believed), with `query` filtering and their connections' order as recorded or believed; `viewerDefaultMergeMethod` from the merge settings; commit emails from card 067's emails.
- The agreement suite compares each against REST where REST has it.

## Out of scope

- Fields milestone 1 lists as later or out.

## Done when

- [ ] No `Repository` field in milestone 1's list is missing from `fields.txt`.
- [ ] This card's share of milestone 1's divergences is fixed or declared, no new unexplained divergence appears, and `mise run verify` passes.
