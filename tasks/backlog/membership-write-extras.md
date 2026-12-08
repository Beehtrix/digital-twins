# Membership write extras

Card 076 implemented the ten organisation membership and invitation writes and `removeOutsideCollaborator`, and answers "not implemented" where GitHub's behaviour wasn't captured. Each of these needs a capture (`org-writes.sh`, with the test org) before it is modelled:

- **Forks of private repositories.** GitHub deletes a removed member's forks of the organisation's private repositories (and an outside collaborator's). The twin answers 501 for removing, converting or removing as outside a user who has one: no domain deletes a repository as an effect, and every domain keys a repository by name. Needs a `RepoDeleted`-like effect with its cascade (pulls, stars, forks of the fork).
- **Inviting again.** A pending invitee asked again at another role or with teams (create-invitation), or at another role (set-membership), is 501: does GitHub change the invitation, make a new one, or refuse? And what does `POST /orgs/{org}/invitations` answer for an expired invitation (the twin renews it: a new ID and time)?
- **`remove-member` of a pending invitee** is 501: does it cancel the invitation, as `remove-membership-for-user` does?
- **`billing_manager` and `reinstate`** roles on create-invitation (501).
- **The rate limit's shape.** The twin counts invitations and role changes in a sliding 24 hours against one limit. The capture saw create answer 422 "Over invitation rate limit" "well before 50" while set-membership was at 50: a second, smaller limit on re-inviting one user, or on creates alone? GitHub's docs also raise the limit for organisations over a month old on a paid plan (500).
- **`filled_seats`** counts pending invitations (captured); whether an expired (failed) invitation still counts isn't known (the twin counts it).
- **Pending invitations' order.** REST lists invitations by when they were made, GraphQL's `pendingMembers` by user ID (the twin's `membersWithRole` order). Two pending invitees would settle which each API uses; the agreement test cancels carol's first so they never differ there.
- **An email invitation's acceptance** isn't through the API (the invitee signs up); the twin has no event for it, so an email invitation stays pending until cancelled or expired.
- **Who sees a team's invitations.** REST's `teams/list-pending-invitations-in-org` and GraphQL's `Team.invitations` (card 085) give them to whoever sees the team, as GitHub's description doesn't say; GitHub may keep them to owners and the team's maintainers.
