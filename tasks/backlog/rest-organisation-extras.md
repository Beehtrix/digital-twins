# REST organisation extras

Needs test org: for the organisation settings, which each need a recording.

Fields and parameters of the organisation REST endpoints that card 011 left out, each a decision for when a consumer needs it. Omitted fields are absent, and listed in `X-Twin-Omitted-Fields`; this card shrinks that list.

**Cheapest first**, because each is an event-backed setting or a derivable value with one cause and one column:

1. `allow_forking`, `web_commit_signoff_required` and `pull_request_creation_policy` (repository settings on `repo_settings_changed`; `allow_forking` is also derived from `members_can_fork_private_repositories` for a private repository).
2. `has_organization_projects` and `has_repository_projects` (organisation settings on `org_setting_changed`).
3. `size` and `license` (need file content, so they come with the git cards; null and 0 are true constants until then, guarded by the reviewed-events list).
4. The rest, below.

- **Organisation settings**: `has_organization_projects`, `has_repository_projects`, `members_allowed_repository_creation_type` and `members_can_create_public_repositories` and friends (derivable from `members_can_create_repositories`? not on a Free org, where `internal` is off), `members_can_delete_repositories`, `readers_can_create_discussions`, `default_repository_branch` and the `*_enabled_for_new_repositories` family. Each needs a cause (an `org_setting_changed` field) and a recording.
- **Owner-only values**: `billing_email`, `disk_usage`, `collaborators` and `private_gists` (null for a member, a value for an owner).
- **Repository settings**: `size`, `license`, `allow_forking`, `web_commit_signoff_required`, `pull_request_creation_policy`, `custom_properties`, `security_and_analysis` and the merge options (a viewer with push sees them), `network_count` and `subscribers_count`. The merge options come with the pull request domain.
- **`users/{slug}[bot]`** for an App's bot (type `Bot`): `GET /users/{user}` answers 404 for one today.
- **`GET /users/{user}/repos?type=member`** for a user: 501 today; the rule (direct grants, organisation membership, concealed memberships) needs observing.
- **`GET /user/repos` `since` and `before`**, and `GET /orgs/{org}/members?filter=2fa_disabled` (needs per-user two-factor state).
- **Invitation timestamps** with GitHub's milliseconds and offset (`2026-11-28T23:54:52.000+11:00`), which the generated type's `date-time` can't carry.
- **The `Link` header's `X-GitHub-*` companions**: `X-GitHub-Request-Id`, `X-OAuth-Scopes`, `X-Accepted-GitHub-Permissions`, ETag and conditional requests ([rate limit modelling](../ready/025-rate-limit-headers.md) covers the rate-limit headers).
