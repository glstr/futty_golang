#!/bin/bash

set -o pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

BACKEND_PORT=${BACKEND_PORT:-8882}
API_BASE=${API_BASE:-"http://localhost:$BACKEND_PORT"}

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
CYAN='\033[0;36m'
NC='\033[0m'

log_info()    { echo -e "${BLUE}[INFO]${NC} $1"; }
log_success() { echo -e "${GREEN}[OK]${NC} $1"; }
log_warn()    { echo -e "${YELLOW}[WARN]${NC} $1"; }
log_error()   { echo -e "${RED}[ERROR]${NC} $1"; }
log_verbose() { if [ "$VERBOSE" = "1" ]; then echo -e "${CYAN}[DBG]${NC} $1"; fi; }

usage() {
    cat <<EOF
调用 /snow/seaweedfs/import_dir 接口导入本地图片目录到 SeaweedFS

用法:
  $0 <local_dir> <remote_dir> [选项]

必要参数:
  local_dir                  本地图片目录（绝对路径或相对项目根路径，禁止包含 ..）
  remote_dir                 SeaweedFS 远程根目录（会被后端 normalizePath 校验必须 / 开头）

选项:
  -y, --yes                  跳过 dry-run 预览和交互确认，直接执行真实导入
  --dry-run-only             只跑 dry-run 预览，不执行真实导入，直接退出
  --base <URL>               API 基地址，默认 http://localhost:8882（也可用环境变量 API_BASE）
  -c, --concurrency <N>      并发 worker 数，默认 4
  --no-recursive             只扫描 local_dir 第一层子文件，不递归
  --no-skip-exist            不做 SkipExist 判断，远端已存在也重传覆盖
  --flatten                  所有文件扁平放 remoteDir 根目录（相对路径丢掉，同名覆盖）
  --all-files                关闭 OnlyImages（MIME 嗅探 image/* 校验），用于导入 PSD/AI/sketch 等素材
  --exts <jpg,png,webp>      逗号分隔的自定义扩展名白名单（大小写/点前缀皆可），不传用 DAL 默认 9 种图片
  --timeout <seconds>        curl 单次请求超时，默认 1800s（大目录要调大）
  --max-errors <N>           打印 errors[] 明细最多多少条，默认 50
  -o, --output <file>        把接口完整 JSON 响应写入文件（便于 jq 二次处理）
  -v, --verbose              打印 curl 请求 JSON / 响应全文
  -h, --help                 显示帮助并退出

前置依赖:
  1. 后端 API 已启动（scripts/start_all.sh start-be，端口 $BACKEND_PORT）
  2. 命令行有 curl + jq（没装 jq 也能跑，少了 pretty 统计和 errors[] 展示）

交互流程:
  默认先调用 .../import_dir_dryrun 做 dry-run 预览 → 打印统计 → 输入 y 才真导入。
  -y 跳过，--dry-run-only 直接预览结束。

退出码:
  0  成功且 failed=0
  1  参数错误 / curl 非 200 / error_code != 0
  2  成功导入但 failed > 0（有部分文件失败，不影响其他已上传）
  3  交互时用户选了 No / Ctrl+C

示例:
  # 1) 最简：先预览再确认（推荐）
  $0 /Users/sweetie/Pictures/wechat /wechat-2026

  # 2) 完全自动：跳过预览直接跑，8 并发，保留目录结构，失败退出码=2
  $0 ./data/picture/source /picture/source -y -c 8

  # 3) 只预览不上传，自定义扩展名（只接受 raw + jpg）
  $0 /Volumes/DSLR/RAW /photo/raw --dry-run-only --exts "cr2,nef,arw,jpg" --all-files

  # 4) 扁平导入设计素材，关 MIME 校验，写响应 JSON 到文件
  $0 /data/design-assets /design-lib -y --flatten --all-files -o /tmp/import-result.json
EOF
}

confirm() {
    local prompt="$1"
    if [ "$YES" = "1" ]; then
        echo ""
        log_info "-y 已启用，自动确认：$prompt"
        return 0
    fi
    printf "${YELLOW}%s${NC} [y/N] " "$prompt"
    local ans
    IFS= read -r ans
    case "$ans" in
        [Yy]|[Yy][Ee][Ss]) return 0 ;;
        *) return 3 ;;
    esac
}

check_dep() {
    local name=$1
    if ! command -v "$name" >/dev/null 2>&1; then
        return 1
    fi
    return 0
}

# 禁止路径包含 .. （和项目硬约束对齐：scan_path 禁相对路径/穿越）
validate_local_dir() {
    local p="$1"
    case "$p" in
        *..*)
            log_error "local_dir 不能包含 ..，请使用绝对路径或相对项目根的直接子路径: $p"
            exit 1
            ;;
    esac
    if [ ! -d "$p" ]; then
        log_error "local_dir 不存在或不是目录: $p"
        exit 1
    fi
}

build_json_payload() {
    local local_dir="$1" remote_dir="$2"
    local recursive skip_exist flatten concurrency only_images
    [ "$RECURSIVE" = "0" ] && recursive=false || recursive=true
    [ "$SKIP_EXIST" = "0" ] && skip_exist=false || skip_exist=true
    [ "$FLATTEN" = "1" ] && flatten=true || flatten=false
    [ "$ONLY_IMAGES" = "0" ] && only_images=false || only_images=true
    concurrency=$CONCURRENCY

    # 手动拼 JSON（不用 jq -n，避免没装 jq 时参数解析失败）
    local payload=""
    payload+="{"
    payload+="\"local_dir\":$(json_escape_string "$local_dir"),"
    payload+="\"remote_dir\":$(json_escape_string "$remote_dir"),"
    payload+="\"recursive\":$recursive,"
    payload+="\"skip_exist\":$skip_exist,"
    payload+="\"flatten\":$flatten,"
    payload+="\"concurrency\":$concurrency,"
    payload+="\"only_images\":$only_images"
    if [ -n "$ALLOWED_EXTS" ]; then
        local arr=""
        IFS=',' read -ra EXTS <<< "$ALLOWED_EXTS"
        for i in "${!EXTS[@]}"; do
            local ext="${EXTS[$i]}"
            ext=$(echo "$ext" | sed -e 's/^[[:space:]]*//' -e 's/[[:space:]]*$//' -e 's/^\.//')
            [ -z "$ext" ] && continue
            [ -n "$arr" ] && arr+=","
            arr+=$(json_escape_string "$ext")
        done
        payload+=",\"allowed_exts\":[$arr]"
    fi
    payload+="}"
    echo "$payload"
}

