#!/usr/bin/env bash
set -euo pipefail
BASE="${BASE:-http://localhost:8080}"

curl -sS -X POST "$BASE/api/registers?type=holding&addr=100&values=42,43,44" | jq . || true
curl -sS "$BASE/api/registers?type=holding&addr=100&qty=3" | jq . || true
curl -sS -X POST "$BASE/xml" -H 'Content-Type: application/xml' -d '<SetRegister type="holding" addr="110" value="55"/>'
curl -sS -X POST "$BASE/graphql" -H 'Content-Type: application/json' -d '{"query":"query { getRegister }","variables":{"type":"holding","addr":100,"qty":3}}' | jq . || true
