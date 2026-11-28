# 004: REST codegen spike

Depends on: 001, 002

## Goal

Decide how the twin's REST API is generated from GitHub's OpenAPI description, and land a skeleton where every operation returns "not implemented".

## Context

The plan is `ogen`, which generates types, routing and validation from OpenAPI. The risk: GitHub's description is very large and uses OpenAPI features generators often handle badly, so ogen may fail on it or produce something unmanageable. Options include generating only the operations for the domain in [domain.md](../../docs/domain.md) (ogen has operation filtering), another generator (e.g. `oapi-codegen`), or hand-written routing with generated types. Compare GitHub's descriptions too (e.g. `api.github.com` vs `-next`, and 3.0 vs 3.1).

## In scope

- Try ogen on the full description and on a filtered one; try at least one alternative if ogen struggles.
- Decide, and record the decision and the evidence in `docs/` (e.g. `rest-codegen.md`), including how regeneration works.
- A skeleton REST handler where every operation returns GitHub's error shape with a "not implemented" message and a status code you choose and record (likely 501).
- A test that calls one endpoint and gets the "not implemented" response.

## Out of scope

- Real handlers, pagination and headers, and the server binary (card 008).

## Done when

- [x] Decision recorded with the evidence.
- [x] Generation is reproducible from a mise task or `go generate`.
- [x] The skeleton compiles, generated code is excluded from linting, and `mise run check` passes.

## Outcome

- **Decision** ([REST codegen](../../docs/rest-codegen.md), with the numbers):
  - ogen generates a typed server only for the operations in `internal/github/rest/operations.txt`. Today that's the 20 organisation-domain GETs.
  - A generated route table of all 1,281 operations in GitHub's REST API answers every other operation with 501 "not implemented". Paths GitHub doesn't have get GitHub's 404.
  - Everything generated is committed (53k lines), so a clone builds without fetching specs.
- **Why not generate everything:**
  - The whole description doesn't generate as published. It needs 38 preparation fixes.
  - Even then, ogen skips 101 operations.
  - The output would be 1.27M lines (36 MB), with a 29 s cold build.
  - The human preferred generating everything; this gives the same "every operation answers not implemented" at a fraction of the cost, and they agreed.
- **Generator** (`internal/github/rest/gen`):
  - Trims the 2022-11-28 description to the listed operations and the components they reach, keeping GitHub's key order and dropping example maps.
  - Loosens query parameters to plain strings, because GitHub ignores malformed query values (observed).
  - Fails if the two versions' operation sets ever differ.
  - Regenerate with `mise run gen`, which `mise run verify` now runs first. Output is byte-stable.
- **REST API versions:**
  - Both versioned descriptions are pinned in `specs/github/` (`pins.env`, `refresh.sh`). The description without a version matches neither, so it's no longer used.
  - The handler selects the version from `X-GitHub-Api-Version` using the simulated clock: default 2022-11-28, and 400 with GitHub's observed body for unknown versions. A version is retired (410) 24 months after its successor is released, so 2022-11-28 returns 410 from 2028-03-10. A version isn't known before its release date.
  - Recorded in "REST API versions" in [domain.md](../../docs/domain.md), with the new **observed** label ("How to read this").
- **Observed against real GitHub on 2026-11-29**, recorded in domain.md and copied by the twin:
  - the route is resolved before the version;
  - a method a path doesn't have is a 404;
  - `X-GitHub-Api-Version-Selected` appears on every response from a known route except the version errors;
  - GitHub's 404 body;
  - the version 400 body;
  - unauthenticated responses are cached per URL regardless of version (not modelled; see the new backlog idea);
  - JSON is pretty-printed only for curl's user agent.
- **"Not implemented" is 501** `{"message": "not implemented", "documentation_url", "operation", "status": "501"}`, from the route table and ogen's unimplemented handler alike. domain.md's decisions 1 (unmodelled fields are left out, never zero-filled) and 2 are closed.
- **Lint and formatting:** `goconst` is off for tests (they spell out GitHub's literal values), and the generated `openapi.json` is excluded from oxfmt.
- **Not done:** oapi-codegen wasn't compared. ogen worked, and the sandbox refused an unpinned `go run …@latest`.
- **For later cards:**
  - Card 011 should add field trimming to `gen`: mark each implemented endpoint's non-core fields optional, so they're left out rather than zero-filled.
  - Card 011 also decides how the 2026-03-10 removals are served without duplicate handlers. The likely route is marking those fields optional and setting them only for 2022-11-28.
  - Handlers will need the selected version and the operation. The handler puts the operation in the request context; the version still has to be added there.
  - Card 008 passes the simulated clock to `rest.New`, which takes a one-method `Clock` interface for now.
  - Card 019 adds the pull request operations to `operations.txt`. Pull requests have integer path parameters, so a malformed one (e.g. `/pulls/abc`) currently becomes a 500 from ogen's decoder. GitHub probably answers 404; record it and map it.
- **New backlog idea:** `rest-version-cache-toggle.md`.
