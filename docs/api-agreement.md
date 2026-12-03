# API agreement tests

> How the metamorphic tests check that GraphQL and REST tell the same story about the same world, which differences are declared, and how a new domain adds its entities (card 012), and how the suite is split into processes (card 059).

Both APIs render one projection, so for any viewer they must show the same entities with the same IDs, node IDs, URLs, timestamps, counts, order and permissions. The tests in [`internal/github/agreement`](../internal/github/agreement/doc.go) ask the **real HTTP server** (`server.New`'s handler: routing, authentication, faults, rate limits and both APIs) over both APIs, never the Reader, so a rendering bug in either API shows up. They need no GitHub and no token. The requests are served in process (`httptest.NewRequest` into a recorder), not over a loopback socket, which cost more than the twin's own work (card 055).

```mermaid
flowchart LR
  e[entity] --> r[REST read] --> rf[facts]
  e --> g[GraphQL read] --> gf[facts]
  rf --> d[declared differences] --> c{equal?}
  gf --> d
  c -- no --> f[fail: unexplained difference]
```

## What is compared

For each entity, **every viewer** (`world.Viewers()`: owner, five kinds of member (public, concealed, base permission only, maintain, triage), pending invitee, outside collaborator, non-member, user-account owner, the App's bot, anonymous), **every subject** (each user, organisation and repository in the log, read from `GET /_twin/events`, plus one that doesn't exist), and **two page sizes** (100, and 1 so that every list crosses Link headers and cursors):

- the same outcome: REST 404 is GraphQL `NOT_FOUND`, 403 is `FORBIDDEN`, 401 is a refusal to authenticate;
- the same rows in the same order, as facts: IDs, node IDs, logins and names, web paths, avatar URLs, timestamps, counts (`totalCount` against the rows over all pages), flags, visibility, parent, and the viewer's permission (REST's cumulative `permissions` object against `viewerPermission`);
- the same list under each ordering REST and GraphQL share (`created`, `updated`, `pushed`, `full_name` against `CREATED_AT`, `UPDATED_AT`, `PUSHED_AT`, `NAME`; `type` against `privacy`; `role` against the edge's role);
- REST's `Link` header in full, on every page of every list (`checkLinks`, card 061): on page n of N, `prev` is n−1 and `first` 1 from page 2, `next` n+1 before the last, and `last` N on every page but the last, in that order, and no header on a list of one page. Each target is fetched once and must give the rows of the page it names, so a consumer that jumps to `rel="last"` or walks back reads what one following `rel="next"` read.

Also: both REST versions give the same facts (`TestRESTVersionsAgree`); a REST `node_id` is a GraphQL node ID and `node(id:)` finds what REST shows the viewer and hides what REST hides (`TestNodeIDsResolveToTheSameEntity`); GraphQL refuses an anonymous caller (`TestAnonymousGraphQLIsRefused`). **Anonymous** is compared with a non-member (`erin`) over GraphQL, since GraphQL refuses a caller with no token: the world as the public sees it.

The entities, in `org_entities.go` and `org_entities2.go`: user, viewer, organization (profile, owner-only settings, private count), viewer's membership, repository, organization / user / viewer repositories, members, public members, member check, membership role, pending members, collaborators, outside collaborators, collaborator permission, viewer's organisations and memberships, installation repositories, a repository's forks.

**Agreement under change** (`change.go`): events are appended through `POST /_twin/events` and the clock moved through `POST /_twin/clock`, and after each (a repository created, made private, forked, a pull request opened from the fork, archived; a grant; the base permission dropped to none; a member joining; a profile change) the whole comparison runs again, for every entity, viewer and subject but with each entity's first variant in pages of 100 (the base world has covered the other orders, filters and page sizes; running them all on every step took the suite from under a minute to over seven once the pull request entities had REST reads), and the change itself is asserted visible in both. `TestAgreementAtTheSameClockTime` dates events in the future: neither API shows them until the clock reaches them, and both do the second it does. Its "a second before" step is `thenOnly`: nothing becomes visible then (every response was byte-identical to the step before's), so only its `then` checks run after it, not the whole comparison (card 058).

**How it runs** (card 055). Every request holds the twin's one lock, so comparisons sharing a twin queue for it. Each comparison (an entity, or an entity after a step) runs in its own parallel subtest on a twin it borrows from a pool (`twins` in `harness.go`): a twin after the first n steps, made by taking an idle one that is behind and making the steps it lacks, or by building one. A comparison only reads, so a returned twin is as good as new. go test reuses each package's result while nothing it depends on changes: `gitserve` looks `git` up once per process, since the pool builds a varying number of servers and go test keys its cache on every `stat` and `getenv` a test makes (card 058).

