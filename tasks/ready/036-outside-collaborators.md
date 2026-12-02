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

- [ ] `org-reads` steps match or are declared.
- [ ] docs/domain.md's visibility matrix rows and open question 19 are updated to captured.
