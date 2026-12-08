# REST organisation domain

> How the twin serves the organisation domain over REST: which operations respond, how a body is made field by field (modelled, derived, or a documented constant, never filler), what each viewer gets, how pagination and the `Link` header work, and which of it was observed on real GitHub (card 011).

The operations are in [`internal/github/rest`](../internal/github/rest/service.go). Each turns the request into a call on [`orgproj.Reader`](projection.md), which GraphQL uses too, and the result into one of GitHub's representations. Who may see what is decided in the Reader, once. [domain.md](domain.md) is the model and its visibility matrix is the spec the tests follow (`org_matrix_test.go`, one test per REST row).

```mermaid
flowchart LR
  req[Request] --> rt{Route table}
  rt -- no match --> nf[404]
  rt -- match --> au[auth: token to viewer]
  au --> v[API version]
  v --> g{In operations.txt?}
  g -- no --> ni[501 not implemented]
  g -- yes --> op["ogen server:<br/>service method"]
  op --> rd["orgproj.Reader<br/>(viewer-aware reads)"]
  rd --> p[(projection)]
  op --> o["obj: the fields this viewer gets"]
  o --> d["decode into the generated type<br/>(the fit check)"]
  d --> enc[ogen encodes the body and Link]
  op -. "error" .-> pr["exchange.fail: status, message,<br/>documentation_url"]
```

## What responds

Every operation in [`operations.txt`](../internal/github/rest/operations.txt) that reads the organisation domain, teams (card 070) included, and its [writes](#writes).

| Operation | Who gets what |
| --- | --- |
| `GET /user` | The caller's own profile: the public shape plus `notification_email: null` (what a token without the `user` scope gets; the twin shows it to every token, believed, as a token with `user` wasn't captured). 401 anonymous, 403 for an App's bot (believed) |
| `GET /users/{user}` | A user, or an organisation (its login is a user here, `type: "Organization"`). The same for every viewer |
| `GET /orgs/{org}` | The profile for everyone. A member also gets the plan, private repository counts and `members_can_*` flags, with the two owner-only settings as `null`. An owner gets their values |
| `GET /orgs/{org}/repos` | Repositories the viewer can see, with `permissions`, an anonymous caller's too (`pull` only, captured: `org-users` 581; no other repository read gives anonymous `permissions`). `type`, `sort`, `direction` |
| `GET /users/{user}/repos` | The account's public repositories, for every viewer |
| `GET /repos/{o}/{r}/forks` | The repository's own forks the viewer can see, as `minimal-repository`. `sort`: `newest` (the default) or `oldest`, by `created_at`; `stargazers` and `watchers` answer 501 (no stars or watchers to order by) (card 037; the capture lists one fork) |
| `GET /user/repos` | The viewer's own: `visibility`, `affiliation` or `type`, `sort`, `direction` |
| `GET /repos/{owner}/{repo}` | The repository with the viewer's `permissions`; the same 404 whether hidden or missing |
| `GET /orgs/{org}/members`, `.../public_members` | Members (a member sees all; anyone else the public ones), and the public ones for everyone. `role` |
| `GET /orgs/{org}/members/{user}`, `.../public_members/{user}` | 204 or 404, or for a viewer who can't see concealed members a 302 to the public check |
| `GET /orgs/{org}/memberships/{user}` | A member or owner: any user's membership (pending included). A pending invitee their own (captured: `org-users`). 403 for anyone else, 401 anonymous |
| `GET /user/orgs`, `GET /user/memberships/orgs[/{org}]` | The viewer's organisations; their memberships, pending included (`state`) |
| `GET /orgs/{org}/invitations`, `.../outside_collaborators` | Owners only: 403 for everyone else, 401 anonymous |
| `GET /repos/{owner}/{repo}/collaborators`, `.../{user}/permission`, `.../collaborators/{user}` | Push access or above. `affiliation`, `permission`. Below push, 404 on a private repository and 403 "Must have push access to view repository collaborators." on a public one, the check too, though its description lists no 403 (captured: `org-users` 549 and 550) |
| `GET /organizations` | Every organisation, by ID, after `since` (an organisation ID; anything else 501), for every viewer. Pages by `since` alone: `Link` has `rel="next"` (since the page's last ID) while more follow, and always `rel="first"` as the template `<.../organizations{?since}>` (captured: `org-users` 132, 133, 600) |
| `GET /users/{user}/orgs` | The user's public memberships, for every viewer, the user included (captured: `org-users`) |
| `GET /orgs/{org}/failed_invitations` | Owners only: `[]`, as nothing makes an invitation fail (card 076). 403 "You must be an admin to view organization failed invitations." for anyone else signed in (captured) |
| `GET /orgs/{org}/organization-roles[/{role_id}]` | Owners only: GitHub's ten predefined roles (`roles.go`, documented constants from the capture, `source: "Predefined"`, `organization: null`); 404 for anyone else and for an ID that isn't one (captured) |
| `GET /installation/repositories` | An App's installation token: the repositories it is installed on. 403 for a user's token, 401 anonymous |
| `GET /user/{account_id}` | The account with the ID, a user or an organisation, as `GET /users/{user}` shows it, to anyone (captured: `org-users` 136, 137, 586); 404 as `GET /users/{user}`'s (believed) |
| `GET /users` | Every account, users and organisations ("This list includes personal user accounts and organization accounts", the description), by ID, after `since` (an ID; anything else 501), to anyone, as simple users. Pages by `since` alone, with `Link` as `GET /organizations`'s: `rel="next"` (since the page's last ID, replaced in place or appended) and always `rel="first"` as `<.../users{?since}>` (captured: `org-users` 134, 135, 601). Bots aren't listed (believed) |
| `GET /users/{user}/hovercard` | `contexts`, in this order: `Member of @org` (octicon `organization`) for the organisation the viewer may see the user's membership of, as `GET /user/orgs` decides (a fellow member saw a concealed one, the pending invitee didn't); `Joined GitHub this month` (octicon `rocket`) for an account at most 30 days old (captured 5 days after sign-up; the 30 days are believed). `subject_type=organization` with `subject_id` gave the same (captured), believed to name that organisation alone, looked up directly however many organisations the user is in; `subject_type=repository` adds `Owns this repository` (octicon `repo`) for its owner (believed from the docs). 501: `issue` and `pull_request` subjects, one parameter without the other, a subject that isn't one, an organisation's login, and, without an organisation subject, a user in more than one visible organisation (GitHub's sentence for several wasn't captured). 401 anonymous (captured), 404 unknown. GitHub answered 422 for the flagged `ghtwin-charlie` (declared). The rest: [backlog](../tasks/backlog/hovercard-extras.md) |
| `GET /user/emails` | The viewer's addresses (`user_email_set`): the primary first, then the others as told, then the derived `<id>+<login>@users.noreply.github.com`, verified and without a visibility. Needs `user` or `user:email`: without, a 404 with the operation's `documentation_url` and `X-Accepted-OAuth-Scopes: user, user:email` (captured: every persona, whose tokens lack it). The 200's body is believed from the description: no capture had the scope. 401 anonymous, 403 for an App's bot |
| `GET /user/public_emails` | The viewer's primary address if its visibility is `public`. No scope needed: every persona got `[]` with an empty `X-Accepted-OAuth-Scopes` (captured), though the description asks for `user:email` |
| `GET /orgs/{org}/teams[/{team_slug}]` and a team's `members`, `memberships/{username}`, `repos`, `repos/{owner}/{repo}`, `teams`, `invitations` | [Teams](#teams) (card 070): members only; 403 "Must have admin rights to Repository." on the list for anyone else signed in, a 404 for a team the viewer can't see (captured: `org-users`), 401 anonymous |
| `GET /user/teams` | The teams the viewer is in, themselves, as `team-full`. 401 anonymous, 403 for an App's bot (believed) |
| `GET /repos/{owner}/{repo}/teams` | The repository's admins: the teams given it themselves, with their `permission` on it. 404 below admin (captured: `org-users` 486 to 561) |
| `GET /orgs/{org}/invitations/{id}/teams` | Owners only: `[]`, as no invitation carries teams until card 076 (captured: `org-users` 017). 403 "You must be an admin to list the teams off an organization invitation." for anyone else (captured: 113); 404 for an invitation that isn't pending (believed) |