json_escape_string() {
    # 最基础的 JSON 字符串转义：反斜杠 / 双引号 / 控制字符换行制表符
    local s="$1"
    s="${s//\\/\\\\}"
    s="${s//\"/\\\"}"
    s="${s//$'\n'/\\n}"
    s="${s//$'\r'/\\r}"
    s="${s//$'\t'/\\t}"
    printf '"%s"' "$s"
}

http_status_200() {
    local status="$1"
    [ "$status" = "200" ]
}

# 输入：json 文本，输出：error_code / total / imported / skipped / failed / dry_run / errors[] count
# 依赖 jq；没有 jq 就用 grep 粗解析（兜底，不保证完全准）
summarize_json() {
    local json="$1"
    if [ -n "$HAS_JQ" ] && [ "$HAS_JQ" = "1" ]; then
        echo "$json" | jq -r '
            def pick(k;defv): if (has(k) and .[k]!=null) then .[k] else defv end;
            [   pick("error_code";-9999),
                pick("data";{}).pick("total_scanned";0),
                pick("data";{}).pick("total_images";0),
                pick("data";{}).pick("imported";0),
                pick("data";{}).pick("skipped";0),
                pick("data";{}).pick("failed";0),
                pick("data";{}).pick("elapsed_ms";0),
                pick("data";{}).pick("dry_run";false),
                (pick("data";{}).pick("errors";[]) | length),
                pick("error_msg";"")
            ] | @tsv' 2>/dev/null
    else
        local ec=$(echo "$json" | grep -oE '"error_code"[[:space:]]*:[[:space:]]*-?[0-9]+' | grep -oE '-?[0-9]+' | head -1)
        local ts=$(echo "$json" | grep -oE '"total_scanned"[[:space:]]*:[[:space:]]*[0-9]+' | grep -oE '[0-9]+' | head -1)
        local ti=$(echo "$json" | grep -oE '"total_images"[[:space:]]*:[[:space:]]*[0-9]+' | grep -oE '[0-9]+' | head -1)
        local im=$(echo "$json" | grep -oE '"imported"[[:space:]]*:[[:space:]]*[0-9]+' | grep -oE '[0-9]+' | head -1)
        local sk=$(echo "$json" | grep -oE '"skipped"[[:space:]]*:[[:space:]]*[0-9]+' | grep -oE '[0-9]+' | head -1)
        local fa=$(echo "$json" | grep -oE '"failed"[[:space:]]*:[[:space:]]*[0-9]+' | grep -oE '[0-9]+' | head -1)
        local em=$(echo "$json" | grep -oE '"elapsed_ms"[[:space:]]*:[[:space:]]*[0-9]+' | grep -oE '[0-9]+' | head -1)
        local dr=""
        echo "$json" | grep -q '"dry_run":true' && dr=true || dr=false
        local errc=$(echo "$json" | grep -oE '"code"[[:space:]]*:[[:space:]]*[0-9]+' | wc -l | tr -d ' ')
        local emsg=$(echo "$json" | grep -oE '"error_msg"[[:space:]]*:[[:space:]]*"[^"]*"' | head -1 | sed -E 's/.*"error_msg"[[:space:]]*:[[:space:]]*"([^"]*)"$/\\1/')
        printf '%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n' \
            "${ec:--9999}" "${ts:-0}" "${ti:-0}" "${im:-0}" "${sk:-0}" "${fa:-0}" "${em:-0}" "${dr:-false}" "${errc:-0}" "${emsg:-}"
    fi
}