**Shards** (card 059). One process can't use more than a few cores: modernc's SQLite takes one process-wide lock on every allocation, and gqlgen resolves fields in goroutines the field gate runs one at a time, so more Ps only wake threads to wait. So the suite is nine test packages, which go test runs as processes side by side (`go test ./internal/github/agreement/...`):

- `internal/github/agreement` holds the harness, as non-test code so that every package can share it (the env and pool, the memo, the columns, the entities and their differences, the steps), and the checks that need every entity or compare none: the coverage tests, `TestEveryEntityIsInOneShard`, the sample's and the memo's tests, each change step's own `then` checks (as `TestAgreementUnderChange/what_each_change_shows`), the bump rules, node IDs, the anonymous refusal and rate limits.
- `shards/<name>` (eight of them: `org`, `pulls`, `pull`, `reviews`, `reviewcomments`, `comments`, `issues`, `pullparts`) each run `TestBaseWorldAgrees`, `TestAgreementUnderChange`, `TestAgreementAtTheSameClockTime` and `TestRESTVersionsAgree` on the entities `shards.go` gives them. An entity is compared whole in one shard, so its base-world verdicts (a stale declared difference, an unmapped REST key) are what they were.

The shards are dealt by each entity's measured serial cost, in full and under `-short`, so that they finish together; the biggest entity, a repository's pull requests, is a shard alone. Entities that send the same requests share a shard, since the memo is per process: a pull request, its labels and its assignees all read `GET /pulls/{n}`, the reviews and each review by ID list the same reviews over both APIs, and so on. `TestEveryEntityIsInOneShard` fails on an entity in no shard or in two, and on a shard without its package. `Main` (`main.go`), every package's `TestMain`, caps a process at 2 Ps and at twice as many parallel subtests as Ps (each comparison running at once builds a twin of its own). On 18 cores, 2 Ps beat 1, 3, 4 and 6 both for the packages alone and in `go test ./...` (card 059). A new entity goes in the shard of the entities it shares requests with, or the cheapest; a new domain may need shards of its own.

**The memo** (`memo.go`, card 058). A read already made in the same state of the twin is answered from a memo with the same bytes, not sent again: a third of the base world's requests were repeats (the anonymous caller's stand-in re-sending erin's GraphQL, variants with the same GraphQL query, reads that don't paginate at page size 1, several entities reading the same pull request). The pool keeps one memo per number of steps made and gives a twin its state's memo only once it has made its steps, so a memo never outlives its state, and a request that could change the state fails the test on a twin that has one. The key is the whole request (method, path and query, token, API version, body). The control plane and reads of the budget (`GET /rate_limit`, GraphQL's `rateLimit`) are never memoised; the budgets are raised and no agreement test scripts a fault, so nothing else a read spends changes an answer. Every comparison still runs, on the same bytes.

**`-short`** (`mise run check`) compares each entity after each change as the owner, the step's actors and a seeded sample of the other viewers: every entity at every step, and as every viewer kind at one step or more (`sampleViewers`, checked by `TestSampleCoversEveryViewerAndStep`). A step's actors are who its events name: each event's actor and every viewer its payload names, as a login (a collaborator, an invitee, a fork's owner) or as the owner of an `owner/name` (`step.actors`, pinned by `TestStepActorsAreWhoTheEventsName`). Card 055 assumed the owner sees all a change can show, but alice's private fork is invisible to the owner, and three mutants wrong only for alice there were killed at 20 to 69% of seeds until the actors were added (card 058). The sample is drawn through `internal/rng` from `-agreement.seed` (default 1); a failing run logs the seed and each step's viewers, and `go test -short -run TestAgreementUnderChange ./internal/github/agreement/shards/<name>/ -agreement.seed=N` replays it in the entity's shard. The base world is compared in full either way, since a declared difference that never fires is only stale over the whole matrix. `mise run verify` runs everything without `-short`.

**The updatedAt bump rules** (`bump_test.go`, card 013): `TestBumpRulesThroughTheAPIs` appends one event of every type in the organisation and pull request domains to the base world, in order, an hour apart, each a cause a consumer could see. Before and after each it reads, as the owner, the `updatedAt` of every watched subject over both APIs: some pull requests and all their children (labels, milestone, issue and review comments, reviews), the organisation, a repository and a user. The subjects the case names must read the event's time on every API that serves them (a label's and a review's only on GraphQL; REST's label and review objects have none), and every other watched timestamp must not move. The expectations are written from the docs, not from the bump tables, and the test fails if a table has an event type no case covers. An installation's `updated_at` is served by no implemented operation, so its rule is checked only in the projection.

