#!/usr/bin/env bash
# smoke.sh — smoke checks against one running stack, through its edge
#
# Usage (scripts/e2e-stack.sh sets every variable below):
#   scripts/e2e-stack.sh scripts/smoke.sh          # make e2e
#
# What it does:
#   1. Reaches E2E_BASE_URL (https://<host>:<port>) on 127.0.0.1, trusting any certificate.
#   2. Checks health, a new run, its first question, a correct answer, a null answer that ends the run by timeout, the result's share id,
#      the share's name and score, the player cookie through /api/me, the leaderboard, the SPA route of the share link,
#      a crawler's preview page and image on that link, the CSP header, the web app manifest's type, the service
#      worker's type and caching and every asset it precaches, then the migration version of the stack's database
#      (Compose `postgres` service), and last that a spoofed X-Forwarded-For cannot escape the leaderboard's rate limit.
#   3. Prints `ok <check>` per passed check; the first failure exits 1.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$SCRIPT_DIR/.."

: "${E2E_BASE_URL:?E2E_BASE_URL is not set; run through scripts/e2e-stack.sh}"
: "${POSTGRES_USER:?POSTGRES_USER is not set}"
: "${POSTGRES_DB:?POSTGRES_DB is not set}"

AUTHORITY="${E2E_BASE_URL#https://}"
HOST="${AUTHORITY%%:*}"
PORT="${AUTHORITY##*:}"
[[ "$AUTHORITY" == "$HOST:$PORT" && "$PORT" =~ ^[0-9]+$ ]] \
  || { echo "E2E_BASE_URL must be https://<host>:<port> (got '$E2E_BASE_URL')" >&2; exit 1; }

ok()   { echo "ok $1"; }
fail() { echo "FAIL $1: $2" >&2; exit 1; }

# -k: the stack's certificate comes from Caddy's local CA. The stack is on loopback, so no proxy applies.
EDGE=(-sS -k --noproxy '*' --resolve "$HOST:$PORT:127.0.0.1")
req() { curl -f "${EDGE[@]}" "$@"; }

# The player cookie jar of the smoke run's browser.
JAR="$(mktemp)"
trap 'rm -f "$JAR" "$JAR.png"' EXIT

# expect CHECK JSON FILTER — the jq filter must hold on the body.
expect() { jq -e "$3" >/dev/null <<<"$2" || fail "$1" "$2"; }

body="$(req "$E2E_BASE_URL/api/health")" || fail health "request failed"
expect health "$body" '. == {"status": "ok"}'
ok health

out="$(req -c "$JAR" -w '\n%{http_code}' -X POST -H 'Content-Type: application/json' -H "Origin: $E2E_BASE_URL" \
  --data '{"name":"smoke"}' "$E2E_BASE_URL/api/runs")" || fail run "request failed"
body="$(sed '$d' <<<"$out")"
[[ "$(tail -n1 <<<"$out")" == 201 ]] || fail run "status $(tail -n1 <<<"$out"), body $body"
expect run "$body" 'keys == ["runId"] and (.runId | type == "string")'
RUN_ID="$(jq -r .runId <<<"$body")"
ok run

body="$(req "$E2E_BASE_URL/api/runs/$RUN_ID")" || fail question "request failed"
expect question "$body" '.status == "playing" and .question.position == 0'
ok question

# Only a finished run with a score above 0 has a share, so the smoke run answers one question correctly;
# the stack's database names the correct option. An answer under 300 ms after the question counts as wrong.
correct="$(docker compose exec -T postgres psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -tAc \
  "SELECT correct_index FROM run_questions WHERE run_id = '$RUN_ID' AND position = 0")" || fail answer "query failed"
[[ "$correct" =~ ^[0-3]$ ]] || fail answer "correct_index is '$correct'"
sleep 0.5
req -o /dev/null -X POST -H 'Content-Type: application/json' -H "Origin: $E2E_BASE_URL" \
  --data "{\"position\":0,\"option\":$correct}" "$E2E_BASE_URL/api/runs/$RUN_ID/answers" || fail answer "request failed"
body="$(req "$E2E_BASE_URL/api/runs/$RUN_ID")" || fail answer "request failed"
expect answer "$body" '.status == "playing" and .question.position == 1'
ok answer

body="$(req -X POST -H 'Content-Type: application/json' -H "Origin: $E2E_BASE_URL" \
  --data '{"position":1,"option":null}' "$E2E_BASE_URL/api/runs/$RUN_ID/answers")" || fail timeout "request failed"
expect timeout "$body" '.finished'
ok timeout

body="$(req "$E2E_BASE_URL/api/runs/$RUN_ID")" || fail result "request failed"
expect result "$body" '.status == "finished" and (.result.shareId | type == "string")'
SHARE_ID="$(jq -r .result.shareId <<<"$body")"
ok result

