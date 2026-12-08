# 068: Follows, keys and social accounts: reads

Depends on: 067

Needs test org: to confirm non-empty answers. Every persona follows no one and has no keys or social accounts, so the recordings show only empty lists and 404s; `org-writes.sh` follows, and a capture that adds a key and a social account (card 080) confirms the shapes.

## Goal

The 14 REST reads of followers, SSH and signing keys and social accounts are served from events, with the GraphQL connections that show the same data, so that card 079 and 080's writes have something to change.

## Context

- Recorded in `org-users`, both versions, every persona: `users/list-followers-for-authenticated-user`, `list-followed-by-authenticated-user`, `check-person-is-followed-by-authenticated`, `list-followers-for-user`, `list-following-for-user`, `check-following-for-user`, `list-public-ssh-keys-for-authenticated-user`, `get-public-ssh-key-for-authenticated-user`, `list-public-keys-for-user`, `list-social-accounts-for-authenticated-user`, `list-social-accounts-for-user`, `list-ssh-signing-keys-for-authenticated-user`, `get-ssh-signing-key-for-authenticated-user`, `list-ssh-signing-keys-for-user`.
- The lab's answers are empty lists, 404s for checks and for a key ID that doesn't exist (card 063 keeps `/user/keys/1` an ID). Shapes for non-empty answers come from the description and docs: believed.
- No event exists for any of these yet ([event log](../../docs/event-log.md#adding-an-event-type), [not yet in the log](../../docs/event-log.md#not-yet-in-the-log)).

## In scope

- Events, each recording its actor and checked when loaded: `user_followed` and `user_unfollowed` (a user follows a user; an organisation can be followed too, for GraphQL's `followOrganization`), `ssh_key_added` and `ssh_key_removed` (authentication or signing, with title, key and `read_only` as the docs give), `social_account_added` and `social_account_removed` (the URL, with the provider derived as GitHub does, believed from the docs). The story builder gets methods for them, and the base world uses them so the agreement suite compares non-empty lists.
- The 14 REST reads, with `followers` and `following` counts on users derived from the events (today constants), and a key's fingerprint derived from its key, never stored.
- GraphQL: `User.followers`, `User.following`, `FollowerConnection`, `FollowingConnection`, `User.isFollowingViewer`, `viewerIsFollowing`, `viewerCanFollow`, `Organization.viewerIsFollowing`, `User.publicKeys`, `PublicKey*`, `User.socialAccounts`, `SocialAccount*`. Into `fields.txt` and the agreement suite.
- [Domain model](../../docs/domain.md#actor) and a new doc section for these entities.

## Out of scope

- The writes (follow, unfollow, add and delete a key or social account: cards 079 and 080). GPG keys (later, with signed commits).

## Done when

- [ ] The 14 operations are implemented in both versions and match `org-users`.
- [ ] The events exist, and the base world has follows, keys and social accounts that both APIs agree on.
- [ ] This card's share of milestone 1's divergences is fixed or declared, no new unexplained divergence appears, and `mise run verify` passes.
