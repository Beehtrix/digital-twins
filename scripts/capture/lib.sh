# Raw capture library: call real GitHub as a test-org persona and save each
# exchange, unnormalised, as one JSON file. Sourced by the scenario scripts
# next to it. See docs/raw-captures.md.
#
#   . scripts/capture/lib.sh
#   capture_start <scenario>             # output dir: captures/<scenario>/
#   rest <persona> <method> <path> [json-body]   # method may be HEAD
#   gql <persona> <query> [variables-json]   # OPNAME=... sends operationName
#   rest_bg <persona> <method> <path> [json-body]  # in parallel; then `wait`
#   last [jq args...] <filter>           # read the last response body with jq
#   expect <status>...                   # fail unless the last status is one of these
#   note <text>                          # a step marker, saved in order
#
# Call rest and gql directly, not in $(...): they keep state (the sequence
# number, cached tokens) that a subshell would lose. Read results with last.
#
# Persona tokens come from gh (GH_CONFIG_DIR=~/.config/gh-ghtwin/<persona>);
# `anon` sends no token and `invalid` a well-formed token GitHub won't know.
# Prefix a call with API_VERSION=... to send another REST API version, or
# API_VERSION= to send none, and with HEADER="Name: value" to send one more
# request header (a conditional request's If-None-Match, say), and with
# ACCEPT=... to send another Accept than application/vnd.github+json (a
# media type, application/vnd.github.v3.diff say).
#
# Tokens reach curl on stdin, never on a command line, and the saved request
# names the persona instead of the token.
set -euo pipefail

_CAPTURE_LIB=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
CAPTURE_ROOT=${CAPTURE_ROOT:-$_CAPTURE_LIB/../../captures}
API=https://api.github.com
API_VERSION=${API_VERSION-2022-11-28}
USER_AGENT=ghtwin-capture
declare -A _TOKENS=()

capture_start() { # <scenario>
  CAPTURE_DIR="$CAPTURE_ROOT/$1"
  [ ! -e "$CAPTURE_DIR" ] || {
    echo "already captured: $CAPTURE_DIR (move it away to re-run)" >&2
    exit 1
  }
  mkdir -p "$CAPTURE_DIR"
  CAPTURE_SEQ=0
  CAPTURE_TMP=$(mktemp -d)
  trap 'rm -rf "$CAPTURE_TMP"' EXIT
}

_load_token() { # <persona>
  if [ -z "${_TOKENS[$1]:-}" ]; then
    _TOKENS[$1]=$(GH_CONFIG_DIR="$HOME/.config/gh-ghtwin/$1" gh auth token)
  fi
}

last() { # [jq args...] <filter>
  jq "$@" "$CAPTURE_LAST"
}

_next() { # <label>: sets CAPTURE_FILE to the next numbered file
  CAPTURE_SEQ=$((CAPTURE_SEQ + 1))
  CAPTURE_FILE=$(printf '%s/%03d-%s.json' "$CAPTURE_DIR" "$CAPTURE_SEQ" "$(printf '%s' "$1" | tr -c 'a-zA-Z0-9\n' '-' | tr -s '-' | sed 's/^-//; s/-$//' | cut -c1-60)")
}

note() { # <text>
  _next "note-$1"
  jq -n --arg text "$1" --arg at "$(date -u +%FT%TZ)" '{kind: "note", text: $text, captured_at: $at}' >"$CAPTURE_FILE"
}

# _send <persona> <method> <url> <label> [body]: one exchange, saved.
_send() {
  _next "$4"
  _exchange "$CAPTURE_FILE" "$@"
  CAPTURE_LAST="$CAPTURE_TMP/$(basename "$CAPTURE_FILE").body"
  CAPTURE_STATUS=$(jq .response.status "$CAPTURE_FILE")
}