print_errors() {
    local json="$1" max="$2"
    [ -z "$HAS_JQ" ] || [ "$HAS_JQ" != "1" ] && return 0
    [ "$max" -le 0 ] && return 0
    echo ""
    log_info "失败明细（最多显示前 $max 条）:"
    echo "$json" | jq -r --argjson max "$max" '
        (.data.errors // [])
        | .[0:$max]
        | to_entries
        | .[]
        | "  \(.key+1). [Code=\(.value.code)] local=\(.value.local_path) → remote=\(.value.remote_path)\n     msg=\(.value.msg)"
    ' 2>/dev/null
}

call_api() {
    local endpoint="$1" payload="$2" outfile="$3"
    local url="${API_BASE}${endpoint}"
    log_verbose "curl -sS -X POST $url -H 'Content-Type: application/json' -d <json>"
    log_verbose "Request JSON: $payload"
    local tmp
    tmp=$(mktemp)
    local code
    code=$(curl -sS -X POST "$url" \
        -H 'Content-Type: application/json' \
        -H 'Accept: application/json' \
        --max-time "$TIMEOUT" \
        -w '%{http_code}' \
        -o "$tmp" \
        -d "$payload" 2>&1 || true)
    local body
    body=$(cat "$tmp")
    rm -f "$tmp"
    [ -n "$outfile" ] && echo "$body" > "$outfile"
    if ! http_status_200 "$code"; then
        log_error "HTTP 非 200 响应: $code, body 前 500 字符: ${body:0:500}"
        exit 1
    fi
    log_verbose "Response (raw): $body"
    echo "$body"
}

YES=0
VERBOSE=0
CONCURRENCY=4
RECURSIVE=1
SKIP_EXIST=1
FLATTEN=0
ONLY_IMAGES=1
ALLOWED_EXTS=""
TIMEOUT=1800
MAX_ERRORS=50
OUTPUT_FILE=""
DRY_RUN_ONLY=0

# ---- 参数解析 ----
POSITIONAL=()
while [ $# -gt 0 ]; do
    case "$1" in
        -h|--help) usage; exit 0 ;;
        -y|--yes) YES=1; shift ;;
        --dry-run-only) DRY_RUN_ONLY=1; shift ;;
        --base) [ $# -lt 2 ] && { log_error "--base 需要值"; exit 1; }; API_BASE="$2"; shift 2 ;;
        -c|--concurrency)
            [ $# -lt 2 ] && { log_error "--concurrency 需要值"; exit 1; }
            case "$2" in ''|*[!0-9]*) log_error "--concurrency 必须是正整数: $2"; exit 1 ;; esac
            CONCURRENCY="$2"; shift 2 ;;
        --no-recursive) RECURSIVE=0; shift ;;
        --no-skip-exist) SKIP_EXIST=0; shift ;;
        --flatten) FLATTEN=1; shift ;;
        --all-files) ONLY_IMAGES=0; shift ;;
        --exts) [ $# -lt 2 ] && { log_error "--exts 需要逗号分隔的值"; exit 1; }; ALLOWED_EXTS="$2"; shift 2 ;;
        --timeout)
            [ $# -lt 2 ] && { log_error "--timeout 需要值"; exit 1; }
            case "$2" in ''|*[!0-9]*) log_error "--timeout 必须是正整数秒: $2"; exit 1 ;; esac
            TIMEOUT="$2"; shift 2 ;;
        --max-errors)
            [ $# -lt 2 ] && { log_error "--max-errors 需要值"; exit 1; }
            case "$2" in ''|*[!0-9]*) log_error "--max-errors 必须是正整数: $2"; exit 1 ;; esac
            MAX_ERRORS="$2"; shift 2 ;;
        -o|--output) [ $# -lt 2 ] && { log_error "-o 需要输出文件路径"; exit 1; }; OUTPUT_FILE="$2"; shift 2 ;;
        -v|--verbose) VERBOSE=1; shift ;;
        -*) log_error "未知选项: $1（运行 $0 -h 查看帮助）"; exit 1 ;;
        *) POSITIONAL+=("$1"); shift ;;
    esac