**How much it catches, and costs** (card 057): `mise run mutants` runs the package once per deliberate bug over the exhaustive matrix (every variant and page size after every step) and scores which tier kills each; it fails if `check` misses one `verify` kills. `AGREEMENT_STATS=1` counts the requests by test, step and entity. See [agreement meters](mutation.md); a card that changes what this suite selects, samples or skips records `mise run mutants`'s table in its Outcome.

## Declared differences

A difference is declared once, on the entity (or in `globalDifferences`), with its reason, as a function that rewrites the two results into the common form. Whatever still differs fails.

Each difference applies only under the condition its reason gives, and checks it (card 061): the viewer's level and the repository's privacy for "below push", the viewer's role in the organisation, the token's scopes, whether the subject exists, and that the fields it hides are exactly the ones named. A condition is read from facts the comparison checks elsewhere (`conditions.go`): the viewer's access from REST's `GET /repos/{o}/{r}` (which the repository entity compares with `viewerPermission` and `isPrivate`), roles from the owner's member and invitation lists (compared by the members and pending members entities), existence from the cast's made-up names, scopes from `world.Scopes`. Never from the output being reconciled: `mergeSettingsBelowPush` used to fire whenever REST lacked the merge methods, so a REST bug that hid them from writers passed, and the membership differences hid a 403 turned 404 the same way (card 061's mutants). A difference that is a representation (REST `null` where GraphQL says `""`, a bot's `[bot]` suffix) is conditioned on the pair of values itself. In the base world, a declared difference that never applies fails too (it is stale), unless it is `optional` (it needs a change to show). The same goes for fields: a REST key no column maps and no `restOnly` glob names fails, and `coverage_test.go` fails if an operation in `operations.txt` or a field in `fields.txt` (for `Query`, `Organization`, `User` and `Repository`) is compared by no entity.

| Difference | Where |
| --- | --- |
| `User.email` is `""` over GraphQL, `null` over REST | `emailIsEmpty` |
| REST `GET /users/{u}` serves organisations; GraphQL `user()` doesn't | `restAccountsSpanOrgs` |
| Owner-only settings: GraphQL `FORBIDDEN` for everyone else, REST gives members `members_can_fork_private_repositories` | organization settings |
| REST serves private-repository counts to members only; REST counts all private repositories, GraphQL those the viewer can read | organization private repositories |
| REST 404 (below push on a private repository) is GraphQL `FORBIDDEN` for collaborators | `restHidesBelowPush` |
| REST `permissions` is absent for anonymous; null `viewerPermission` for the App's bot | `viewerPermissionDifferences` |
| REST shows the merge methods (`allow_merge_commit` and the others) only to a viewer with push; GraphQL to every reader | `mergeSettingsBelowPush` |
| REST 401 for anonymous where a non-member gets 403 or 404 | `globalDifferences` |
| The collaborator-permission endpoint answers for any account, with `READ` on a public repository; `collaborators(login:)` lists collaborators only | collaborator permission |
| REST 404 for "no membership" (and for a missing organisation) | member check, membership role, viewer's membership |
| REST `/user/memberships/orgs` lists `pending`; `viewer.organizations` doesn't | viewer's memberships |
| REST `full_name` order is by owner/name, GraphQL `NAME` by name | viewer repositories |
| REST refuses an App's bot every `/user` route | viewer's membership |

Everything REST-only (plan, URL templates, constants) is a named `restOnly` glob with a reason; see `columns.go`.

## Pull requests

Card 018 added the pull request entities with their GraphQL reads (`pr_entities.go`); card 019 gave each its REST read and `ops`, so `restPending` is gone and `checkGraphQLAlone` no longer runs for them. The entities: the pull request, a repository's pull requests (variants for every state, REST's default of open newest first, closed, created and updated in both directions, and a base branch), its labels, files, commits, issue comments, reviews, reactions, assignees and review requests, and (`pr_rest.go`) what REST reads by ID or across a repository: a review, a review comment and an issue comment by ID, each review's comments, a pull request's and a repository's review comments, a repository's issue comments, and the reactions on each comment. REST's comment lists have variants for every order and `since` (both a time and a date alone).

