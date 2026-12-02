# 036: Outside collaborators, repository invitations and org reads

Depends on: 029

Needs test org: no. The `org-reads` capture (2026-12-02).

## Goal

The organisation rules card 011 observed by hand or believed are now recorded; the twin follows them, including outside collaborators through repository invitations.

## Context

Backlog: [record-rest-organisation](../backlog/record-rest-organisation.md), [rest-organisation-extras](../backlog/rest-organisation-extras.md), [collaborator-invitations](../backlog/collaborator-invitations.md), [graphql-permission-sources](../backlog/graphql-permission-sources.md). What `org-reads` shows:

- **Owner-only org values**: `GET /orgs/{org}` as admin, alpha and charlie. `members?filter=2fa_disabled` is the owner's (`[]` on the lab); a member gets 422 "Only owners can use this filter." `role=admin` and `role=member` filter.
- **A read-only member on a private repository** (alpha and bravo on private-collab, base read): the repository is 200, but `collaborators`, `collaborators/{u}` and `…/permission` are **404**. With write (private-sandbox) the list is 200. `affiliation=outside` and `direct` on sandbox-a.
- **`/users/{u}/repos?type=member`**: for alpha and bravo, sandbox-a and sandbox-b (public repositories with a direct grant), the same for admin, alpha and anonymous callers; `[]` for admin and charlie. `type=all` the same for these accounts.
- **`/user/repos`**: `since` and `before` (including an unparseable `since`) didn't change alpha's list in this capture; work out whether they're ignored or apply to something the lab doesn't vary. `type` with `visibility` or `affiliation` is 422 "If you specify visibility or affiliation, you cannot specify type."
- **`permissionSources`**: admin's answers for sandbox-a, private-sandbox and private-collab. **alpha's query was refused with `INSUFFICIENT_SCOPES`: `permissionSources` needs `admin:org`**, a scope-gated field card 028 didn't know; add it to `fieldScopes` (`internal/github/graphql/scopes.go`) when implementing it.
- **A repository invitation**: admin's `PUT collaborators/ghtwin-charlie` (`pull`) is 201 with an invitation. Then the invitations list (admin 200, alpha 403 "Must have admin rights to Repository."), charlie's `/user/repository_invitations`, `collaborators/ghtwin-charlie` 404 while pending, `…/permission`, charlie's 404 on the repository. charlie accepts (204): the repository is visible, collaborators 404 for charlie (read), `/user/repos` and `/orgs/{org}/repos` include it, the org's `outside_collaborators` and `affiliation=outside` list charlie, GraphQL `viewerPermission` and `permissionSources`. Removal: `DELETE collaborators/ghtwin-charlie` 204, then 404 again.

Charlie is also a pending org invitee and is flagged ([test org](../../docs/test-org.md)); say which results might depend on that.

## In scope

`collaborator_invited` and `collaborator_invitation_accepted` (and removal) events, the pending state on every read the capture shows, outside collaborators in the org reads, the read-member 404, `type=member`, the 2FA filter, `permissionSources` (with its scope gate), and the 422s. Keep what isn't captured believed and labelled.

## Done when

- [x] `org-reads` steps match or are declared.
- [x] docs/domain.md's visibility matrix rows and open question 19 are updated to captured.

## Outcome

`org-reads` went from 53.0% to 86.5% (total 93.2% to 94.1%, on main after 030, 034 and 035), with nothing unexplained. All four of the card's causes are modelled and their declarations deleted. `declarations_036_org.go` keeps two declarations, both earlier causes showing up at reads the card now serves: `auto_init`'s commit time at step 29 (card 033's cause; drop it when 033 models it) and weak ETags at steps 31 and 35.

What was built:

- **Events** (`orgdomain/events_invitation.go`):
  - `collaborator_invited`: by a repo admin, for someone who isn't an active member of the owning organisation, a collaborator or already invited.
  - `collaborator_invitation_accepted`: by the invitee. It becomes the direct grant and is refused once expired.
  - `collaborator_invitation_removed`: by the invitee or a repo admin.
  - `collaborator_added` for a non-member stays allowed as the seeding shortcut (the base world's dave uses it).
- **Projection**: a `repo_invitations` table, and accepting moves the row into `collaborations`. The bump rules for invited and accepted are captured as bumping nothing. Removed is believed (question 8). `Collaborator.Sources` gives the permission sources.
- **REST**:
  - `GET .../collaborators/{u}` (check-collaborator): 204 or 404, below push 404.
  - `GET .../invitations`: admins only, others 403 "Must have admin rights to Repository.".
  - `GET /user/repository_invitations`.
  - `repository-invitation` bodies, with the repository as `simple-repository` (`simpleRepoObj`, split out of `repoObj`) and node ID `RI_` (`ids.RepositoryInvitationNode`, which is `OI_`'s template).
  - `users/{u}/repos?type=member|all`.
  - `filter=2fa_disabled` is `[]` for an owner when the organisation requires two-factor, on members and outside collaborators.
  - The empty `X-Accepted-OAuth-Scopes` on the collaborator 404s (`accepted_scopes.txt`).
- **GraphQL**: `RepositoryCollaboratorEdge.permissionSources` (`permission`, `source`), gated by `admin:org` in `fieldScopes`, the field and its `permission` alike.
- **Fidelity**: the normaliser keeps a URL query value that is a timestamp literal, not a cursor, so `user/repos?before=...` replays. `RecordingVersion` was not bumped; `org-reads.jsonl` is regenerated and `TestRecordingsAreFresh` covers the rest. The lab's `org-reads` chapter tells the invitation, the acceptance and the removal.
- **Docs**: domain.md (causes, endpoints, matrix rows, questions 16, 17 and 19), rest-organisation.md, graphql-organisation.md, server.md, event-log.md, projection.md, api-agreement.md, fidelity.md. The backlog cards `collaborator-invitations` and `graphql-permission-sources` are done and deleted; `record-rest-organisation` and `rest-organisation-extras` are trimmed.

Decisions (believed, labelled in the code):

- **`since` and `before` on `/user/repos` stay 501.** The card guessed they were ignored. They aren't: with either, whatever the value, alpha's list was `private-collab` alone, against all four without them in `scopes`. No time rule fits, so the twin still refuses them, and [user-repos-since-before](../backlog/user-repos-since-before.md) says what to capture.
- **charlie** was both the repository invitee and a pending org invitee, and flagged. The twin treats a pending org invitee as a non-member for repository invitations. That the org invitation changed none of the results is believed.
- **Smaller calls:**
  - Check-collaborator below push is a 404 on a public repository too, since its description gives no 403.
  - Invitations list oldest first, expired ones included, and expire after 7 days.
  - Removing an invitation bumps nothing.
  - In `permissionSources`, `TRIAGE` and `MAINTAIN` show as `READ` and `WRITE`, and a user repository's owner has the repository's `ADMIN`.
- GraphQL serves no invitation fields (`Repository.pendingCollaboratorInvitations` and friends); nothing captured them.

For card 033: `repo_invitations` references `repos`, so `repo_deleted` must delete a repository's invitations as well as its collaborations.

For card 037:

- `users/{u}/repos?type=member` is a user's public repositories with a direct grant (`UserRepos` with `OwnerAffiliations: [collaborator]`), and `type=all` adds owner. A fork the user owns is therefore in `owner` and `all`, not `member`.
- An organisation's login gives `[]` for `member`.
- Permission sources come from `permissionSources` in `orgproj/read_collab.go`: org owner, then base, then direct grant, or the user-repository owner. A fork's collaborators follow the same rules.
- Check-collaborator reuses `Collaborators` with `Login`.
