#!/usr/bin/env bash
# Capture: the REST API root, GET / (meta/root, card 040). gh auth status
# reads X-OAuth-Scopes off it; other consumers call it as a cheap auth check.
# Anonymously, as a member (alpha), the owner (admin) and a non-member
# (charlie), and with a bad token: status, every header (the scopes, the
# accepted scopes, the rate-limit resource and what it costs) and the body,
# with /rate_limit around a call to see the cost. Then the 2026-03-10 body,
# a conditional request with the ETag, and HEAD.
#
# Reads only. See docs/raw-captures.md.
set -euo pipefail
here=$(dirname "$0")
. "$here/lib.sh"

RUN=$(date -u +%Y%m%dT%H%M%SZ)
capture_start "$RUN-root"

for p in anon alpha admin charlie; do
  note "root: as $p"
  rest "$p" GET /rate_limit
  expect 200
  rest "$p" GET /
  expect 200
  ETAG=$(jq -r '.response.headers[] | select(.[0] == "etag") | .[1]' "$CAPTURE_FILE")
  rest "$p" GET /rate_limit
  expect 200
  API_VERSION=2026-03-10 rest "$p" GET /
  expect 200
  HEADER="If-None-Match: $ETAG" rest "$p" GET /
  expect 200 304
  rest "$p" HEAD /
done

note "root: a bad token"
rest invalid GET /
expect 401
rest invalid HEAD /

echo "captured into $CAPTURE_DIR"
