# 012: API agreement tests

Depends on: 010, 011

## Goal

Metamorphic tests that GraphQL and REST agree about the same world.

## Context

Both APIs render one projection, so they must agree: the same orgs, repos, members and permissions (and later PRs, comments, reviews and reactions), with the same IDs, timestamps and counts, in compatible orders, for every viewer. This catches rendering bugs without needing real GitHub.

## In scope

- For the base world (and later stories), fetch every entity both ways, as each kind of viewer, and compare after mapping the representations, using the differences listed in domain.md. Make adding a domain's entities a small change, because cards 018 and 019 add pull requests.
- Agreement under change: append events, and check both APIs see the change at the same clock time.

## Out of scope

- Comparing against real GitHub (backlog: fidelity).

## Done when

- [ ] Every entity in domain.md is compared, or the Outcome lists what's deferred.
- [ ] `mise run check` passes.

## Outcome

Built, all described in [docs/api-agreement.md](../../docs/api-agreement.md) (linked from AGENTS.md):

- **`internal/github/agreement`** (tests only): the real HTTP server, in-process, asked over REST and GraphQL as every viewer in `world.Viewers()` (anonymous REST is compared with a non-member over GraphQL, which refuses anonymous callers; `TestAnonymousGraphQLIsRefused` pins that). Each representation is mapped onto facts by `column{name, rest, gql}` (which is also the GraphQL selection), and compared for the same outcome (404 with `NOT_FOUND`, 403 with `FORBIDDEN`), the same rows, in order, at page sizes 100 and 1 (so every list crosses Link headers and cursors), and `totalCount` against the rows.
- **18 entities** cover every operation in `operations.txt` and every served field of `Query`, `Organization`, `User` and `Repository`: user, viewer, organization (profile, owner-only settings, private count), viewer's membership, repository, organization / user / viewer repositories under each shared ordering and filter, members (and role filters), public members, member check, membership role, pending members, collaborators (all, direct, outside), outside collaborators, collaborator permission, viewer's organisations and memberships, installation repositories. Also both REST versions, node IDs (`node_id` is a GraphQL ID; hidden things stay hidden), and `repositoryOwner`.
- **Declared differences** are functions with a reason, listed in the doc. An undeclared difference fails; a declared one that never applies in the base world fails (stale); a REST key nobody mapped fails; `coverage_test.go` fails on any served operation or field no entity compares.
- **Agreement under change**: events appended through `POST /_twin/events` and the clock moved through `POST /_twin/clock` (repository created, made private, forked, archived; a grant; base permission to none; a member joining; a profile change), the whole comparison re-run after each, and the change asserted visible in both; future-dated events appear in both at the same clock second.
- **Adding a domain** (cards 018, 019): columns, an entity function, register it in `allEntities`, add subjects to `readCast`, add a step to the change test. Steps are in the doc.

**Disagreements found and fixed**

1. REST `Link` headers named `/organizations/{id}/...`, `/repositories/{id}/...` and `/user/{id}/repos` (GitHub's form, observed in card 011) but the twin answered those 404, so a consumer following `rel="next"` verbatim, as octokit does, stopped after page 1. They are now served as aliases of the named routes, resolved for the viewer (`internal/github/rest/alias.go`), with `TestLinkTargetsAnswer`. docs/rest-organisation.md notes it.

Everything else the tests found was real GitHub behaviour already recorded (the observed 404 versus `FORBIDDEN` on collaborators, `email`, the org settings tiers, pending memberships and so on), now declared once each. The two I want a reviewer to doubt: REST `total_private_repos` is org-wide while GraphQL counts what the viewer can read (believed from the docs; compared only where equal), and REST's collaborator-permission endpoint returns `READ` for any account on a public repository while GraphQL lists collaborators only.

**Deferred** (doc, "Not compared yet", and `tasks/backlog/agreement-mutation-check.md`): `user(login).organizations` (REST has no operation yet), bots as accounts, `permissionSources`, `hasTwoFactorEnabled`, rate-limit and error-body shapes, and a mutation check proving each column would catch a bug. Bot is left out of the GraphQL coverage check.

Notes for later cards: pull-request entities follow the doc's steps; `TestAgreementUnderChange` takes about 20 seconds (nine full comparisons), so keep new steps few. The anonymous stand-in is `erin`, so a step must not grant her access. No card needs correcting.
