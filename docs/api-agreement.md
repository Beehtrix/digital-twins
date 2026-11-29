# API agreement tests

> How the metamorphic tests check that GraphQL and REST tell the same story about the same world, which differences are declared, and how a new domain adds its entities (card 012).

Both APIs render one projection, so for any viewer they must show the same entities with the same IDs, node IDs, URLs, timestamps, counts, order and permissions. The tests in [`internal/github/agreement`](../internal/github/agreement/doc.go) ask the **real HTTP server** (`server.New`) over both APIs, never the Reader, so a rendering bug in either API shows up. They need no GitHub and no token.

```mermaid
flowchart LR
  e[entity] --> r[REST read] --> rf[facts]
  e --> g[GraphQL read] --> gf[facts]
  rf --> d[declared differences] --> c{equal?}
  gf --> d
  c -- no --> f[fail: unexplained difference]
```

## What is compared

For each entity, **every viewer** (`world.Viewers()`: owner, three kinds of member, pending invitee, outside collaborator, non-member, user-account owner, the App's bot, anonymous), **every subject** (each user, organisation and repository in the log, read from `GET /_twin/events`, plus one that doesn't exist), and **two page sizes** (100, and 1 so that every list crosses Link headers and cursors):

- the same outcome: REST 404 is GraphQL `NOT_FOUND`, 403 is `FORBIDDEN`, 401 is a refusal to authenticate;
- the same rows in the same order, as facts: IDs, node IDs, logins and names, web paths, avatar URLs, timestamps, counts (`totalCount` against the rows over all pages), flags, visibility, parent, and the viewer's permission (REST's cumulative `permissions` object against `viewerPermission`);
- the same list under each ordering REST and GraphQL share (`created`, `updated`, `pushed`, `full_name` against `CREATED_AT`, `UPDATED_AT`, `PUSHED_AT`, `NAME`; `type` against `privacy`; `role` against the edge's role).

Also: both REST versions give the same facts (`TestRESTVersionsAgree`); a REST `node_id` is a GraphQL node ID and `node(id:)` finds what REST shows the viewer and hides what REST hides (`TestNodeIDsResolveToTheSameEntity`); GraphQL refuses an anonymous caller (`TestAnonymousGraphQLIsRefused`). **Anonymous** is compared with a non-member (`erin`) over GraphQL, since GraphQL refuses a caller with no token: the world as the public sees it.

The entities, in `org_entities_test.go` and `org_entities2_test.go`: user, viewer, organization (profile, owner-only settings, private count), viewer's membership, repository, organization / user / viewer repositories, members, public members, member check, membership role, pending members, collaborators, outside collaborators, collaborator permission, viewer's organisations and memberships, installation repositories.

**Agreement under change** (`change_test.go`): events are appended through `POST /_twin/events` and the clock moved through `POST /_twin/clock`, and after each (a repository created, made private, forked, archived; a grant; the base permission dropped to none; a member joining; a profile change) the whole comparison runs again and the change itself is asserted visible in both. `TestAgreementAtTheSameClockTime` dates events in the future: neither API shows them until the clock reaches them, and both do the second it does.

## Declared differences

A difference is declared once, on the entity (or in `globalDifferences`), with its reason, as a function that rewrites the two results into the common form. Whatever still differs fails. In the base world, a declared difference that never applies fails too (it is stale), unless it is `optional` (it needs a change to show). The same goes for fields: a REST key no column maps and no `restOnly` glob names fails, and `coverage_test.go` fails if an operation in `operations.txt` or a field in `fields.txt` (for `Query`, `Organization`, `User` and `Repository`) is compared by no entity.

| Difference | Where |
| --- | --- |
| `User.email` is `""` over GraphQL, `null` over REST | `emailIsEmpty` |
| REST `GET /users/{u}` serves organisations; GraphQL `user()` doesn't | `restAccountsSpanOrgs` |
| Owner-only settings: GraphQL `FORBIDDEN` for everyone else, REST gives members `members_can_fork_private_repositories` | organization settings |
| REST serves private-repository counts to members only; REST counts all private repositories, GraphQL those the viewer can read | organization private repositories |
| REST 404 (below push on a private repository) is GraphQL `FORBIDDEN` for collaborators | `restHidesBelowPush` |
| REST `permissions` is absent for anonymous; null `viewerPermission` for the App's bot | `viewerPermissionDifferences` |
| REST 401 for anonymous where a non-member gets 403 or 404 | `globalDifferences` |
| The collaborator-permission endpoint answers for any account, with `READ` on a public repository; `collaborators(login:)` lists collaborators only | collaborator permission |
| REST 404 for "no membership" (and for a missing organisation) | member check, membership role, viewer's membership |
| REST `/user/memberships/orgs` lists `pending`; `viewer.organizations` doesn't | viewer's memberships |
| REST `full_name` order is by owner/name, GraphQL `NAME` by name | viewer repositories |
| REST refuses an App's bot every `/user` route | viewer's membership |

Everything REST-only (plan, URL templates, constants) is a named `restOnly` glob with a reason; see `columns_test.go`.

## Pull requests: the GraphQL half

Card 018 added the pull request entities (`pr_entities_test.go`): the pull request, a repository's pull requests (with state and order variants), and its labels, files, commits, comments, reviews, reactions, assignees and review requests. Each has its columns with both sides' names, taken from [domain-pull-requests.md](domain-pull-requests.md), and a GraphQL read, but no REST read: `restPending: "019"`. Until then `checkGraphQLAlone` checks the GraphQL side by itself, for every viewer and pull request (including a missing number and a missing repository): every column resolves, and the thing is visible exactly when its repository is. `PullRequest` is in `gqlChecked`, so a served field must be a column or declared; `reviewDecision` and `reviewThreads` are GraphQL-only, and `reactionGroups` waits for REST's rollup.

**TODO for card 019**: give each entity its `ops`, `rest` (and drop `restPending`), its `restOnly` keys, and the declared differences of [Where REST and GraphQL disagree](domain-pull-requests.md#where-rest-and-graphql-disagree) (state and `merged`, `body` null against empty, `active_lock_reason` case, `removed` against `DELETED`, reaction contents, list items without counts). A review request's column is its `type`, because a column's path can't hold GraphQL's inline fragment.

## Adding a domain

Each domain is a small change:

1. **Columns** (`columns_test.go` is the model): one `column{name, rest, gql}` per field, with `restMap` or `gqlMap` where the representations differ (`level` turns REST's `permissions` into a GraphQL enum). The columns are also the GraphQL selection.
2. **Entities**: a function returning `entity{...}` with `ops` (REST operation IDs), `nodeType`, `subjects` (from the log's `cast`: add the new subjects, such as PR numbers, to `readCast`), `rest` and `graphql` (use `restOne`, `restMany`, `gqlOne`, `gqlMany`, which also follow every page), `variants` for orderings and filters, and `differences`.
3. **Register** them in `allEntities` (`registry_test.go`).
4. **Run**. The coverage tests list every operation or field not yet compared; the base-world test lists every unexplained difference. Declare a difference only after checking `domain.md` (and, read-only, real GitHub) says it is real.
5. For **changes**, add a step to `TestAgreementUnderChange`: the events as JSONL, and what must now be visible.

## What it found

- **REST `Link` headers named URLs the twin didn't serve.** The twin wrote GitHub's `/organizations/{id}/...`, `/repositories/{id}/...` and `/user/{id}/repos` (observed) and then answered them 404, so a consumer following `rel="next"` verbatim, as octokit does, stopped at page 1. They are now aliases of the named routes, resolved for the viewer (`internal/github/rest/alias.go`, `TestLinkTargetsAnswer`).
- Disagreements that turned out to be real GitHub behaviour are the declared differences above.

## Not compared yet

- `GET /installation/repositories` for users (403 for every user token: matrix tests), and `user(login).organizations` (REST has no operation for it: `GET /users/{u}/orgs` isn't served yet).
- Bots as accounts (no REST route serves them), `permissionSources`, `hasTwoFactorEnabled` (not served).
- Rate limits, ETags and error bodies (each API's matrix tests cover them; the shapes differ by design).
- Against real GitHub: that is the fidelity work.
