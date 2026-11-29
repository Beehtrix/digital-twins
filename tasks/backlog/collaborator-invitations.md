# Collaborator invitations

Needs test org: yes. The shape waits on a recording.

Adding a collaborator who isn't an org member creates a pending repository invitation on GitHub (`GET /repos/{o}/{r}/invitations`, domain.md question 19), and the grant only takes effect on acceptance. The event log seeds grants directly (`collaborator_added`). Add `collaborator_invited` and `collaborator_invitation_accepted` events, and decide how the projection shows the pending state, once a recording settles the shape.
