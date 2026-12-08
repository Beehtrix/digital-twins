# Block effects extras

Card 078 modelled blocks and their effects on grants and invitations; cards 070 and 075 landed beside it. These interplays are believed or left for later, each to confirm with `org-writes.sh`'s block chapter first:

- **Organisation invitations and team invitations** (card 076): map `member_invited`'s `ErrBlocked` to GitHub's answer (believed 422) in `orgs/create-invitation` and when a team maintainer adds a non-member, and cancel a blocked invitee's pending team invitations with their invitation to join.
- **The wording** of add-collaborator's 422 for a blocked user ("User is blocked" is believed), and whether an invitation's accept by a user blocked after it was sent is refused (the twin cancels the invitation with the block, so it can't be accepted).
- **An owner's personal block and teams:** whether a team maintainer can add a member whom an owner has personally blocked (the twin allows it: personal blocks only refuse joining the organisation).
- **The cascade of a blocked admin collaborator's sent invitations** (the twin cancels them, as `CollaboratorRemoved` does; believed).
