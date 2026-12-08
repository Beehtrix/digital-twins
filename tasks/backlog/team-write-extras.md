# Team write extras

Card 077 implemented the seven REST team writes, `updateTeamsRepository` and `updateTeamReviewAssignment`, and answers "not implemented" where GitHub's behaviour wasn't captured. Each needs a capture (`org-writes.sh`'s `team_pass`, with the test org) before it is modelled:

- **A non-member added as a maintainer.** An owner adding a non-member invites them with the team as a member (card 076's invitation joins its teams as a member); asked as a maintainer it is 501. Does GitHub's invitation carry the team role?
- **A pending invitee and another team.** Adding a pending invitee to a team their invitation hasn't, or removing a pending invitee from one it has, is 501: does GitHub change the invitation?
- **A team's default permission** (`permission` on create and edit, closing down): the twin's is always `pull`, so another is 501. So are the `moderate` role and an organisation's custom repository roles on the repository permission.
- **Maintainers who aren't members** on create are a 422 in the twin; GitHub may invite them.
- **Whether a member, repository, child team or review assignment change bumps the team's `updated_at`** (none does in the twin).
- **The wording of every refusal**, the edit's 201 (the description lists one), and every write in `2026-03-10` but the create's deprecation headers.
- **Review assignment's reads while it is off** (the twin's algorithm and count are null then), and whether excluded members must be in the team.