# _exchange <file> <persona> <method> <url> <label> [body]: send one request
# and save it to <file>, using temp files named after it, so exchanges can run
# in parallel (rest_bg). Tokens must already be loaded.
_exchange() {
  local file=$1 persona=$2 method=$3 url=$4 body=${6:-}
  local t
  t="$CAPTURE_TMP/$(basename "$file")"
  local hdr="$t.headers" out="$t.body" req="$t.request"
  local at
  at=$(date -u +%FT%TZ)
  : >"$out" # a 304 has no body, and curl writes no file for it
  local accept=${ACCEPT:-application/vnd.github+json}
  local args=(-sS -K - -D "$hdr" -o "$out"
    -H "Accept: $accept"
    -H "User-Agent: $USER_AGENT")
  # curl -X HEAD would wait for a body that never comes; -I doesn't.
  if [ "$method" = HEAD ]; then args+=(-I); else args+=(-X "$method"); fi
  [ -z "$API_VERSION" ] || args+=(-H "X-GitHub-Api-Version: $API_VERSION")
  [ -z "${HEADER:-}" ] || args+=(-H "$HEADER")
  if [ -n "$body" ]; then
    printf '%s' "$body" >"$req"
    args+=(-H "Content-Type: application/json" --data-binary "@$req")
  else
    : >"$req"
  fi
  {
    case $persona in
    anon) ;;
    invalid) printf 'header = "Authorization: Bearer %s"\n' "ghp_000000000000000000000000000000000000" ;;
    *) printf 'header = "Authorization: Bearer %s"\n' "${_TOKENS[$persona]}" ;;
    esac
  } | curl "${args[@]}" "$url"
  [ "$method" != HEAD ] || : >"$out" # -I writes the headers there too
  # Headers: the last response block (curl -D keeps 1xx blocks too), as
  # ordered [name, value] pairs, names lowercased, values as sent.
  jq -n \
    --arg persona "$persona" --arg method "$method" --arg url "$url" \
    --arg version "$API_VERSION" --arg ua "$USER_AGENT" --arg at "$at" --arg extra "${HEADER:-}" --arg accept "$accept" \
    --rawfile reqbody "$req" --rawfile resbody "$out" --rawfile rawhdr "$hdr" '
    def parse: . as $s | try fromjson catch $s;
    ($rawhdr | gsub("\r"; "") | split("\n\n") | map(select(length > 0)) | last | split("\n")) as $lines
    | {
        kind: "exchange",
        captured_at: $at,
        persona: $persona,
        request: {
          method: $method, url: $url,
          headers: ([["accept", $accept], ["user-agent", $ua]]
                    + (if $version == "" then [] else [["x-github-api-version", $version]] end)
                    + (if $extra == "" then [] else [$extra | capture("^(?<n>[^:]+):[ ]?(?<v>.*)$") | [(.n | ascii_downcase), .v]] end)
                    + (if $persona == "anon" then []
                       elif $persona == "invalid" then [["authorization", "Bearer <an invalid token>"]]
                       else [["authorization", "Bearer <\($persona) token>"]] end)
                    + (if $reqbody == "" then [] else [["content-type", "application/json"]] end)),
          body: (if $reqbody == "" then null else ($reqbody | parse) end)
        },
        response: {
          status: ($lines[0] | split(" ")[1] | tonumber),
          headers: ($lines[1:] | map(select(length > 0) | capture("^(?<n>[^:]+):[ ]?(?<v>.*)$") | [(.n | ascii_downcase), .v])),
          body: (if $resbody == "" then null else ($resbody | parse) end)
        }
      }' | jq -f "$_CAPTURE_LIB/redact.jq" >"$file"
}

expect() { # <status>...
  local s
  for s in "$@"; do [ "$CAPTURE_STATUS" = "$s" ] && return 0; done
  echo "unexpected status $CAPTURE_STATUS (wanted $*) in $CAPTURE_FILE:" >&2
  last -c . >&2
  exit 1
}

_load() { # <persona>
  case $1 in anon | invalid) ;; *) _load_token "$1" ;; esac
}

rest() { # <persona> <method> <path> [json-body]
  _load "$1"
  _send "$1" "$2" "$API$3" "$1-$2-$3" "${4:-}"
}

# rest_bg: as rest, but in the background, so several requests land in the
# same second. Call `wait` after the batch; last and expect don't apply.
rest_bg() { # <persona> <method> <path> [json-body]
  _load "$1"
  _next "$1-$2-$3"
  _exchange "$CAPTURE_FILE" "$1" "$2" "$API$3" "" "${4:-}" &
}

gql() { # <persona> <query> [variables-json]
  local q=$2 vars=${3:-'{}'} label
  label="$1-graphql-$(printf '%s' "$q" | sed -nE 's/^[[:space:]]*(query|mutation)[[:space:]]+([A-Za-z0-9_]*).*/\2/p' | head -n1)"
  _load "$1"
  _send "$1" POST "$API/graphql" "$label" "$(jq -nc --arg q "$q" --argjson v "$vars" --arg op "${OPNAME:-}" '{query: $q, variables: $v} + (if $op == "" then {} else {operationName: $op} end)')"
}