body="$(req "$E2E_BASE_URL/api/shares/$SHARE_ID")" || fail share "request failed"
expect share "$body" '. == {"name": "smoke", "score": 1}'
ok share

body="$(req -b "$JAR" "$E2E_BASE_URL/api/me")" || fail me "request failed"
expect me "$body" '.lastName == "smoke"'
ok me

body="$(req "$E2E_BASE_URL/api/leaderboard")" || fail leaderboard "request failed"
expect leaderboard "$body" '.top | type == "array"'
ok leaderboard

body="$(req "$E2E_BASE_URL/s/$SHARE_ID")" || fail spa "request failed"
grep -q '<div id="root">' <<<"$body" || fail spa "no <div id=\"root\">"
grep -q 'og:image' <<<"$body" || fail spa "no og:image"
ok spa

# A link-preview crawler on the same link gets the backend's preview page instead, and its image.
body="$(req -A 'WhatsApp/2.24.1 A' "$E2E_BASE_URL/s/$SHARE_ID")" || fail preview "request failed"
grep -q '<meta property="og:title" content="smoke [^"]*"' <<<"$body" || fail preview "no og:title naming smoke"
image="$(grep -oE '<meta property="og:image" content="[^"]+"' <<<"$body" | sed -E 's/.*content="([^"]+)"/\1/; s/&amp;/\&/g')"
[[ "$image" == "$E2E_BASE_URL/api/shares/$SHARE_ID/preview.png?"* ]] || fail preview "og:image is '$image'"
headers="$(req -o "$JAR.png" -D - "$image")" || fail preview "image request failed"
grep -qi '^content-type: image/png' <<<"$headers" || fail preview "no Content-Type image/png"
size="$(wc -c <"$JAR.png")"
(( size > 0 && size < 300000 )) || fail preview "image has $size bytes, want under 300000"
ok preview

headers="$(req -o /dev/null -D - "$E2E_BASE_URL/")" || fail csp "request failed"
grep -qi "^content-security-policy:.*frame-ancestors 'none'" <<<"$headers" || fail csp "no CSP with frame-ancestors 'none'"
ok csp

# The manifest's type comes from the edge image's MIME table, not the Caddyfile.
headers="$(req -o /dev/null -D - "$E2E_BASE_URL/manifest.webmanifest")" || fail pwa "request failed"
grep -qi '^content-type: application/manifest+json' <<<"$headers" || fail pwa "no Content-Type application/manifest+json"
ok pwa

# The worker must never be cached by the browser, and every asset it precaches must exist, or its install fails.
out="$(req -D - "$E2E_BASE_URL/sw.js")" || fail sw "request failed"
headers="$(sed '/^\r\?$/q' <<<"$out")"
grep -qE '^HTTP/[0-9.]+ 200' <<<"$headers" || fail sw "status $(head -n1 <<<"$headers")"
grep -qi '^content-type:.*javascript' <<<"$headers" || fail sw "no JavaScript Content-Type"
grep -qi '^cache-control: no-cache' <<<"$headers" || fail sw "no Cache-Control no-cache"
assets="$(grep -oE '"/assets/[^"]+"' <<<"$out" | tr -d '"' | sort -u)"
[[ -n "$assets" ]] || fail sw "no /assets/ path in sw.js"
for asset in $assets; do
  code="$(req -o /dev/null -w '%{http_code}' "$E2E_BASE_URL$asset")" || fail sw "$asset failed"
  [[ "$code" == 200 ]] || fail sw "$asset answered $code"
done
ok sw

LATEST="$(find database/migrations -name '*.up.sql' | sed -E 's#.*/0*([0-9]+)_[^/]*$#\1#' | sort -n | tail -n1)"
got="$(docker compose exec -T postgres psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -tAc 'SELECT version, dirty FROM schema_migrations')" \
  || fail migrations "query failed"
[[ "$got" == "$LATEST|f" ]] || fail migrations "got '$got', want '$LATEST|f'"
ok migrations

# The rate limiter keys a client on the last X-Forwarded-For entry, which the edge must set from the connection.
# The read bucket holds 120 requests, so 200 with distinct spoofed addresses hit 429 only when they share it.
# One curl process with --next keeps the connection, so the bucket's refill of two a second barely counts.
args=()
for i in $(seq 1 200); do
  args+=("${EDGE[@]}" -o /dev/null -w '%{http_code}\n' -H "X-Forwarded-For: 198.51.100.$i" "$E2E_BASE_URL/api/leaderboard" --next)
done
codes="$(curl "${args[@]:0:${#args[@]}-1}")" || fail xff "request failed"
[[ "$(head -n1 <<<"$codes")" == 200 ]] || fail xff "first read answered $(head -n1 <<<"$codes")"
grep -qx 429 <<<"$codes" || fail xff "200 reads with spoofed X-Forwarded-For were never limited"
ok xff
