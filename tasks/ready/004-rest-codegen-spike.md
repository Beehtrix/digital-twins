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

- [ ] Decision recorded with the evidence.
- [ ] Generation is reproducible from a devbox script or `go generate`.
- [ ] The skeleton compiles, generated code is excluded from linting, and `devbox run check` passes.
