# 067: Users

Depends on: 063

Needs test org: to confirm a user with profile fields set (every persona's are empty), and the hovercard for each `subject_type`. `org-writes.sh` sets a profile through `PATCH /user`.

## Goal

Milestone 1's user reads are served: a user by ID, the list of all users, the hovercard, the viewer's emails, and the GraphQL `User` fields, with the lab telling GitHub's first users so the GitHub-wide lists replay.

## Context

- Recorded in `org-users`, both versions: `users/get-by-id` (`/user/1` is `mojombo`), `users/list` (`/users?per_page=` from `mojombo`, and `since=` to the personas), `users/get-context-for-user` (the hovercard), `users/list-emails-for-authenticated-user` and `users/list-public-emails-for-authenticated-user` (each persona's own).
- `users/get-by-username` and `users/get-authenticated` are implemented. Their profile fields (`bio`, `company`, `location`, `blog`, `twitter_username`, `hireable`, `email`) come from `user_profile_changed` ([domain](../../docs/domain.md#actor)).
- `/users` and `/user/{id}` read all of GitHub. The lab world (`internal/fidelity/lab`, [fidelity](../../docs/fidelity.md#the-lab-world)) tells only `ghtwin-lab`'s actors. GitHub's first users are public, fixed records: tell the ones the recordings page through (`mojombo` and the rest of the first page, with their IDs), as a lab chapter, and say so in the chapter.
- Card 063 stops `per_page`, `page` and `since` from being normalised as IDs. `/user/1` stays an ID and binds once the lab tells user 1.

## In scope

- REST: `users/get-by-id`, `users/list` (ordered by ID, `since` exclusive, `Link` with `rel="next"` only, as recorded), `users/get-context-for-user` (the contexts GitHub gives without a `subject_type`, and with `subject_type`/`subject_id` for an organisation and a repository, believed from the docs), the two email lists (an `email_added` cause is not in scope: the emails are the persona's, told in the lab as `UserCreated` fields or a new `user_email_set` event, with `primary`, `verified` and `visibility` as recorded; noreply addresses derived from ID and login).
- GraphQL: `User.bio`, `bioHTML`, `company`, `companyHTML`, `location`, `websiteUrl`, `twitterUsername`, `pronouns`, `isHireable`, `isViewer`, `isEmployee`, `isBountyHunter`, `isCampusExpert`, `isDeveloperProgramMember`, `isGitHubStar` (constants false, documented), `userViewType`, `User.organization`, `User.repository`, `organizationVerifiedDomainEmails` (empty: no verified domains on Free, documented), `canReceiveOrganizationEmailsWhenNotificationsRestricted`, `UserEmailMetadata`. Add them to `fields.txt` and the agreement suite.
- [Base world](../../docs/base-world.md): give some `acme` users profile fields, so the agreement suite compares non-empty values.

## Out of scope

- Profile writes, keys, social accounts and status (card 080). Follows (cards 068, 079). Sponsors and pinned items (card 083).

## Done when

- [ ] The five REST operations are implemented in both versions and match `org-users`.
- [ ] The GraphQL `User` fields above are in `fields.txt` and compared by the agreement suite.
- [ ] This card's share of milestone 1's divergences is fixed or declared, no new unexplained divergence appears, and `mise run verify` passes.
