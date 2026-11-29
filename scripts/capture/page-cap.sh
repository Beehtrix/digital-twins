#!/usr/bin/env bash
# Capture: the REST page-size cap, which reads.sh couldn't see (its listings
# have five rows, so per_page=101 and the default of 30 looked the same). Reads
# a public listing of more than 200 rows outside the test org (cli/cli's tags,
# small objects) at per_page 100, 101 and 1000: the row count and the Link
# header's last page show the size GitHub used. Changes nothing on GitHub.
# See docs/raw-captures.md.
set -euo pipefail
here=$(dirname "$0")
. "$here/lib.sh"

RUN=$(date -u +%Y%m%dT%H%M%SZ)
capture_start "$RUN-page-cap"

note "per_page at and over the cap, on a listing of more than 200 rows"
for q in "per_page=100" "per_page=101" "per_page=1000" "per_page=101&page=2"; do
  rest alpha GET "/repos/cli/cli/tags?$q"
  expect 200
done
gql alpha 'query First100 { repository(owner: "cli", name: "cli") { refs(refPrefix: "refs/tags/", first: 100) { totalCount pageInfo { hasNextPage } } } }'
echo "captured into $CAPTURE_DIR"