done

if [ "${#POSITIONAL[@]}" -lt 2 ]; then
    log_error "缺少必要参数 <local_dir> <remote_dir>"
    echo ""
    usage
    exit 1
fi

LOCAL_DIR="${POSITIONAL[0]}"
REMOTE_DIR="${POSITIONAL[1]}"

HAS_JQ=0
if check_dep jq; then
    HAS_JQ=1
    log_verbose "jq 已检测到，将启用 pretty summary + errors[] 打印"
else
    log_warn "未检测到 jq，用 grep 兜底解析结果（统计可能不精准）：brew install jq / apt install jq 建议安装"
fi

if ! check_dep curl; then
    log_error "curl 未安装，无法调用 API"
    exit 1
fi

validate_local_dir "$LOCAL_DIR"

# 把相对路径转成绝对（后端跑在服务器上，本地路径必须对后端进程可访问）
LOCAL_DIR_ABS=$(cd "$LOCAL_DIR" && pwd 2>/dev/null || echo "$LOCAL_DIR")

# 健康检查：先碰下 import_dir_dryrun 随便给个假值？直接 GET /snow/get_material_list （健康检查）
log_info "检查后端 API 可达: $API_BASE (backend port: $BACKEND_PORT)..."
hc_status=$(curl -s -o /dev/null -w '%{http_code}' "${API_BASE}/snow/get_material_list" --max-time 5 2>/dev/null || echo "000")
if [ "$hc_status" = "200" ] || [ "$hc_status" = "500" ]; then
    log_success "后端 API 可达 (HTTP=$hc_status)"
else
    log_warn "健康检查返回 HTTP=$hc_status，可能后端未启动或不在本机，仍继续尝试调用..."
    echo "  若真没启动，先在另一个终端：$ scripts/start_all.sh start-be"
fi

PAYLOAD=$(build_json_payload "$LOCAL_DIR_ABS" "$REMOTE_DIR")

echo ""
echo "======================================================================"
log_info "导入参数汇总"
printf "  %-20s %s\n" "local_dir (abs):" "$LOCAL_DIR_ABS"
printf "  %-20s %s\n" "remote_dir:" "$REMOTE_DIR"
printf "  %-20s %s\n" "API base:" "$API_BASE"
printf "  %-20s %s\n" "concurrency:" "$CONCURRENCY"
printf "  %-20s %s\n" "recursive:" "$([ "$RECURSIVE" = "1" ] && echo true || echo false)"
printf "  %-20s %s\n" "skip_exist:" "$([ "$SKIP_EXIST" = "1" ] && echo true || echo false)"
printf "  %-20s %s\n" "flatten:" "$([ "$FLATTEN" = "1" ] && echo true || echo false)"
printf "  %-20s %s\n" "only_images:" "$([ "$ONLY_IMAGES" = "1" ] && echo true || echo false)"
[ -n "$ALLOWED_EXTS" ] && printf "  %-20s %s\n" "allowed_exts:" "$ALLOWED_EXTS"
printf "  %-20s %s\n" "curl timeout:" "${TIMEOUT}s"
printf "  %-20s %s\n" "output file:" "${OUTPUT_FILE:-(不保存)}"
echo "======================================================================"
echo ""

