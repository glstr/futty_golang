#!/usr/bin/env bash
# Markdown → HTML via local DevTool API (default http://127.0.0.1:8882)
set -euo pipefail
HOST="${DEVTOOL_HOST:-http://127.0.0.1:8882}"
FILE="${1:-}"
if [[ -z "$FILE" || ! -f "$FILE" ]]; then
  echo "usage: $0 <file.md>" >&2
  exit 1
fi
MD=$(python3 -c 'import json,sys; print(json.dumps(open(sys.argv[1],encoding="utf-8").read()))' "$FILE")
KEY_JSON=$(curl -sS -X POST "$HOST/snow/devtool/key" -H 'Content-Type: application/json' -d '{}')
KEY=$(python3 -c 'import json,sys; print(json.load(sys.stdin).get("api_key",""))' <<<"$KEY_JSON")
BODY=$(python3 - <<PY
import json
md = open("$FILE", encoding="utf-8").read()
print(json.dumps({"markdown": md, "api_key": "$KEY"}))
PY
)
curl -sS -X POST "$HOST/snow/devtool/convert" -H 'Content-Type: application/json' -d "$BODY"
echo
