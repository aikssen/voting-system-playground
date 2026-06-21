#!/usr/bin/env bash
set -euo pipefail

API="${API:-http://localhost:3000}"
WEB="${WEB:-http://localhost:5173}"

red()   { printf '\033[31m%s\033[0m\n' "$*"; }
green() { printf '\033[32m%s\033[0m\n' "$*"; }
blue()  { printf '\033[34m%s\033[0m\n' "$*"; }

check() {
  local label="$1" url="$2" want="$3"
  local got
  got=$(curl -sS -o /dev/null -w "%{http_code}" "$url" || echo "000")
  if [[ "$got" == "$want" ]]; then
    green "  PASS  $label  $url  -> $got"
  else
    red   "  FAIL  $label  $url  -> $got (wanted $want)"
    exit 1
  fi
}

blue "Backend"
check "health (DB ping + fk)"     "$API/health" "200"
check "feature list (anonymous)"  "$API/api/v1/features?sort=trending" "200"
check "unknown feature"           "$API/api/v1/features/00000000-0000-0000-0000-000000000000" "404"
check "auth/me without token"     "$API/api/v1/auth/me" "401"

blue "Backend CSP"
csp=$(curl -sS -D - -o /dev/null "$API/api/v1/features" | grep -i "^content-security-policy:" || true)
if [[ "$csp" == *"default-src 'self'"* && "$csp" != *"unsafe-inline"* ]]; then
  green "  PASS  CSP header present, no 'unsafe-inline'"
else
  red "  FAIL  CSP missing or contains 'unsafe-inline'"
  echo "  got: $csp"
  exit 1
fi

blue "Frontend"
check "root"                      "$WEB/" "200"
check "unknown route (SPA)"       "$WEB/nope-this-does-not-exist" "200"

blue "End-to-end: signup -> create -> vote"
EMAIL="smoke-$(date +%s)@example.test"
TOK=$(curl -sS -X POST "$API/api/v1/auth/signup" \
  -H "Content-Type: application/json" \
  -d "{\"name\":\"Smoke\",\"email\":\"$EMAIL\",\"password\":\"soundflow!\",\"password_confirm\":\"soundflow!\"}" \
  | python3 -c 'import sys,json;print(json.load(sys.stdin)["token"])')
[[ -n "$TOK" ]] || { red "  FAIL  signup returned no token"; exit 1; }
green "  PASS  signup -> token (${#TOK} chars)"

CREATE=$(curl -sS -X POST "$API/api/v1/features" \
  -H "Authorization: Bearer $TOK" \
  -H "Content-Type: application/json" \
  -d "{\"title\":\"Smoke test idea $(date +%s%N)\",\"description\":\"Created by smoke.sh\"}")
FID=$(echo "$CREATE" | python3 -c 'import sys,json;print(json.load(sys.stdin)["id"])')
[[ -n "$FID" ]] || { red "  FAIL  create returned no id"; echo "$CREATE"; exit 1; }
green "  PASS  create feature -> $FID"

DUPE_TITLE=$(echo "$CREATE" | python3 -c 'import sys,json;print(json.load(sys.stdin)["title"])')
DUPE=$(curl -sS -o /dev/null -w "%{http_code}" -X POST "$API/api/v1/features" \
  -H "Authorization: Bearer $TOK" \
  -H "Content-Type: application/json" \
  -d "{\"title\":\"$DUPE_TITLE\",\"description\":\"dup\"}")
[[ "$DUPE" == "409" ]] && green "  PASS  duplicate within 30d -> 409" || { red "  FAIL  duplicate -> $DUPE"; exit 1; }

# Need a different user to vote
EMAIL2="smoke-voter-$(date +%s)@example.test"
TOK2=$(curl -sS -X POST "$API/api/v1/auth/signup" \
  -H "Content-Type: application/json" \
  -d "{\"name\":\"Voter\",\"email\":\"$EMAIL2\",\"password\":\"soundflow!\",\"password_confirm\":\"soundflow!\"}" \
  | python3 -c 'import sys,json;print(json.load(sys.stdin)["token"])')
VOTE=$(curl -sS -X POST "$API/api/v1/features/$FID/vote" \
  -H "Authorization: Bearer $TOK2" | python3 -c 'import sys,json;d=json.load(sys.stdin);print(d.get("vote_count"),d.get("has_voted"))')
[[ "$VOTE" == "1 True" ]] && green "  PASS  vote -> count=1 has_voted=true" || { red "  FAIL  vote -> $VOTE"; exit 1; }

SELF=$(curl -sS -o /dev/null -w "%{http_code}" -X POST "$API/api/v1/features/$FID/vote" \
  -H "Authorization: Bearer $TOK")
[[ "$SELF" == "403" ]] && green "  PASS  self-vote -> 403" || { red "  FAIL  self-vote -> $SELF"; exit 1; }

DUP=$(curl -sS -o /dev/null -w "%{http_code}" -X POST "$API/api/v1/features/$FID/vote" \
  -H "Authorization: Bearer $TOK2")
[[ "$DUP" == "409" ]] && green "  PASS  duplicate vote -> 409" || { red "  FAIL  duplicate vote -> $DUP"; exit 1; }

blue "All checks passed."
