# Capture as delta and outsider

Needs test org: yes. Depends on [new-personas](new-personas.md), which is on hold indefinitely (2026-12-08: no new accounts).

The capture cards 049, 050 and 051 record each milestone with the substitutions in [test-org.md](../../docs/test-org.md#persona-substitutions): a temporarily downgraded member for the read-only member, `charlie` (flagged) for the non-member, a temporary collaborator for the outside collaborator. Once the clean personas exist, re-run the milestone scripts (`org-users.sh`, `org-writes.sh`, `issues-rest.sh`, `issues-graphql.sh`, `git-rest.sh`, `git-graphql.sh`, `git-push.sh`) with `delta` as the read-only member and `outsider` as the non-member and outside collaborator, so that:

- the non-member's content is seen by others (charlie's is shadowed: a flagged account's issues and comments are 404 to everyone else), giving `author_association` NONE/CONTRIBUTOR and visible non-member comments;
- the read-only member is a real one, not a role change that spends the organisation's 50 invitation-type changes a day;
- fork pull requests from a non-member are recorded.

Replace the declarations that stand in for these viewers (the flagged-account causes, "not recorded: needs a persona") as each scenario is re-recorded.

**The writer App (from card 048, 2026-12-09).** `ghtwin-app-writer` is registered, with its key in 1Password, but GitHub refused to install it on `ghtwin-lab` (the install link lands on the App's public page; tried private and public). When it installs, run `WRITER=1 scripts/capture/org-apps.sh` and add the "not permitted" side ([github-app-auth](github-app-auth.md)). Don't retry it unattended.