**`GET /`** (`meta/root`, card 040) is the API root: the same object of 33 URL templates for every caller (anonymous, a user, an App's bot), rooted at the twin's origin like every other API URL (`current_user_authorizations_html_url` is on GitHub's web origin), with `authorizations_url` and `hub_url` in 2022-11-28 only, as the descriptions have it ([`service_meta.go`](../internal/github/rest/service_meta.go)). It carries the usual rate-limit (`core`, cost 1), caching and scope headers, with `X-Accepted-OAuth-Scopes` empty. gh reads `X-OAuth-Scopes` off it for `gh auth status` (gh prints the scopes only for a token starting `ghp_` or `gho_`, so issue one with `token_issued` to see them). **Captured** (`captures/20261203T121724Z-root`, replayed as the `root` scenario of [fidelity](fidelity.md)): the body and its key order are as the description's example; `X-Accepted-OAuth-Scopes` is empty for every caller; the cost is one core request. An anonymous caller gets the 2022-11-28 answer (selected header and both `authorizations_url` and `hub_url`) even when it asks for 2026-03-10 (the twin does this on `/` only; no other route was captured anonymously with that version); a token gets 2026-03-10's body without those two. `HEAD` is the GET's headers (Content-Length and ETag included) with no body, and costs one request; the twin answers it on every GET route (believed away from `/`). Anonymous ETags on `/` are weak, which the twin doesn't copy (declared with the other weak ETags).

## Teams

Card 070; the model and its rules are [domain.md's Teams](domain.md#teams). [`service_team.go`](../internal/github/rest/service_team.go) serves the 11 reads and [`rep_team.go`](../internal/github/rest/rep_team.go) builds the bodies.

- **Shapes.** `team` in lists, with `parent` as `nullable-team-simple` (or `null`); `team-full` on its own and in `GET /user/teams`, with the counts, timestamps and `organization`, which is `team-organization`: the organisation's public profile, with `has_organization_projects` and `has_repository_projects` (`true`: nothing turns projects off) and without a member's or an owner's fields, even for an owner (captured: `graphql-shape` 002). `permission` is `pull` (captured on a new team) but in a repository's teams, where it is the team's grant in REST's team names (`pull`, `triage`, `push`, `maintain`, `admin`) with the `permissions` flags (believed). A team's repositories are `minimal-repository` with the team's grant as `role_name` and `permissions` (believed, from the description's example). A team member is the `simple-user` fields: `role` and `inherited` are "only present ... when the feature is enabled for the organization", which the twin doesn't model. Not served: `ldap_dn`, `enterprise_id`, `access_source`.
- **URLs.** A team's API URL is `/organizations/{org id}/team/{team id}` (captured), and its listings' `Link` headers use it (believed, as an organisation's use its ID). Those paths are served: `alias.go` resolves them to `/orgs/{org}/teams/{slug}/...` for a viewer who can see the team.
- **Order.** Teams by ID (believed: creation order; no capture lists more than none), members by user ID, repositories by ID. `team_type=enterprise` lists none; a team member list's unknown `role` is all.
- **`check-permissions-for-repo-in-org`** answers 204 or 404 with the default `Accept`. Its repository media type (`application/vnd.github.v3.repository+json`), which answers with the repository and the team's `permissions`, is the twin's 501 ([media types](rest-pull-requests.md#media-types)).
- **Scopes.** `teams/list` and `GET /user/teams` accept `admin:org, read:org, repo, user, write:org`, a repository's teams `""` (captured: `org-users`). A team's own routes were captured only as 404s, with `repo`; their 2xx value is believed to be `teams/list`'s.
- **Believed**, waiting on [`org-writes.sh`](../scripts/capture/org-writes.sh)'s team with a child, a member and a repository: who sees a secret or closed team, the members of child teams, the owner-as-maintainer membership, the team's repositories' `permissions`, the permission check, `members_count` and `repos_count`, and the order.

## How a body is made

GitHub's representations have many fields. The twin serves the core ones and says nothing about the rest, rather than send a plausible default.

1. **[`fields.txt`](../internal/github/rest/fields.txt)** lists, per schema in GitHub's description, the fields the twin serves. The generator ([REST codegen](rest-codegen.md#the-trimmed-description)) cuts each schema down to them, and from `required` too, so a field the twin doesn't model **is not in the generated Go type**: it can't be zero-filled (ogen writes a required field's zero value) and the body doesn't have it. The generator fails if a schema a served response reaches isn't listed.
2. Every listed field is one of:
   - **modelled**: read from the projection (a name, a timestamp, a visibility, the viewer's permission, a count);
   - **derived** from identity: the URLs, node IDs and avatar URLs are functions of a login, a full name and an ID;
   - a **documented constant**: the true value for every account and repository the model can produce, set in one function in [`constants.go`](../internal/github/rest/constants.go). `TestConstantsNameTheirLimit` keeps a list of the event types reviewed against each group of constants and **fails on any event type not on it**, so a new cause (commits pushed, a pull request opened, a comment posted, a review submitted) makes whoever adds it decide, and a constant that is no longer true must read the projection (as for GraphQL's `isSiteAdmin`).
3. **A body is built as an ordered object and decoded into the generated type** (`rep.go`). The decode fails on a key the type doesn't have and on a required one missing, and encoding it back must give the same JSON, so what ogen sends is exactly what was built: a field dropped silently, a default filled in, or a URL re-escaped is a 500 naming the field, not a wrong body. "The same" is what `json.Unmarshal` reads; it is checked first by the two documents' canonical forms (RFC 8785), which answer only where they agree with it (card 062).
4. **Presence depends on the viewer**, as on GitHub: a key is absent for one viewer and `null` for another (the org tiers below; `permissions` is absent for an anonymous caller), so the builder sets only what the viewer gets.

The constants, with the limit that makes each true:

| Constant | Value | True because |
| --- | --- | --- |
| `gravatar_id`, `user_view_type`, `site_admin` | `""`, `"public"`, `false` | observed on every account; no cause sets them |
| `notification_email`, org `blog`, org `company`, org `twitter_username` | `null` | no cause sets them; an organisation's profile is a name, a description, an email and a location |
| `public_gists`, `is_verified` | `0`, `false` | nothing makes a gist or verifies (`followers` and `following` are counted from the follows since card 068) |
| `stargazers_count`, `watchers_count`, `watchers` | `0` | no stars or watches exist |
| `open_issues_count`, `open_issues` | not a constant | the repository's open pull requests, which GitHub counts as issues, and the twin has no issues (card 017: `Repo.OpenIssues`, from `repos.open_issues`) |
| `language`, `mirror_url`, `topics`, `has_pages` | `null`, `null`, `[]`, `false` | no content, mirror, topic or pages cause |
| `has_downloads` | `false`, **2022-11-28 only** | deprecated, false for every new repository (observed); 2026-03-10 removes it |
| `email`, `failed_at`, `failed_reason`, `team_count`, `invitation_source` (invitations) | `null`, `null`, `null`, `0`, `"member"` | an invitation names a user, never fails, has no teams and no SCIM |
| `enterprise_teams_providing_indirect_membership` | `[]` | no enterprise teams |

**A user's profile** (card 067) is modelled: `name`, `email` (the public one), `bio` (the account's description) and `location` are columns of `actors`, and `company`, `blog`, `twitter_username`, `hireable` (and GraphQL's pronouns) are the user's row in `profiles`, all set by `user_profile_changed`. Unset, each is `null` but `blog`, which is `""` (observed); `hireable` is `null` until set and then `true` or `false` (believed: the personas never set it). An organisation read through `/users/{org}` has none of them.

`forks_count` and `forks` are the repository's real fork count. `direct_membership` is true for an active membership and false for a pending one (observed).

**Omitted fields are absent, never `null`.** A key that is missing means the twin doesn't model it; a `null` is GitHub's own null. So a consumer can tell, every successful response from a served operation carries **`X-Twin-Omitted-Fields`**: the sorted, comma-separated top-level fields of the representation that the twin doesn't serve (for `GET /repos/{o}/{r}`: `allow_forking`, `size`, `license`, ...). The list is generated, not written: `gen` takes each response's schemas from the pinned description for the API version in use and subtracts `fields.txt` (`omitted_gen.go`; a schema marked `unserved:` in `fields.txt`, such as `private-user`, doesn't count). It names fields never served, not fields served but absent for some viewers (`permissions` for an anonymous caller, the org tiers). Nested objects aren't listed; they follow the same `fields.txt` rule.

**Merge methods.** `GET /repos/{o}/{r}` gives a viewer with push `allow_merge_commit`, `allow_squash_merge` and `allow_rebase_merge`, all true (card 041; captured: alpha and admin got them, charlie with read and anonymous didn't). They come from `orgproj.Repo.MergeMethods`, as GraphQL's `mergeCommitAllowed` and the others do. Nothing changes them yet (`TestNoMergeMethodCause`).

**Settings (card 066).** Every field of `orgs/get` and every field of `repos/get` and the repository lists that a milestone 1 recording shows is served; what is left in `X-Twin-Omitted-Fields` is `subscribers_count` (card 069) and fields no recording shows (`anonymous_access_enabled`, `code_of_conduct`, `master_branch`, `template_repository` on lists, and in the organisation's list `delete_branch_on_merge`, `network_count` and `temp_clone_token`). `role_name` is `minimal-repository`'s since card 070 serves it on a team's repositories; the organisation's lists leave it out, as no recording shows it there, though the header no longer names it. Each served field's source:

| Field | Source | Who sees it |
| --- | --- | --- |
| `allow_forking` | `repo_settings_changed`'s `allow_forking`, and for a private repository also the organisation's `members_can_fork_private_repositories` (`orgdomain.RepoSettings.Effective`) | everyone who can read |
| `web_commit_signoff_required` | the repository's setting, or the organisation's | everyone who can read |
| `pull_request_creation_policy` | `repo_settings_changed`, default `all` | everyone who can read |
| `allow_auto_merge`, `allow_update_branch`, `delete_branch_on_merge`, `squash_merge_commit_title`/`_message`, `merge_commit_title`/`_message` | `repo_settings_changed`, GitHub's defaults when nothing sets them (`false`, `COMMIT_OR_PR_TITLE`/`COMMIT_MESSAGES`, `MERGE_MESSAGE`/`PR_TITLE`; captured) | push (declared `mergeSettingsBelowPush`) |
| `use_squash_pr_title_as_default` | derived from the squash title (`UseSquashPRTitleAsDefault`); **2022-11-28 only** | push |
| `size` | derived: the repository's distinct file contents in KB, rounded up, 0 with no commits (`prproj` `repo_size` system). GitHub's is storage on disk, so replay declares its value (`causeStorageSize`) and compares its type | everyone |
| `license` | `null`: no event writes a license file the twin detects (a documented constant) | everyone |
| `network_count` | the fork network's size less one (`repos.network_id`) | everyone (`repos/get`) |
| `temp_clone_token` | `""` on a public repository, `null` for an anonymous caller, else 29 base32 characters from the viewer and the repository id, so it is stable across reads (GitHub's is random: `causeGitHubRandom`). The twin's git server doesn't accept it | everyone (`repos/get`) |
| `custom_properties` | `{}` on an organisation's repository, absent on a user's (custom properties are later) | everyone |
| `security_and_analysis` | the Free plan's values: an organisation's repository takes its `*_enabled_for_new_repositories` settings, a user's has secret scanning and push protection on | admin; on `repos/get` only for a public repository, in the lists on any (captured) |

`orgs/get` has three tiers. Everyone gets `has_organization_projects` and `has_repository_projects`. A member also gets `default_repository_branch`, the `members_can_*` creation, deletion and fork flags, `members_allowed_repository_creation_type` (`all`, `private` or `none`, from the flags), `readers_can_create_discussions`, `web_commit_signoff_required` and the others GitHub shows a member, with `null` for `billing_email`, `collaborators`, `disk_usage`, `private_gists`, `default_repository_permission` and `two_factor_requirement_enabled`. An owner gets their values, the `*_enabled_for_new_repositories` family, the secret scanning settings (`secret_scanning_push_protection_custom_link_enabled` on 2022-11-28 only) and `secret_scanning_validity_checks_enabled`. Every setting is a field of `org_setting_changed`, with GitHub's default until one is set. `collaborators` counts the distinct users with a direct grant on one of the organisation's private repositories (captured: 2, then 3, in `org-users`); `disk_usage` is the sum of its repositories' `size`; `private_gists` is 0 (no gists). [domain.md](domain.md#organisation) said the repository `*_url` templates were not implemented; they are served, because each is a function of the full name and was observed, so the earlier line is superseded. `TestRepresentationFields` pins each representation's keys per viewer, so a new field is a decision.

## What each viewer gets

Observed 2026-11-29 against `ghtwin-lab` as `admin`, `alpha`, `charlie` (the non-member) and anonymously, read-only, and **not yet a recording**. Where only one case was tried the rule is generalised and marked believed.

- **`GET /orgs/{org}` has three tiers**: an owner gets every field with values; a plain member gets the plan, `total_private_repos` and the `members_can_*` flags, and `null` for `default_repository_permission` and `two_factor_requirement_enabled` (GraphQL answers `FORBIDDEN` for the same settings); a non-member and an anonymous caller get the 29 profile keys only. An organisation with no name has no `name` key. Only an owner gets `secret_scanning_validity_checks_enabled`, `false` (a constant: no secret scanning), which GitHub's description lacks ([overlay](rest-codegen.md#overlay)).
- **`permissions`** is cumulative and viewer-dependent: write is `push`, `triage` and `pull` true with `admin` and `maintain` false; base read is `pull` only; a non-member of a public repository `pull` only; **an anonymous caller gets no `permissions` key at all**.
- **A hidden private repository is the same 404 as a missing one**, down to the byte and the `documentation_url` of that operation.
- **`/orgs/{org}/members/{user}`**: a viewer who can see concealed members gets 204, or 404 with "User does not exist or is not a member of the organization" for a user that exists and plain "Not Found" for one that doesn't. Everyone else (a non-member, a pending invitee, anonymous) gets a **302** to `/organizations/{id}/public_members/{user}` (an empty `text/html;charset=utf-8` body with no media type or OAuth headers, captured 2026-12-01), and a 404 for a user that doesn't exist. A user asking about themselves gets the 204 or 404 (captured: charlie, a pending invitee).
- **`/orgs/{org}/memberships/{user}`**: a non-member gets **403** "You must be a member of `{org}` to see membership information for `{user}`." for a user that exists, 404 for one that doesn't; anonymous gets 401. A pending invitee's own membership has `state: "pending"`, `direct_membership: false`, and `/user/orgs` doesn't list it.
- **An organisation invitation's `created_at`** has milliseconds and a `+11:00` offset (`2026-11-28T23:54:52.000+11:00`: `org-users` 001, 015, 616, `scopes` 063), unlike every other timestamp; an App installation's `created_at` and `updated_at` do too (`org-users` 023, not served), and a repository invitation's doesn't (`Z`, `org-reads` 057). `+11:00` is Melbourne's summer offset, where the lab's owner set things up. Believed: the zone is the viewer's or the inviter's profile time zone (the owner was both in every capture). The twin has no profile time zones and renders this one field in `Australia/Melbourne` for everyone (`localTimestamp`; `time/tzdata` is embedded, so winter dates get `+10:00` on any host). The capture that would settle it: the invitations list read by a second owner whose profile time zone differs.
- **A member's `plan.filled_seats`** counts pending invitations (captured 2026-12-01).
- **`/orgs/{org}/invitations` and `/outside_collaborators`** are owners only. A member and a non-member get the same 403 ("You must be an admin to view organization pending invitations."; "You must be an owner of this organization to list outside collaborators.").
- **Collaborators and their permission need push access.** A non-member on a **public** repository gets a 403 ("Must have push access to view repository collaborators."; "...to view collaborator permission."), and a member with only base read on a **private** repository gets a **404**. Only those two cases were seen, so the rule that a viewer below push gets a 404 on a private repository and a 403 on a public one is believed. The permission endpoint answers for any account that exists: an unrelated user is `none` with `role_name: ""` on a private repository and `read` on a public one, an organisation's login is `none` everywhere, and an unknown account is a 404 "`{user}` is not a user".
- **`/installation/repositories`**: a user's token is 403 "You must authenticate with an installation access token in order to list repositories for an installation." and no token 401. **The body for an installation token is from the spec**, not observed (no installation token was available): `total_count`, `repository_selection` and the repositories.
- **A bad token is 401, anonymous on a viewer-only route is 401** with `Requires authentication`. The `documentation_url` is the generic one for most, and the operation's own for `GET /user/repos` and `/installation/repositories` (observed).

An App's bot is treated as believed everywhere: a non-member of the organisation for the profile tiers, the `members` permission for concealed members, 403 on `/user` and the routes that are the user's own, and no `administration` for invitations and outside collaborators.

## Pagination and the `Link` header

`page` and `per_page` are offsets over the same deterministic order as GraphQL's keyset pages (`PageArgs.Offset`), so REST shows its own duplicates and gaps under change. Observed 2026-11-29 on five-row listings:

- `per_page`: a whole number from 1, capped at 100; `0`, a negative, `abc`, `1.5` or nothing is the default **30**. A leading space is allowed (`%201` is 1).
- `page`: a whole number from 1; `0`, a negative, `2x` or nothing is page 1; leading zeros are fine. A page too large for 64 bits is a 422 "Pagination exceeds maximum limit of 9223372036854775807".
- **`Link`** comes in the order **prev, next, last, first**, with only the rels that apply: `prev` and `first` from page 2, `next` before the last page, and `last` whenever the page isn't the last, beyond the end too. A page beyond the last has `prev` pointing at the last page, not `page - 1`. No rows, no header.
- The URL **is not the request's**: `/orgs/{org}/x` links to `/organizations/{id}/x`, `/repos/{o}/{r}/x` to `/repositories/{id}/x`, and `/users/{u}/repos` to `/user/{id}/repos`. The query is the request's, parameter order kept, a repeated parameter keeping its last value, `page` replaced in place or appended, and values re-encoded.
- **Those URLs are served.** `/organizations/{id}/x`, `/repositories/{id}/x` and `/user/{id}/repos` answer as the named route does, for a viewer who could ask for it (an ID the viewer can't see is the usual 404), so a consumer that follows `rel="next"` verbatim keeps paging (`alias.go`; found by the [agreement tests](api-agreement.md)).
- **API URLs are rooted where the twin was reached** (`http://127.0.0.1:8080`, or `https` behind `X-Forwarded-Proto: https`, or the `-api-url` origin), not at `api.github.com`: clients such as octokit follow `rel="next"` verbatim, and a Link to the real GitHub would leave the twin. Web, avatar and git URLs stay GitHub's, as GraphQL's do.

## Query parameters

GitHub ignores malformed values (observed), and so does the twin, except where it can't honour one: that answers **501 `not implemented: <parameter>`** naming it, never a silent default.

| Operation | Rules (observed unless marked) |
| --- | --- |
| `GET /orgs/{org}/repos` | `type`: `all` (also for an unknown or wrongly cased value), `public`, `private`, `forks`, `sources`, `member` (every repository of the organisation for a member; none for a non-member), `internal` (none). **No `sort` is the listing's own order, by ID, ascending, `direction` honoured; any `sort` is a sort** (`created`, `updated`, `pushed`, `full_name`, an unknown one meaning `created`), descending unless `full_name`. An empty `sort` is none |
| `GET /users/{user}/repos` | Public repositories only. `type`: `owner`, `all`, anything else is the same; `member` is empty for an organisation and, for a user, the public repositories they hold a direct grant on; `all` adds their own (captured: `org-reads`). Default order by full name, ascending, with the same `sort` and `direction` rules |
| `GET /user/repos` | `affiliation` (comma-separated, case-sensitive, default `owner,collaborator,organization_member`; with no known value, nothing), `visibility` (`all`, `public`, `private`; anything else is all), or `type` (`owner`, `public`, `private`, `member`, anything else is all), which with either of the others is a 422 "If you specify visibility or affiliation, you cannot specify type." (even `type=all`). `owner` is repositories they own, `collaborator` a direct grant on one they don't (a member's base read is no grant), `organization_member` every repository of an organisation they belong to that they can see. `type=member` is `collaborator` (observed). `since` and `before`, whatever their value (a time before or after everything, or `nope`), keep only the repositories reached through organisation membership alone, not owned or granted: with either, alpha's list was only private-collab (`org-reads` 41 to 45), against four without them (`scopes`). Believed in general; no time rule was seen. With `affiliation` or `type` alongside they are 501 |
| `GET /orgs/{org}/members` | `role=admin\|member`, anything else is all. `filter=2fa_disabled` or `2fa_insecure` is a 422 "Only owners can use this filter." for a non-owner (observed). For an owner, `2fa_disabled` is the users whose two-factor is off and `2fa_insecure` those using SMS (believed: GitHub's docs call SMS the insecure method), from `user_two_factor_set`; a user with no such event is off. The lab's personas all enrolled TOTP, so both are `[]` there (captured: `org-reads`). The same holds on `outside_collaborators`, where a non-owner's 403 comes before the filter. Other `filter` values are ignored, case-sensitively |
| `GET /repos/{o}/{r}/invitations`, `GET /user/repository_invitations` | `per_page` and `page`; oldest first (believed). An invitation is `expired` 7 days after it was made (believed) |
| `GET /orgs/{org}/invitations` | `role=admin\|direct_member`; `billing_manager`, `hiring_manager` and `invitation_source=scim` list nothing (the model has no such invitation), anything else is all |
| `GET /repos/{o}/{r}/collaborators` | `affiliation=all\|direct\|outside` (anything else all); `permission=pull\|triage\|push\|maintain\|admin` keeps that role and above (observed: `push` lists writers and admins), `moderate` is 501, any other value a 422 "The permission '`x`' is not valid. Supported values are: pull, triage, moderate, push, maintain, admin." |
| `GET /user/memberships/orgs` | `state=active\|pending`, anything else a 422 "If you pass a state to this endpoint, it must be either 'pending' or 'active'." |

## Writes

The organisation domain's first writes (card 072), in [`service_repo_write.go`](../internal/github/rest/service_repo_write.go). Each is a command handler in the shape every later write copies ([`write.go`](../internal/github/rest/write.go), [event log: writes](event-log.md#writes)): who the viewer is, its permission against the projection, the body checked against the projection, one event through `Twin.Writer()` with the domain's refusals mapped to GitHub's answers (`service.command`), and the answer read back from the projection. A refusal appends nothing and leaves the clock where it was (`twintest.WantNothingAppended`).

| Operation | Event | Answers |
| --- | --- | --- |
| `POST /orgs/{org}/repos` | `RepoCreated` | 201 with the full repository as `GET /repos/{o}/{r}` shows it, less `temp_clone_token` and `security_and_analysis` (captured: a later GET adds them), and its URL in `Location`. 401 anonymous; 403 "Resource not accessible by integration" for an App's bot; 404 for an organisation that isn't there or a token without `repo` (or `public_repo`, for a public repository); 403 "You need admin access to the organization before adding a repository to it." for anyone the organisation's creation settings don't allow; 422 "Repository creation failed." with `{"resource":"Repository","code":"custom","field":"name","message":"name already exists on this account"}` for a name taken (case folded) |
| `POST /user/repos` | `RepoCreated` | The same, in the viewer's own account |
| `DELETE /repos/{o}/{r}` | `RepoDeleted` | 204, after which every read and list is 404 and the name is free. 404 for one the viewer can't see; 403 "Must have admin rights to Repository." below admin, for an admin whose token lacks `delete_repo`, and when the organisation's setting keeps deletion from members (the domain's refusal) |

The body: `name`, `description`, `homepage`, `private`, `visibility` (`public` or `private`; `internal` is 501), `auto_init`, `has_issues`, `has_projects`, `has_wiki`, `has_discussions` and `is_template`. ogen fills every field the description gives a default, so a field "sent as its default" and "not sent" are the same; the event records only what differs from GitHub's defaults. The new repository starts with GitHub's default settings (`orgdomain.DefaultRepoSettings`, card 066) on the organisation's `default_repository_branch`, and a member may create only the visibilities the organisation's `members_can_create_*` flags allow. A member who isn't an owner becomes the new repository's admin through a direct grant, whatever the base permission, so the 201 and every read show `admin: true`, the direct collaborators list them as admin, and the grant counts toward a private repository's organisation's `collaborators` (believed: GitHub lists the creator as a direct admin collaborator; captured for an owner, who gets no grant, `org-reads` 016). The domain and the projection derive it from `RepoCreated`'s actor; the event stores no grant. Anything else off its default (`team_id`, `gitignore_template`, `license_template`, the merge and branch settings, which card 073 could record now that card 066 models them) is 501, as is a name GitHub would rewrite rather than refuse (`my repo`), and deleting a repository that has forks (what becomes of them isn't modelled). A body that isn't JSON is 400 "Problems parsing JSON", one without `name` 422 `Invalid request.` naming it, an empty name 422 "Repository creation failed." with a `too short` error. A write reads its body as JSON whatever the `Content-Type` (curl's `-d` sends a form type).

A private repository in an organisation on GitHub Free has no wiki, whatever `has_wiki` says (captured, `new-repos` 015): the projection keeps what was asked and derives what reads show from the organisation's current plan and the repository's current visibility, so making it public or upgrading the plan shows the wiki again (believed).

The 201s send `ETag`, no `Last-Modified`, and, in `2022-11-28`, the `Deprecation`, `Sunset` and `Link: <…>; rel="deprecation"` headers GitHub sends on that version's creates (captured, `new-repos`); a delete's 204 has none of them (captured).

Captured (`new-repos`, `forks`, `git-rest`, `issues-rest`, `issues-graphql`, all `2022-11-28`): an owner creating in an organisation, its 201 body, `Location` and headers; an admin deleting, its 204 and the 404s after. Believed until [`org-writes.sh`](../scripts/capture/org-writes.sh) runs (it needs the test org): every refusal and its wording, `POST /user/repos`, the bad-body answers, the scopes rule beyond `X-Accepted-OAuth-Scopes`, and every write in `2026-03-10`. Each is labelled `believed:` in the code.

### Collaborators and invitations

Card 075, in [`service_collab_write.go`](../internal/github/rest/service_collab_write.go), the same shape. Who may is the domain's rule (an admin of the repository; the invitee for their own invitation; a collaborator removing themselves), so a seed is refused the same way.

| Operation | Event | Answers |
| --- | --- | --- |
| `PUT /repos/{o}/{r}/collaborators/{u}` | by where the user stands: `CollaboratorPermissionChanged` (already a collaborator, another permission), none (the same one), `CollaboratorAdded` (an active member of the owning organisation), `CollaboratorInvited` (anyone else) | 204 for a collaborator or a member (captured: the issue and git captures, admin adding bravo); 201 with the invitation as the lists show it but without `expired`, and `Location: …/user/repository_invitations/{id}`, for an invitation (captured: `org-reads` 056); 201 with the existing invitation, nothing appended, for a pending invitee at the same permission. `permission` is `pull`, `triage`, `push` (the default), `maintain` or `admin`; `moderate` and any other name (a custom role) are 501. On a user's repository the permission is ignored and is write (GitHub's description). 404 for a repository the viewer can't see or a user that isn't one; 403 "Must have admin rights to Repository." below admin; 422 "Repository owner cannot be a collaborator" for a user's repository's owner. 501 for inviting a pending invitee again at another permission, or after their invitation expired |
| `DELETE /repos/{o}/{r}/collaborators/{u}` | `CollaboratorRemoved` | 204 (captured: `org-reads` 079). An admin, or the collaborator themselves (GitHub's description); 403 for anyone else who sees the repository. A user who isn't a collaborator is 204 with nothing appended; one with a pending invitation instead is 501. It also cancels the invitations to the repository the collaborator sent |
| `PATCH /repos/{o}/{r}/invitations/{id}` | `CollaboratorInvitationChanged` | 200 with the invitation, `expired` included. No `permissions`, or the same one, appends nothing; `moderate` is 501, as is a permission other than write on a user's repository |
| `DELETE /repos/{o}/{r}/invitations/{id}` | `CollaboratorInvitationRemoved` | 204. 404 for an ID that isn't one of the repository's pending invitations (captured: `org-reads` 080, an accepted one); 403 below admin |
| `PATCH /user/repository_invitations/{id}` | `CollaboratorInvitationAccepted` | 204, and the invitee is a collaborator at the invited permission (captured: `org-reads` 066, with `Deprecation` and `Sunset` on `2022-11-28`). 404 for an invitation that isn't the viewer's, or has expired |
| `DELETE /user/repository_invitations/{id}` | `CollaboratorInvitationDeclined` | 204, expired or not; 404 for one that isn't the viewer's |

An invitation expires `InvitationLifetime` (7 days) after it was made: a rule on the clock, not a job. The lists then show `expired: true`, accepting is a 404, and the admin may still change or cancel it and the invitee decline it.

`X-Accepted-OAuth-Scopes` is empty on the collaborator and admin invitation writes (captured) and `public_repo, repo, repo:invite` on the invitee's (captured on accept). The invitee's writes need one of those scopes (a 404 without, believed).

Believed until `org-writes.sh` runs: every refusal and its wording, `update-invitation` and `decline-invitation-for-authenticated-user` as a whole, a second add or remove, the 201 for a pending invitee (from GitHub's answer to a repeated organisation invitation), the 404 for an expired invitation, the cascade of a removed inviter's invitations, and all six in `2026-03-10`. The 204-twice that `docs/raw-captures.md` records for cancelling is the organisation invitation's; a repository invitation already gone is a 404 (captured).

## Blocks

Card 078, in [`service_blocks.go`](../internal/github/rest/service_blocks.go): an organisation's blocks, for its owners, and the viewer's own, with `user_blocked` and `user_unblocked` ([domain](domain.md#blocks)) as the writes' events.

| Operation | Answers |
| --- | --- |
| `GET /orgs/{org}/blocks` | Owners only: the blocked users as simple users, in the order blocked (believed), paged by `page` and `per_page` with a `Link` (the description declares none; believed, as GitHub's other lists). 404 for anyone else (captured: `org-users`, a member, a member and a pending invitee, both versions); 401 anonymous (believed) |
| `GET /orgs/{org}/blocks/{user}` | Owners only: 204 if blocked, 404 if not (captured) or no such user |
| `PUT /orgs/{org}/blocks/{user}` | 204. 404 for a non-owner, a token without `admin:org`, or no such user (an organisation's login included); 422 "Organization members cannot be blocked" for an active member (the owner too); 422 "Blocked user has already been blocked"; 403 for an App's bot |
| `DELETE /orgs/{org}/blocks/{user}` | 204, or 404 if the user isn't blocked |
| `GET /user/blocks`, `.../{user}` | The viewer's own, as the organisation's. Needs `user`: without it a 404 with `X-Accepted-OAuth-Scopes: user` (captured: every persona, both versions) |
| `PUT /user/blocks/{user}`, `DELETE ...` | As the organisation's, with 422 "You can't block yourself" for the viewer's own login |

`X-Accepted-OAuth-Scopes` is `admin:org, repo` on the organisation's reads and `user` on the viewer's (captured), and believed `admin:org` and `user` on the writes. What a block takes away (grants, invitations) shows in every read, through both APIs (`TestBlocksReadBackAcrossAPIs`); GraphQL has no block fields in milestone 1.

`PUT /repos/{o}/{r}/collaborators/{u}` (card 075) answers a block's refusal (`orgdomain.ErrBlocked`, through `refusals.blocked`) 422 "User is blocked" (believed wording).

Captured: only the empty lists and the 404s above (`org-users`). Believed until `org-writes.sh` gains a block chapter, run last and undone at once (blocking a persona would break later captures): every write, every 422's wording, the 204 of a check, the list's order and `Link`, and the writes' scopes.

## Follows, keys and social accounts

Card 068's 14 reads (`service_social.go`), served from `user_followed`, `ssh_key_added`, `social_account_added` and their removals ([domain model](domain.md#actor)). `org-users` captured them for every persona in both versions, but every persona follows no one and has no keys or social accounts, so only the empty lists, the 404 checks and the scope 404s are observed. Every non-empty body is believed from GitHub's description, until `org-writes.sh` follows and card 080's capture adds a key and a social account.

| Read | Answer |
| --- | --- |
| `GET /users/{u}/followers`, `/following`, `GET /user/followers`, `/following` | `simple-user`s in the order they followed (believed), paged by `per_page` and `page`. An organisation has followers; `following` lists users only. An unknown account is a 404 |
| `GET /users/{u}/following/{t}`, `GET /user/following/{t}` | 204 if followed, else a 404 naming the operation, with an empty `X-Accepted-OAuth-Scopes` (observed). A missing account is the same 404 |
| `GET /users/{u}/keys` | `key-simple`: `id` and `key` only, the key without its comment (believed) |
| `GET /users/{u}/ssh_signing_keys` | `ssh-signing-key`, anyone may read them |
| `GET /user/keys`, `/user/keys/{id}` | `key`, the viewer's own authentication keys, with `url` (`/user/keys/{id}`), `title`, `verified` (always true: the twin adds no unverified key), `read_only`, `created_at` and `last_used` null. Needs `read:public_key` (or `write:` or `admin:`): without it a 404 that names `admin:public_key, read:public_key, write:public_key` (observed). Another user's key, a signing key or no key is a 404 |
| `GET /user/ssh_signing_keys`, `/user/ssh_signing_keys/{id}` | The same for signing keys with `read:ssh_signing_key`. The get by ID's 404 named no scope (`X-Accepted-OAuth-Scopes` empty, observed), which the twin copies |
| `GET /users/{u}/social_accounts`, `GET /user/social_accounts` | `social-account`: `provider` and `url`, in the order added (believed). No scope needed (observed) |

A user's `followers` and `following` (and an organisation's) count the follows; `following` counts users only. The provider is the host's (`x.com` and `twitter.com` are `twitter`, `bsky.app` `bluesky`, and so on through GraphQL's `SocialAccountProvider`; `www.` and `m.` ignored), a `/@name` path on any other host `mastodon`, and anything else `generic`. `hometown` is never derived: GitHub's docs name no rule for it. A key in use for the same purpose on any account is refused, and a key's fingerprint, where GraphQL shows one, is derived from it. The base world's tokens have no key scope, so the agreement suite doesn't compare the viewer's key reads; `social_test.go` reads them with a token that has.

## REST API versions

One projection, one set of generated types, two versions. The generator reads both pinned descriptions and makes a field that `2026-03-10` removes optional where `2022-11-28` requires it (`has_downloads`), and strips GitHub's schema defaults (ogen would fill `has_downloads: true` into a body that left it out). A handler sets such a field only for the version that has it. `TestFieldsFollowTheVersion` checks that every field served exists in the version's pinned schema, and that the two versions otherwise render the same.

`/user` and `/users/{user}` are `oneOf` private-user and public-user, which ogen encodes with the discriminator `user_view_type` first, so those two bodies start with it instead of `login`. Key order in JSON is not meaningful; noted for the fidelity comparison.

## Believed, not observed

A user's profile with fields set (every persona's are empty but the bio; `org-users` reads mojombo's, which the lab tells as recorded); the hovercard's 30 days, its `repository` subject, its sentence for several organisations, and whether a user's location or company adds a context; `GET /user/emails`' body and order, and the noreply address in it; `GET /users` leaving bots out; the App's bot on every route; what GitHub does for a fork's parent or source the viewer can't read, which the twin omits (`parent` and `source` themselves are captured: `forks`, without `permissions`); organisation membership counting for `/user/repos` beyond one member; `since` and `before` on `/user/repos` beyond one member; `2fa_insecure` meaning SMS; an anonymous caller on `/orgs/{org}/organization-roles` (404); a member with read getting the 403 on a public repository's collaborator check; the time zone of an invitation's `created_at` (above); that `total_private_repos` counts every private repository, not only those a member can read; ordering of `/installation/repositories`, `/user/memberships/orgs` and `/user/orgs` beyond one row.

## Decisions

- **Errors go through one path** (`exchange.fail`, `ErrProblem`), not ogen's typed error responses, because GitHub answers with statuses a route's description doesn't list (a 403 on a route that documents a 404, a 422 with its own message) and a typed response can't carry its message and `documentation_url`.
- **Bodies are built as ordered objects and decoded**, not filled into generated structs field by field: one builder per concept, shared by the three repository schemas and the user shapes, with the generated type as the check.
- **Parameters the twin can't honour are 501**, as GraphQL's arguments are, so a consumer finds the gap instead of getting a list that quietly ignores its filter.
- **API URLs follow the twin's origin**, by one rule in [`internal/github/urls`](../internal/github/urls/urls.go) that REST and GraphQL share, so the two APIs give the same URL for the same thing (card 012 needn't normalise): the `-api-url` flag (`GITHUB_TWIN_API_URL`) if set, else the origin the request reached (`X-Forwarded-Proto` honoured). GraphQL has no API-URL fields; its web, avatar and git URLs are the same constants as REST's.
- **Repository `*_url` templates and node IDs are served**, because they are functions of identity and were observed.
- **Rate-limit headers, ETags and conditional requests** are [rate limits](rate-limits.md) (card 025). `X-OAuth-Scopes`, `X-Accepted-OAuth-Scopes` and `X-OAuth-Client-Id` are [token scopes](server.md#token-scopes) (card 028). `GET /user`, `GET /users/{user}` and `GET /orgs/{org}` send `Last-Modified`, the account's `updated_at` (captured 2026-12-01).
