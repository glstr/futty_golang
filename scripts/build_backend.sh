#!/usr/bin/env bash
# 编译后端 snow 二进制
# 用法：
#   scripts/build_backend.sh
# 产物：bin/snow
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
BACKEND_DIR="$ROOT_DIR/back_end"
cd "$BACKEND_DIR"

mkdir -p "$ROOT_DIR/bin"
go build -o "$ROOT_DIR/bin/snow" .
ls -lh "$ROOT_DIR/bin/snow"
