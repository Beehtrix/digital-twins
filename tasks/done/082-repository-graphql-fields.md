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

## Outcome

Done 2026-12-09, offline from the specs and `captures/`. No capture selects any of these fields, so every answer is believed and labelled `believed:` in the code. Every `Repository` field milestone 1 lists now resolves. The card's list matched `docs/scope/graphql.txt` exactly. `ActorConnection` and `ActorEdge`, which card 083 listed, are served here because `suggestedActors` returns them.

- **Projection.** `repos.archived_at` is set by `repo_archived` and cleared by `repo_unarchived`. Every repository read now also carries `InOrganization` and `VulnerabilityAlerts`. `InOrganization` is true for a repository an organisation owns, or for a private fork whose own parent an organisation owns. It is a subquery keyed off the repository row the viewer can already see. `VulnerabilityAlerts` is the organisation's `dependabot_alerts_enabled_for_new_repositories` as it is now, and false for a user's repository.
- **New reads**, each scoped by the viewer:
  - `orgproj.Reader.RepoUsers` reads the repository through `Repo`, which binds `AccessKey`. It then lists accounts keyed by that repository's ID alone.
  - `prproj.Reader.Participants`, `LastMergeMethod` and `CommunityFiles` read the repository through `org.Repo` (bound to `AccessKey`), then query keyed by its ID. `LastMergeMethod` also uses the viewer's own login key. `CommunityFiles` reads the owner's `.github` through `org.Repo` too, and only uses it if it is public.
  - The address fields reuse card 067's `Emails`, keyed by the viewer's own account.
- **GraphQL** (`resolver_repo_rest.go`, `convert.go`'s `repoRest` and `repoConstants`; [GraphQL organisation](../../docs/graphql-organisation.md#the-remaining-repository-fields)):
  - **Assignable users** are users with write or above, plus the owning organisation's members who can read the repository. The card said "push"; I followed GitHub's docs on assigning instead. Note that prdomain's `checkPerson` lets anyone who can read be assigned, which is looser. A later card could tighten it to match.
  - **Mentionable users** are everyone with a grant on the repository, plus the participants of its pull requests (authors, commenters, reviewers; pending reviews excluded).
  - Both lists are in user ID order and filtered by `query`.
  - **`suggestedActors`** answers only `capabilities: [CAN_BE_ASSIGNED]`, narrowed by the first 10 of `loginNames`. Any other capability, or none, is not implemented.
  - **Community files.** These are read from the default branch's tree, falling back to the owner's public `.github`. A `SECURITY.md` sets `isSecurityPolicyEnabled` and `securityPolicyUrl` (`…/security/policy`). With no issue template config, `contactLinks` is `[]` and `isBlankIssuesEnabled` is true. With no `FUNDING.yml`, `fundingLinks` is `[]`. When either file exists, each field it decides is not implemented, because the twin doesn't parse their contents.
  - **Descriptions.** `descriptionHTML` and `shortDescriptionHTML(limit)` share `Organization.descriptionHTML`'s escaping rule, now one helper, `plainDescription`. A description longer than the limit is not implemented, because GitHub's truncation wasn't seen.
  - **Viewer fields.**
    - `viewerCanCreateIssues` needs issues on, an unarchived repository and a viewer the owner hasn't blocked. An installation needs issues write.
    - `viewerPossibleCommitEmails` is the viewer's verified addresses, then the noreply one.
    - `viewerDefaultCommitEmail` is the primary address, or the noreply one if it is kept private. Both address fields are null for a bot.
    - `viewerDefaultMergeMethod` is how the viewer last merged a pull request in this repository (through either API), if that method is still allowed. Otherwise it is the first allowed of MERGE, SQUASH and REBASE. The card said "from the merge settings"; the last-used part comes from the schema's description and is believed.
  - **Constants.** `usesCustomOpenGraphImage`, `hasSponsorshipsEnabled`, `isLocked` and `isMirror` are false. `lockReason` and `mirrorUrl` are null. `issueCreationPolicy` is ALL and `viewerCanSeeIssueFields` is false. `TestNoRepositoryFieldCause` fails if an event or setting could change them, and REST's `repoSafe` comment now names them.
  - **Open Graph image.** `openGraphImageUrl` uses GitHub's `opengraph.githubassets.com/<hash>/<owner>/<name>` form. The hash is derived from the repository ID.
  - Not added: an OAuth scope for the address fields. I believe GitHub needs none, but this isn't recorded.
- **Apps.** `assignableUsers`, `mentionableUsers` and `suggestedActors` need issues or pull requests read (`fieldPermissions`, as REST's list-assignees accepts).
- **Agreement.** The suite now compares 3 new fields: `archived_at` (REST `archived` against whether `archivedAt` is set), `projects_url` and `projects_path` (from `html_url`). They are columns on every repository representation (`repoCols`), so the suite selects more; sampling and skips are unchanged. The other 26 new `Repository` fields have `gqlUnmatched` lines with reasons. No REST counterpart is served: issues/list-assignees belongs to a later milestone. Mutants: run by the orchestrator at the end.
- **Replay.** No new declarations: no recording selects these fields.
- **Tests.** `repo_rest_test.go` covers each rule. `TestFieldsOutsideTheDomainAreNotImplemented` now uses `primaryLanguage` in place of `isLocked`.
- **Checks.** `mise run check` passed apart from lint findings, which were fixed (the lint on the changed packages then reported 0 issues). `mise run verify` passes. `mise run fidelity`: 0 unexplained, total 78.2%. Milestone 1:
  - REST 131 of 139 implemented, recorded 93 (`2022-11-28`) and 84 (`2026-03-10`);
  - GraphQL 397 of 501 fields, 18 of 19 mutations;
  - values 154,213 of 155,492 matched, 8 not implemented, 420 fixable, 851 nothing to fix, 0 unexplained;
  - not MET.
- **For card 083:** `ActorConnection` and `ActorEdge` are done.

**Addendum (review fixes).** `assignableUsers`, `mentionableUsers` and `suggestedActors` listed concealed members and outside collaborators to anyone who could read the repository. They are now narrowed by `orgproj.repoUserVisible` (believed, the conservative reading): a viewer with write or above (who may list the collaborators) sees everyone; anyone else sees themselves, the owner, and the members they could see in the organisation's member list (public ones, or all through `seesConcealedMembers`, which binds `AccessKey`). A public repository's mentionable users are every user, so they aren't narrowed. `viewerPossibleCommitEmails` and `viewerDefaultCommitEmail` now need `user:email` or `read:user`, as `User.email`, reversing "Not added: an OAuth scope for the address fields" above (believed). `hasVulnerabilityAlertsEnabled` is unchanged, with a note that REST's check needs admin.
