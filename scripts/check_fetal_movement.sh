#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
OUT="$(mktemp)"
swiftc -o "$OUT" \
  "$ROOT/ios_app/fetal_movement/fetal_movement/KickLog.swift" \
  "$ROOT/ios_app/fetal_movement/selftest/main.swift"
"$OUT"
rm -f "$OUT"
