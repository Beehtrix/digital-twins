#!/usr/bin/env bash
# Fetch or refresh GitHub's published specs, reproducibly.
#
#   refresh.sh          fetch the pinned REST description and verify both specs
#   refresh.sh update   move the pins to the latest published versions (review the diff)
#
# Public, unauthenticated downloads only. No tokens.
set -euo pipefail
cd "$(dirname "$0")"
. ./pins.env

REST_PATH=descriptions/api.github.com/api.github.com.json
REST_FILE=api.github.com.json
GRAPHQL_FILE=schema.docs.graphql
GRAPHQL_URL=https://docs.github.com/public/fpt/schema.docs.graphql

sha() { shasum -a 256 "$1" | cut -d' ' -f1; }

rest_url() { echo "https://raw.githubusercontent.com/github/rest-api-description/$1/$REST_PATH"; }

check() { # file expected
  [ "$(sha "$1")" = "$2" ] || {
    echo "checksum mismatch: $1" >&2
    exit 1
  }
}

case "${1:-fetch}" in
fetch)
  if [ ! -f "$REST_FILE" ] || [ "$(sha "$REST_FILE")" != "$REST_SHA256" ]; then
    curl -fsSL -o "$REST_FILE.tmp" "$(rest_url "$REST_COMMIT")"
    mv "$REST_FILE.tmp" "$REST_FILE"
  fi
  check "$REST_FILE" "$REST_SHA256"
  check "$GRAPHQL_FILE" "$GRAPHQL_SHA256"
  echo "ok: REST at $REST_COMMIT, GraphQL schema verified"
  ;;
update)
  commit=$(curl -fsSL "https://api.github.com/repos/github/rest-api-description/commits?per_page=1" |
    sed -n 's/^    "sha": "\([0-9a-f]\{40\}\)".*/\1/p' | head -n1)
  [ -n "$commit" ] || {
    echo "could not read the latest commit" >&2
    exit 1
  }
  curl -fsSL -o "$REST_FILE.tmp" "$(rest_url "$commit")"
  mv "$REST_FILE.tmp" "$REST_FILE"
  curl -fsSL -o "$GRAPHQL_FILE.tmp" "$GRAPHQL_URL"
  mv "$GRAPHQL_FILE.tmp" "$GRAPHQL_FILE"
  today=$(date -u +%F)
  sed -i.bak \
    -e "s/^REST_COMMIT=.*/REST_COMMIT=$commit/" \
    -e "s/^REST_SHA256=.*/REST_SHA256=$(sha "$REST_FILE")/" \
    -e "s/^GRAPHQL_SHA256=.*/GRAPHQL_SHA256=$(sha "$GRAPHQL_FILE")/" \
    -e "s/^# Pinned [0-9-]*\./# Pinned $today./" pins.env
  rm -f pins.env.bak
  echo "updated pins.env: REST at $commit"
  ;;
*)
  echo "usage: $0 [fetch|update]" >&2
  exit 2
  ;;
esac
