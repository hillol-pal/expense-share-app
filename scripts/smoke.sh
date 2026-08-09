#!/usr/bin/env bash
# Smoke test against a running API (default http://localhost:8080)
set -euo pipefail
BASE="${BASE_URL:-http://localhost:8080}"

echo "== health =="
curl -sf "$BASE/health" | tee /dev/stderr
echo

echo "== create users =="
U1=$(curl -sf -X POST "$BASE/api/v1/users" -H 'Content-Type: application/json' \
  -d '{"email":"alice@example.com","display_name":"Alice"}')
U2=$(curl -sf -X POST "$BASE/api/v1/users" -H 'Content-Type: application/json' \
  -d '{"email":"bob@example.com","display_name":"Bob"}')
ID1=$(echo "$U1" | sed -n 's/.*"id":"\([^"]*\)".*/\1/p')
ID2=$(echo "$U2" | sed -n 's/.*"id":"\([^"]*\)".*/\1/p')
echo "Alice=$ID1 Bob=$ID2"

echo "== create group =="
G=$(curl -sf -X POST "$BASE/api/v1/groups" -H 'Content-Type: application/json' \
  -d "{\"name\":\"Trip\",\"currency\":\"USD\",\"created_by\":\"$ID1\"}")
GID=$(echo "$G" | sed -n 's/.*"id":"\([^"]*\)".*/\1/p')
echo "Group=$GID"

echo "== add member =="
curl -sf -X POST "$BASE/api/v1/groups/$GID/members" -H 'Content-Type: application/json' \
  -d "{\"user_ids\":[\"$ID2\"]}" -o /dev/null -w "%{http_code}\n"

echo "== equal expense 100.00 paid by Alice =="
curl -sf -X POST "$BASE/api/v1/groups/$GID/expenses" -H 'Content-Type: application/json' \
  -d "{\"paid_by\":\"$ID1\",\"amount\":10000,\"description\":\"Dinner\",\"split_type\":\"equal\",\"participant_ids\":[\"$ID1\",\"$ID2\"]}"
echo

echo "== balances =="
curl -sf "$BASE/api/v1/groups/$GID/balances"
echo
echo "OK"
