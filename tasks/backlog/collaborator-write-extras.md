# Collaborator write extras

Card 075 implemented the six collaborator and repository invitation writes and answers "not implemented" (or nothing) where GitHub's behaviour wasn't captured. Each of these needs a capture (`org-writes.sh`, or a new step in it) before it is modelled:

- **The base permission floor.** GitHub's description of `PUT /repos/{o}/{r}/collaborators/{u}`: an organisation member can't be given a role below the organisation's base permission ("Cannot assign {member} permission of {role name}", a 422). The twin grants it. A domain rule in `checkCollaboration` for members, once the message and status are captured (card 066 owns the base permission setting).
- **Inviting again.** A pending invitee added again at another permission, or after their invitation expired, is 501: does GitHub change the invitation, renew it (a new ID and time), or refuse?
- **Removing a pending invitee** through `DELETE .../collaborators/{u}` is 501: does GitHub cancel the invitation?
- **Custom repository roles and `moderate`** (501 on add and update).
- **The 50 invitations per repository per 24 hours** limit (GitHub's description; the organisation's limit is in `docs/raw-captures.md#card-049-progress`): a domain rule on the clock, with GitHub's 422 or 403 wording.
- **What removing a collaborator also does** (GitHub's description): unassigns their issues (milestone 2), unstars the repository (card 069), removes their access to forks and deletes their private fork.
- **GraphQL's repository invitation types** once teams make them reachable (card 065's outcome), so the agreement suite can compare the invitation lists too.
