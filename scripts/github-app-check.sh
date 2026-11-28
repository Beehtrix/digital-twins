#!/usr/bin/env bash
# Check the test org's GitHub App end to end, printing only public details.
#
#   scripts/github-app-check.sh
#
# 1. Signs a short-lived App JWT with the private key from 1Password.
# 2. Shows the App (GET /app) and its installations with their permissions.
# 3. Mints an installation token, lists the repos it can see and the
#    rate-limit headers, then revokes the token.
#
# Neither the JWT nor the token is printed or put on a command line: each goes
# to curl on stdin as a config line. See docs/test-org.md.
set -euo pipefail

APP_ID=${APP_ID:-5965400}
INSTALLATION_ID=${INSTALLATION_ID:-186796857}
KEY_REF=${KEY_REF:-op://ghtwin/ghtwin-app-reader/private-key.pem}

b64url() { openssl base64 -A | tr '+/' '-_' | tr -d '='; }

# App JWTs need "Authorization: Bearer"; passing one as GH_TOKEN to gh fails.
now=$(date +%s)
header=$(printf '{"alg":"RS256","typ":"JWT"}' | b64url)
payload=$(printf '{"iat":%d,"exp":%d,"iss":"%s"}' $((now - 60)) $((now + 300)) "$APP_ID" | b64url)
signature=$(printf '%s.%s' "$header" "$payload" |
  openssl dgst -sha256 -sign <(op read "$KEY_REF") -binary | b64url)
jwt="$header.$payload.$signature"

call() { # call <scheme> <secret> <method> <path> [curl args...]
  local scheme=$1 secret=$2 method=$3 path=$4
  shift 4
  printf 'header = "Authorization: %s %s"\n' "$scheme" "$secret" |
    curl -sS -K - -X "$method" -H 'Accept: application/vnd.github+json' "$@" "https://api.github.com$path"
}

echo "== App"
call Bearer "$jwt" GET /app | jq '{id, slug, client_id, owner: .owner.login, permission_count: (.permissions | length), events}'

echo "== Installations"
call Bearer "$jwt" GET /app/installations | jq '[.[] | {id, account: .account.login, repository_selection, permission_count: (.permissions | length), non_read: (.permissions | with_entries(select(.value != "read")))}]'

echo "== Installation token"
resp=$(call Bearer "$jwt" POST "/app/installations/$INSTALLATION_ID/access_tokens")
token=$(jq -r .token <<<"$resp")
jq '{expires_at, repository_selection, permission_count: (.permissions | length)}' <<<"$resp"
call token "$token" GET /installation/repositories | jq '{total_count, repos: [.repositories[] | {name, private}]}'
call token "$token" GET /rate_limit -D - -o /dev/null | grep -iE '^x-ratelimit-(limit|resource)|^x-accepted-github-permissions'
call token "$token" DELETE /installation/token -o /dev/null -w 'token revoked: %{http_code}\n'