GraphQL has no root for a review or comment by database ID, nor for a repository's comments, so its side reads them nested (`reviews { comments }`, `pullRequests { comments }`, through `gqlNodes`) and puts them in REST's order; the REST side lists and then asks for **every ID the list names** (`restEach`), so each by-ID route is exercised on every row.

The pull request differences, each with its reason in the code:

| Difference | Declared as |
| --- | --- |
| REST `state` is `open`/`closed` with `merged`; GraphQL has `MERGED` | `mergedIsClosed` |
| REST `body` null where GraphQL has `""` | `bodyNullIsEmpty` |
| GraphQL `isCrossRepository` is REST's `head.repo` against `base.repo` | `crossRepository` |
| A REST list's `pull-request-simple` has no `merged`, `mergeable`, `merged_by` or counts | `listWithoutCounts` |
| A bot's login is `slug[bot]` on REST and `slug` on GraphQL | `botLogin` |

Value mappings that aren't differences are `restMap`s on the columns: `mergeable`, file status, reaction content, lock reason. A review request's column is its `type`, because a column's path can't hold GraphQL's inline fragment. `PullRequest.reactionGroups` is in `gqlUnmatched`: REST's counterpart is the rollup of `GET /issues/{n}`, which isn't served yet; the comments' rollups are compared, as `rollupCols`, with GraphQL's `reactions(content:)` counts.

## Adding a domain

Each domain is a small change:

1. **Columns** (`columns.go` is the model): one `column{name, rest, gql}` per field, with `restMap` or `gqlMap` where the representations differ (`level` turns REST's `permissions` into a GraphQL enum). The columns are also the GraphQL selection.
2. **Entities**: a function returning `entity{...}` with `ops` (REST operation IDs), `nodeType`, `subjects` (from the log's `cast`: add the new subjects, such as PR numbers, to `readCast`), `rest` and `graphql` (use `restOne`, `restMany`, `gqlOne`, `gqlMany`, which also follow every page), `variants` for orderings and filters, and `differences`.
3. **Register** them in `allEntities` (`registry.go`), and give each a shard in `shards.go` (`TestEveryEntityIsInOneShard` lists the ones in none).
4. **Run**. The coverage tests list every operation or field not yet compared; the base-world test lists every unexplained difference. Declare a difference only after checking `domain.md` (and, read-only, real GitHub) says it is real.
5. For **changes**, add a step to `TestAgreementUnderChange`: the events as JSONL, and what must now be visible.

## What it found

- **REST `Link` headers named URLs the twin didn't serve.** The twin wrote GitHub's `/organizations/{id}/...`, `/repositories/{id}/...` and `/user/{id}/repos` (observed) and then answered them 404, so a consumer following `rel="next"` verbatim, as octokit does, stopped at page 1. They are now aliases of the named routes, resolved for the viewer (`internal/github/rest/alias.go`, `TestLinkTargetsAnswer`).
- Disagreements that turned out to be real GitHub behaviour are the declared differences above.

## What it can't find

Agreement is a metamorphic test: it finds where the two APIs disagree, so it can't find a bug both share. Both render the same projection reads, so a wrong `forks_count` query, or a private fork read as public, makes REST and GraphQL wrong the same way, and every comparison passes (card 061's `proj-fork-count-public` and `proj-shared-private-fork` mutants: no agreement run, not even every viewer, variant and page size after every step, catches them). The oracle for shared code is elsewhere: the [fidelity replay](fidelity.md) against real GitHub's recordings, and projection and world tests written from the docs and captures, not the code (`orgproj`'s `TestForksAreCountedAndKeepTheirSourcesVisibility` for those two). A rule both APIs read from the projection needs one of those, not another agreement entity.

## Not compared yet

- `GET /installation/repositories` for users (403 for every user token: matrix tests), and `user(login).organizations` (REST has no operation for it: `GET /users/{u}/orgs` isn't served yet).
- Bots as accounts (no REST route serves them), `hasTwoFactorEnabled` (not served), `permissionSources` (REST has nothing like it), repository invitations (GraphQL serves none), and `GET .../collaborators/{user}` (a status with no body; `restUnmatched` gives the reasons).
- ETags and error bodies (each API's tests cover them; the shapes differ by design). Rate limits only as `TestRateLimitAgrees`: GraphQL's `rateLimit` against `GET /rate_limit`. The harness raises every budget (`ratelimit.Raised`), since it reads far more than an hour allows, and nests pages of 100 then 40 to stay under GraphQL's node limit.
- Against real GitHub: that is the fidelity work.