# ====== 阶段 1：dry-run ======
if [ "$YES" != "1" ] || [ "$DRY_RUN_ONLY" = "1" ]; then
    STAGE1_OUT=""
    [ -n "$OUTPUT_FILE" ] && STAGE1_OUT="${OUTPUT_FILE}.dryrun.json"
    log_info "【Stage 1/2】Dry-run 预览（不上传真实文件）→ POST /snow/seaweedfs/import_dir_dryrun"
    DRY_JSON=$(call_api "/snow/seaweedfs/import_dir_dryrun" "$PAYLOAD" "$STAGE1_OUT")

    IFS=$'\t' read -r EC TS TI IM SK FA EM DR ERRN EMSG <<< "$(summarize_json "$DRY_JSON")"
    if [ "$EC" != "0" ]; then
        log_error "Dry-run error_code != 0: code=$EC msg=$EMSG"
        exit 1
    fi

    echo ""
    log_info "Dry-run 结果:"
    printf "  %-20s %s\n" "total_scanned:" "$TS"
    printf "  %-20s %s\n" "total_images:" "$TI"
    printf "  %-20s %s\n" "imported (will do):" "$IM"
    printf "  %-20s %s\n" "skipped:" "$SK"
    printf "  %-20s %s\n" "failed:" "$FA"
    [ -n "$HAS_JQ" ] && printf "  %-20s %s\n" "errors count:" "$ERRN"
    printf "  %-20s %s\n" "elapsed:" "${EM}ms"
    print_errors "$DRY_JSON" "$MAX_ERRORS"
    [ -n "$STAGE1_OUT" ] && echo "" && log_info "Dry-run 响应 JSON 已保存: $STAGE1_OUT"

    if [ "$DRY_RUN_ONLY" = "1" ]; then
        echo ""
        log_success "--dry-run-only 结束，未执行真实导入"
        if [ "$FA" = "0" ]; then exit 0; else exit 2; fi
    fi

    echo ""
    if ! confirm "确认按上述统计执行真实导入 SeaweedFS？（输入 y 执行，其他任意键取消）"; then
        log_warn "已取消，未执行真实导入"
        exit 3
    fi
fi

# ====== 阶段 2：真实导入 ======
STAGE2_OUT=""
[ -n "$OUTPUT_FILE" ] && STAGE2_OUT="$OUTPUT_FILE"
log_info "【Stage 2/2】真实导入 → POST /snow/seaweedfs/import_dir (timeout=${TIMEOUT}s)"
REAL_JSON=$(call_api "/snow/seaweedfs/import_dir" "$PAYLOAD" "$STAGE2_OUT")

IFS=$'\t' read -r EC TS TI IM SK FA EM DR ERRN EMSG <<< "$(summarize_json "$REAL_JSON")"
if [ "$EC" != "0" ]; then
    log_error "Real import error_code != 0: code=$EC msg=$EMSG"
    exit 1
fi

echo ""
log_success "真实导入完成"
printf "  %-20s %s\n" "total_scanned:" "$TS"
printf "  %-20s %s\n" "total_images:" "$TI"
printf "  %-20s %s\n" "imported:" "$IM"
printf "  %-20s %s\n" "skipped:" "$SK"
printf "  %-20s %s\n" "failed:" "$FA"
[ -n "$HAS_JQ" ] && printf "  %-20s %s\n" "errors count:" "$ERRN"
printf "  %-20s %s\n" "elapsed:" "${EM}ms"
print_errors "$REAL_JSON" "$MAX_ERRORS"
[ -n "$STAGE2_OUT" ] && echo "" && log_info "真实导入响应 JSON 已保存: $STAGE2_OUT"

if [ "$FA" = "0" ]; then
    exit 0
else
    echo ""
    log_warn "导入完成，但有 $FA 个文件失败，请查看失败明细或 $STAGE2_OUT"
    exit 2
fi
