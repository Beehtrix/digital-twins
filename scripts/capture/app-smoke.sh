#!/usr/bin/env bash
# Capture: acting as the Apps (card 048). Reads only. The reader App's
# installation lists its repositories and reads one repository, a pull
# request and the rate limit; the App's own JWT reads GET /app and its
# installations; the writer App does the same once ghtwin-app-writer exists
# (WRITER=1); APPS=0 skips the Apps. Then each persona and each App read the same repository in
# both REST API versions, to check API_VERSION=2026-03-10 end to end.
#
# Needs `op` unless APPS=0 (1Password) for the App keys. See docs/raw-captures.md.
set -euo pipefail
here=$(dirname "$0")
. "$here/lib.sh"

RUN=$(date -u +%Y%m%dT%H%M%SZ)
capture_start "$RUN-app-smoke"

actors=()
[ "${APPS:-1}" = 0 ] || actors+=(reader-app)
[ -z "${WRITER:-}" ] || actors+=(writer-app)

for a in "${actors[@]}"; do
  note "$a: the installation's repositories, a repository, a pull request, the rate limit"
  rest "$a" GET /installation/repositories
  expect 200
  rest "$a" GET /repos/ghtwin-lab/sandbox-a
  expect 200
  rest "$a" GET /repos/ghtwin-lab/sandbox-a/pulls/1
  expect 200
  rest "$a" GET /rate_limit
  expect 200
  note "$a-jwt: the App itself (an App JWT)"
  rest "$a-jwt" GET /app
  expect 200
  rest "$a-jwt" GET /app/installations
  expect 200
  rest "$a" GET /app
  expect 401 403
done

for v in 2022-11-28 2026-03-10; do
  for p in anon alpha admin charlie "${actors[@]}"; do
    note "$p reads the repository as API version $v"
    API_VERSION=$v rest "$p" GET /repos/ghtwin-lab/sandbox-a
    expect 200
  done
done

echo "captured into $CAPTURE_DIR"
