#!/usr/bin/env bash
set -euo pipefail

BASE="${BASE_URL:-http://127.0.0.1:8080}"
TOKEN="${HAVEN_TOKEN:?set HAVEN_TOKEN to a bootstrap token or hv_ API key}"

check() {
  local name="$1" body="$2" want="$3"
  if ! grep -q "$want" <<<"$body"; then
    echo "FAIL $name: expected '$want' in: $body" >&2
    exit 1
  fi
  echo "ok  $name"
}

check health "$(curl -fsS "$BASE/healthz")" '"ok":true'
check packs "$(curl -fsS "$BASE/v1/packs")" '"code":"AE"'
check detect "$(curl -fsS "$BASE/v1/detect" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"text":"email smoke@example.com"}')" '"type":"email"'
check tokenize "$(curl -fsS "$BASE/v1/tokenize" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"value":"smoke@example.com","field":"email","subject_ref":"smoke"}')" '"token":"tok_email'
check tokenize_text "$(curl -fsS "$BASE/v1/tokenize/text" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"text":"call +971 50 123 4567"}')" 'tok_phone'
check audit "$(curl -fsS "$BASE/v1/audit/verify" -H "Authorization: Bearer $TOKEN")" '"ok":true'

echo "smoke ok"
