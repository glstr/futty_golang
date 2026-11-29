#!/usr/bin/env bash
# 初始化项目所有 MySQL 表（CREATE TABLE IF NOT EXISTS 幂等，可反复执行）
# 用法：
#   scripts/init_mysql_schema.sh                    # 用项目默认 back_end/conf/snow.conf
#   scripts/init_mysql_schema.sh -c other.conf      # 指定配置
#   scripts/init_mysql_schema.sh --only baby        # 仅建 baby_profile
#   scripts/init_mysql_schema.sh --only picture     # 仅建 local_picture_metadata
#   scripts/init_mysql_schema.sh --dump             # 仅导出SQL到 scripts/sql/snow_schema.sql（不连DB）
#   scripts/init_mysql_schema.sh --dry              # dry-run 打印步骤，不连DB
#
# 实现：编译 snow 后执行 `snow init-mysql-schema`（actions → application/initschema）
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
BACKEND_DIR="$ROOT_DIR/back_end"

BIN_DIR="$ROOT_DIR/bin"
BIN_NAME="snow"
mkdir -p "$BIN_DIR"

(
  cd "$BACKEND_DIR"
  go build -buildvcs=false -o "$BIN_DIR/$BIN_NAME" .
)

DUMP_MODE=0
ARGS=()
while [[ $# -gt 0 ]]; do
  case "$1" in
    --dump) DUMP_MODE=1; shift ;;
    -d|--conf|-c) ARGS+=(--conf "$2"); shift 2 ;;
    -*) ARGS+=("$1") ; shift ;;
    *)   ARGS+=("$1") ; shift ;;
  esac
done

cd "$ROOT_DIR"
if [[ $DUMP_MODE -eq 1 ]]; then
  mkdir -p scripts/sql
  if [[ ${#ARGS[@]} -gt 0 ]]; then
    exec "$BIN_DIR/$BIN_NAME" init-mysql-schema --dump-sql scripts/sql/snow_schema.sql "${ARGS[@]}"
  else
    exec "$BIN_DIR/$BIN_NAME" init-mysql-schema --dump-sql scripts/sql/snow_schema.sql
  fi
fi

if [[ ${#ARGS[@]} -gt 0 ]]; then
  exec "$BIN_DIR/$BIN_NAME" init-mysql-schema "${ARGS[@]}"
else
  exec "$BIN_DIR/$BIN_NAME" init-mysql-schema
fi
