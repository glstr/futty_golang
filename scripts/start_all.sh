#!/bin/bash

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
BIN_DIR="$PROJECT_ROOT/bin"
LOG_DIR="$PROJECT_ROOT/log"
FRONTEND_DIR="$PROJECT_ROOT/front_end/snow_world"
DRAMA_WALKER_FE_DIR="$PROJECT_ROOT/front_end/drama_walker"
DRAMA_OPS_FE_DIR="$PROJECT_ROOT/front_end/drama_operations"
BACKEND_LOG="$LOG_DIR/snow_backend.log"
FRONTEND_LOG="$LOG_DIR/snow_frontend.log"
DRAMA_WALKER_BE_LOG="$LOG_DIR/drama_walker_backend.log"
DRAMA_MAKER_BE_LOG="$LOG_DIR/drama_maker_backend.log"
DRAMA_SELLER_BE_LOG="$LOG_DIR/drama_seller_backend.log"
DRAMA_WALKER_FE_LOG="$LOG_DIR/drama_walker_frontend.log"
DRAMA_OPS_FE_LOG="$LOG_DIR/drama_operations_frontend.log"
DRAMA_OPS_BE_LOG="$LOG_DIR/drama_operations_backend.log"
BACKEND_PID_FILE="$LOG_DIR/snow_backend.pid"
FRONTEND_PID_FILE="$LOG_DIR/snow_frontend.pid"
DRAMA_WALKER_BE_PID_FILE="$LOG_DIR/drama_walker_backend.pid"
DRAMA_MAKER_BE_PID_FILE="$LOG_DIR/drama_maker_backend.pid"
DRAMA_SELLER_BE_PID_FILE="$LOG_DIR/drama_seller_backend.pid"
DRAMA_WALKER_FE_PID_FILE="$LOG_DIR/drama_walker_frontend.pid"
DRAMA_OPS_FE_PID_FILE="$LOG_DIR/drama_operations_frontend.pid"
DRAMA_OPS_BE_PID_FILE="$LOG_DIR/drama_operations_backend.pid"

BACKEND_PORT=8882
BACKEND_HOST=0.0.0.0
PPROF_PORT=8764
FRONTEND_PORT=5173
FRONTEND_HOST=0.0.0.0
DRAMA_WALKER_BE_PORT=8883
DRAMA_MAKER_BE_PORT=8884
DRAMA_SELLER_BE_PORT=8885
DRAMA_WALKER_FE_PORT=5174
DRAMA_OPS_FE_PORT=5175
DRAMA_OPS_BE_PORT=8886
# 健康检查走 IPv4 回环，避免 macOS 上 localhost 解析到 ::1 而 0.0.0.0 只监听 IPv4
HEALTH_HOST=127.0.0.1

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

log_info() { echo -e "${BLUE}[INFO]${NC} $1"; }
log_success() { echo -e "${GREEN}[OK]${NC} $1"; }
log_warn() { echo -e "${YELLOW}[WARN]${NC} $1"; }
log_error() { echo -e "${RED}[ERROR]${NC} $1"; }

mkdir -p "$BIN_DIR" "$LOG_DIR"

check_port() {
    local port=$1
    lsof -i :"$port" 2>/dev/null | grep LISTEN >/dev/null
}

get_pid_by_port() {
    local port=$1
    lsof -ti :"$port" 2>/dev/null | head -1
}

kill_pid() {
    local pid=$1
    local name=$2
    if [ -n "$pid" ] && kill -0 "$pid" 2>/dev/null; then
        log_info "停止 $name (PID=$pid)..."
        # 后台 setsid 启动的进程：优先杀整个进程组，避免 npm/vite 父子残留
        local pgid
        pgid=$(ps -o pgid= -p "$pid" 2>/dev/null | tr -d ' ')
        if [ -n "$pgid" ] && [ "$pgid" != "0" ] && [ "$pgid" != "1" ]; then
            kill -- "-$pgid" 2>/dev/null || kill "$pid" 2>/dev/null || true
        else
            kill "$pid" 2>/dev/null || true
        fi
        sleep 1
        if kill -0 "$pid" 2>/dev/null; then
            log_warn "$name 未正常退出，强制终止..."
            if [ -n "$pgid" ] && [ "$pgid" != "0" ] && [ "$pgid" != "1" ]; then
                kill -9 -- "-$pgid" 2>/dev/null || kill -9 "$pid" 2>/dev/null || true
            else
                kill -9 "$pid" 2>/dev/null || true
            fi
        fi
        log_success "$name 已停止"
    fi
}

# 停掉占用某端口的全部进程（Vite 可能留下多个 node）
kill_port() {
    local port=$1
    local name=$2
    local pids
    pids=$(lsof -ti :"$port" 2>/dev/null || true)
    if [ -z "$pids" ]; then
        return 0
    fi
    local pid
    for pid in $pids; do
        kill_pid "$pid" "$name"
    done
}

save_pid() {
    local pid_file=$1
    local pid=$2
    echo "$pid" > "$pid_file"
}

read_pid() {
    local pid_file=$1
    if [ -f "$pid_file" ]; then
        cat "$pid_file"
    fi
}

detect_lan_ip() {
    local ip
    ip=$(ipconfig getifaddr en0 2>/dev/null || true)
    if [ -z "$ip" ]; then
        ip=$(ipconfig getifaddr en1 2>/dev/null || true)
    fi
    if [ -z "$ip" ]; then
        ip=$(ifconfig 2>/dev/null | awk '/inet / && $2 !~ /^127\./ { print $2; exit }')
    fi
    echo "${ip:-$HEALTH_HOST}"
}

build_backend() {
    log_info "构建后端 snow 二进制..."
    cd "$PROJECT_ROOT/back_end"
    if go build -o "$BIN_DIR/snow" .; then
        log_success "构建成功: $(ls -lh "$BIN_DIR/snow" | awk '{print $5}')"
        return 0
    else
        log_error "后端构建失败"
        return 1
    fi
}

ensure_backend_binary() {
    if [ -x "$BIN_DIR/snow" ]; then
        log_info "发现现有二进制: $BIN_DIR/snow"
        if [ "$1" = "--rebuild" ]; then
            log_info "--rebuild 参数，强制重新构建"
            build_backend
        fi
    else
        log_warn "未找到二进制，开始构建..."
        build_backend
    fi
}

# 健康检查一律绕过本机代理，避免 http_proxy 导致假 502
curl_local() {
    curl --noproxy '*' "$@"
}

# 加载 workspace/.local/google-oauth.env。自动化测试若设置了本机 JWKS（如 18884）则不覆盖假 Client ID。
load_google_oauth_env() {
    case "${DRAMA_WALKER_GOOGLE_JWKS_URL:-}" in
        *127.0.0.1*|*localhost*) return 0 ;;
    esac
    local google_env="$PROJECT_ROOT/../.local/google-oauth.env"
    if [ -f "$google_env" ]; then
        set -a
        # shellcheck disable=SC1090
        . "$google_env"
        set +a
        log_info "已加载 Google OAuth: $google_env"
    fi
}

health_check_backend() {
    local max_attempts=15
    local attempt=1
    log_info "等待后端 API 就绪 (端口 $BACKEND_PORT)..."
    while [ $attempt -le $max_attempts ]; do
        local code
        code=$(curl_local -s -o /dev/null -w '%{http_code}' "http://$HEALTH_HOST:$BACKEND_PORT/snow/get_material_list" 2>/dev/null || echo "000")
        if [ "$code" = "200" ] || [ "$code" = "500" ]; then
            log_success "后端 API 就绪 (HTTP=$code)"
            return 0
        fi
        printf "  尝试 %d/%d...\r" $attempt $max_attempts
        sleep 1
        attempt=$((attempt + 1))
    done
    echo ""
    log_warn "后端健康检查超时，但可能仍在启动中"
    return 1
}

health_check_pprof() {
    local code
    code=$(curl_local -s -o /dev/null -w '%{http_code}' "http://$HEALTH_HOST:$PPROF_PORT/debug/pprof/" 2>/dev/null || echo "000")
    if [ "$code" = "200" ]; then
        log_success "pprof 就绪 (端口 $PPROF_PORT)"
    else
        log_warn "pprof 未就绪 (HTTP=$code)，仅 Warn 级别，不影响主服务"
    fi
}

health_check_frontend() {
    local max_attempts=20
    local attempt=1
    log_info "等待前端 Vite 就绪 (端口 $FRONTEND_PORT)..."
    while [ $attempt -le $max_attempts ]; do
        local code
        code=$(curl_local -s -o /dev/null -w '%{http_code}' "http://$HEALTH_HOST:$FRONTEND_PORT/" 2>/dev/null || echo "000")
        if [ "$code" = "200" ]; then
            log_success "前端就绪 (http://${FRONTEND_HOST}:$FRONTEND_PORT)"
            return 0
        fi
        printf "  尝试 %d/%d...\r" $attempt $max_attempts
        sleep 1
        attempt=$((attempt + 1))
    done
    echo ""
    log_warn "前端健康检查超时，Vite 可能仍在编译中"
    return 1
}

# 双 fork 启动 bin/snow <子命令>；环境变量：PROJECT_ROOT SNOW_CMD SNOW_LOG SNOW_PORT [额外 env 已 export]
daemonize_snow_cmd() {
    python3 - <<'PY'
import os, sys, time, subprocess
from pathlib import Path

root = Path(os.environ["PROJECT_ROOT"])
bin_path = root / "bin" / "snow"
log_path = Path(os.environ["SNOW_LOG"])
cmd = os.environ["SNOW_CMD"]
port = os.environ["SNOW_PORT"]
env = os.environ.copy()

if os.fork() == 0:
    os.setsid()
    if os.fork() == 0:
        os.chdir(root)
        log_path.parent.mkdir(parents=True, exist_ok=True)
        with open(log_path, "a", encoding="utf-8") as log:
            os.dup2(log.fileno(), 1)
            os.dup2(log.fileno(), 2)
        os.execve(str(bin_path), [str(bin_path), cmd], env)
    os._exit(0)

pid = ""
for _ in range(50):
    time.sleep(0.1)
    try:
        out = subprocess.check_output(["lsof", "-ti", f":{port}"], text=True).strip()
        if out:
            pid = out.splitlines()[0]
            break
    except Exception:
        pass
if not pid:
    sys.stderr.write(f"failed to resolve pid for {cmd} on :{port}\n")
    sys.exit(1)
print(pid)
PY
}

# 双 fork + setsid 启动 Vite；环境变量：FE_DIR FE_LOG FE_PORT FE_HOST
# 与终端会话完全脱离，脚本退出后进程仍存活。继承当前 shell 里已 export 的 VITE_* 等变量。
daemonize_npm_dev() {
    python3 - <<'PY'
import os, sys, time, subprocess, shutil
from pathlib import Path

fe_dir = Path(os.environ["FE_DIR"])
log_path = Path(os.environ["FE_LOG"])
port = os.environ["FE_PORT"]
host = os.environ.get("FE_HOST", "0.0.0.0")
npm = shutil.which("npm")
if not npm:
    sys.stderr.write("npm not found in PATH\n")
    sys.exit(1)

env = os.environ.copy()
# 本地健康检查与浏览器访问不应被本机代理劫持
for k in ("http_proxy", "https_proxy", "HTTP_PROXY", "HTTPS_PROXY", "ALL_PROXY", "all_proxy"):
    env.pop(k, None)
env["NO_PROXY"] = env.get("NO_PROXY", "127.0.0.1,localhost,0.0.0.0")
env["no_proxy"] = env.get("no_proxy", env["NO_PROXY"])

argv = [npm, "run", "dev", "--", "--host", host, "--port", port, "--strictPort"]

if os.fork() == 0:
    os.setsid()
    if os.fork() == 0:
        os.chdir(fe_dir)
        log_path.parent.mkdir(parents=True, exist_ok=True)
        # 截断旧日志，便于核对本次启动
        with open(log_path, "w", encoding="utf-8") as log:
            os.dup2(log.fileno(), 1)
            os.dup2(log.fileno(), 2)
        os.execve(npm, argv, env)
    os._exit(0)

pid = ""
for _ in range(80):
    time.sleep(0.1)
    try:
        out = subprocess.check_output(["lsof", "-ti", f":{port}"], text=True).strip()
        if out:
            pid = out.splitlines()[0]
            break
    except Exception:
        pass
if not pid:
    # 附带日志尾部，方便排障
    try:
        tail = log_path.read_text(encoding="utf-8", errors="replace")[-800:]
    except Exception:
        tail = ""
    sys.stderr.write(f"failed to resolve vite pid on :{port}\n{tail}\n")
    sys.exit(1)
print(pid)
PY
}

health_check_drama_walker_be() {
    local max_attempts=15
    local attempt=1
    log_info "等待 drama_walker API 就绪 (端口 $DRAMA_WALKER_BE_PORT)..."
    while [ $attempt -le $max_attempts ]; do
        local code
        code=$(curl_local -s -o /dev/null -w '%{http_code}' "http://$HEALTH_HOST:$DRAMA_WALKER_BE_PORT/drama_walker/health" 2>/dev/null || echo "000")
        if [ "$code" = "200" ]; then
            log_success "drama_walker API 就绪 (HTTP=$code)"
            return 0
        fi
        printf "  尝试 %d/%d...\r" $attempt $max_attempts
        sleep 1
        attempt=$((attempt + 1))
    done
    echo ""
    log_warn "drama_walker API 健康检查超时"
    return 1
}

health_check_drama_walker_fe() {
    local max_attempts=20
    local attempt=1
    log_info "等待 drama_walker 前端就绪 (端口 $DRAMA_WALKER_FE_PORT)..."
    while [ $attempt -le $max_attempts ]; do
        local code
        code=$(curl_local -s -o /dev/null -w '%{http_code}' "http://$HEALTH_HOST:$DRAMA_WALKER_FE_PORT/" 2>/dev/null || echo "000")
        if [ "$code" = "200" ]; then
            log_success "drama_walker 前端就绪 (http://${FRONTEND_HOST}:$DRAMA_WALKER_FE_PORT)"
            return 0
        fi
        printf "  尝试 %d/%d...\r" $attempt $max_attempts
        sleep 1
        attempt=$((attempt + 1))
    done
    echo ""
    log_warn "drama_walker 前端健康检查超时，Vite 可能仍在编译中"
    return 1
}


health_check_drama_operations_be() {
    local max_attempts=15
    local attempt=1
    log_info "等待 drama_operations API 就绪 (端口 $DRAMA_OPS_BE_PORT)..."
    while [ $attempt -le $max_attempts ]; do
        local code
        code=$(curl_local -s -o /dev/null -w '%{http_code}' "http://$HEALTH_HOST:$DRAMA_OPS_BE_PORT/health" 2>/dev/null || echo "000")
        if [ "$code" = "200" ]; then
            log_success "drama_operations API 就绪 (HTTP=$code)"
            return 0
        fi
        printf "  尝试 %d/%d...\r" $attempt $max_attempts
        sleep 1
        attempt=$((attempt + 1))
    done
    echo ""
    log_warn "drama_operations API 健康检查超时"
    return 1
}

health_check_drama_operations_fe() {
    local max_attempts=20
    local attempt=1
    log_info "等待 drama_operations 前端就绪 (端口 $DRAMA_OPS_FE_PORT)..."
    while [ $attempt -le $max_attempts ]; do
        local code
        code=$(curl_local -s -o /dev/null -w '%{http_code}' "http://$HEALTH_HOST:$DRAMA_OPS_FE_PORT/" 2>/dev/null || echo "000")
        if [ "$code" = "200" ]; then
            log_success "drama_operations 前端就绪 (http://${FRONTEND_HOST}:$DRAMA_OPS_FE_PORT)"
            return 0
        fi
        printf "  尝试 %d/%d...\r" $attempt $max_attempts
        sleep 1
        attempt=$((attempt + 1))
    done
    echo ""
    log_warn "drama_operations 前端健康检查超时，Vite 可能仍在编译中"
    return 1
}

start_backend() {
    local rebuild_flag=$1
    log_info "========== 启动后端 snow =========="

    if check_port $BACKEND_PORT; then
        local existing_pid
        existing_pid=$(get_pid_by_port $BACKEND_PORT)
        log_warn "后端已在运行 (PID=$existing_pid, 端口 $BACKEND_PORT)"
        if [ "$2" = "--restart" ]; then
            log_info "--restart 参数，先停止现有进程..."
            stop_backend
        else
            health_check_backend
            health_check_pprof
            return 0
        fi
    fi

    ensure_backend_binary "$rebuild_flag"

    log_info "启动后端 snow httpserver，监听 ${BACKEND_HOST}:${BACKEND_PORT}..."
    cd "$PROJECT_ROOT"
    stripe_env=""
    if [ -f "$PROJECT_ROOT/.stripe.env" ]; then
        stripe_env="$PROJECT_ROOT/.stripe.env"
    elif [ -f "$PROJECT_ROOT/back_end/.stripe.env" ]; then
        stripe_env="$PROJECT_ROOT/back_end/.stripe.env"
    fi
    if [ -n "$stripe_env" ]; then
        set -a
        # shellcheck disable=SC1091
        . "$stripe_env"
        set +a
    fi
    export STRIPE_SANDBOX_NAME="${STRIPE_SANDBOX_NAME:-snow tech sandbox}"
    export SNOW_LISTEN_ADDR="${BACKEND_HOST}:${BACKEND_PORT}"
    export PROJECT_ROOT
    export SNOW_CMD=httpserver
    export SNOW_LOG="$BACKEND_LOG"
    export SNOW_PORT="$BACKEND_PORT"
    local backend_pid
    backend_pid=$(daemonize_snow_cmd)
    save_pid "$BACKEND_PID_FILE" "$backend_pid"
    log_info "后端进程已启动 (PID=$backend_pid, detached)"
    log_info "后端日志: $BACKEND_LOG"

    health_check_backend
    health_check_pprof
}

start_frontend() {
    log_info "========== 启动前端 Snow World (Vite) =========="

    if check_port $FRONTEND_PORT; then
        local existing_pid
        existing_pid=$(get_pid_by_port $FRONTEND_PORT)
        log_warn "前端已在运行 (PID=$existing_pid, 端口 $FRONTEND_PORT)"
        if [ "$1" = "--restart" ]; then
            log_info "--restart 参数，先停止现有进程..."
            stop_frontend
        else
            health_check_frontend
            return 0
        fi
    fi

    if [ ! -d "$FRONTEND_DIR/node_modules" ]; then
        log_warn "未检测到 node_modules，先执行 npm install..."
        cd "$FRONTEND_DIR"
        npm install
    fi

    log_info "启动前端 Vite（后台脱离终端），监听 ${FRONTEND_HOST}:${FRONTEND_PORT}..."
    export FE_DIR="$FRONTEND_DIR"
    export FE_LOG="$FRONTEND_LOG"
    export FE_PORT="$FRONTEND_PORT"
    export FE_HOST="$FRONTEND_HOST"
    local frontend_pid
    frontend_pid=$(daemonize_npm_dev)
    save_pid "$FRONTEND_PID_FILE" "$frontend_pid"
    log_info "前端已启动 (PID=$frontend_pid, detached)"
    log_info "前端日志: $FRONTEND_LOG"

    health_check_frontend
}

start_drama_walker_backend() {
    local rebuild_flag=$1
    log_info "========== 启动 drama_walker API =========="

    if check_port $DRAMA_WALKER_BE_PORT; then
        local existing_pid
        existing_pid=$(get_pid_by_port $DRAMA_WALKER_BE_PORT)
        log_warn "drama_walker API 已在运行 (PID=$existing_pid, 端口 $DRAMA_WALKER_BE_PORT)"
        if [ "$2" = "--restart" ]; then
            log_info "--restart 参数，先停止现有进程..."
            stop_drama_walker_backend
        else
            health_check_drama_walker_be
            return 0
        fi
    fi

    ensure_backend_binary "$rebuild_flag"

    log_info "启动 drama_walker，监听 ${BACKEND_HOST}:${DRAMA_WALKER_BE_PORT}..."
    cd "$PROJECT_ROOT"
    export PROJECT_ROOT
    export DRAMA_WALKER_LISTEN_ADDR="${BACKEND_HOST}:${DRAMA_WALKER_BE_PORT}"
    load_google_oauth_env
    export DRAMA_WALKER_GOOGLE_TEST_TOKEN="${DRAMA_WALKER_GOOGLE_TEST_TOKEN:-on}"
    export SNOW_CMD=drama_walker
    export SNOW_LOG="$DRAMA_WALKER_BE_LOG"
    export SNOW_PORT="$DRAMA_WALKER_BE_PORT"
    local ch_pid
    ch_pid=$(daemonize_snow_cmd)
    save_pid "$DRAMA_WALKER_BE_PID_FILE" "$ch_pid"
    log_info "drama_walker API 已启动 (PID=$ch_pid, detached)"
    log_info "drama_walker 日志: $DRAMA_WALKER_BE_LOG"

    health_check_drama_walker_be
}

health_check_drama_maker_be() {
    local max_attempts=15
    local attempt=1
    log_info "等待 drama_maker API 就绪 (端口 $DRAMA_MAKER_BE_PORT)..."
    while [ $attempt -le $max_attempts ]; do
        local code
        code=$(curl_local -s -o /dev/null -w '%{http_code}' "http://$HEALTH_HOST:$DRAMA_MAKER_BE_PORT/health" 2>/dev/null || echo "000")
        if [ "$code" = "200" ]; then
            log_success "drama_maker API 就绪 (HTTP=$code)"
            return 0
        fi
        printf "  尝试 %d/%d...\r" $attempt $max_attempts
        sleep 1
        attempt=$((attempt + 1))
    done
    echo ""
    log_warn "drama_maker API 健康检查超时"
    return 1
}

health_check_drama_seller_be() {
    local max_attempts=15
    local attempt=1
    log_info "等待 drama_seller API 就绪 (端口 $DRAMA_SELLER_BE_PORT)..."
    while [ $attempt -le $max_attempts ]; do
        local code
        code=$(curl_local -s -o /dev/null -w '%{http_code}' "http://$HEALTH_HOST:$DRAMA_SELLER_BE_PORT/health" 2>/dev/null || echo "000")
        if [ "$code" = "200" ]; then
            log_success "drama_seller API 就绪 (HTTP=$code)"
            return 0
        fi
        printf "  尝试 %d/%d...\r" $attempt $max_attempts
        sleep 1
        attempt=$((attempt + 1))
    done
    echo ""
    log_warn "drama_seller API 健康检查超时"
    return 1
}

start_drama_maker_backend() {
    local rebuild_flag=$1
    log_info "========== 启动 drama_maker API =========="

    if check_port $DRAMA_MAKER_BE_PORT; then
        local existing_pid
        existing_pid=$(get_pid_by_port $DRAMA_MAKER_BE_PORT)
        log_warn "drama_maker API 已在运行 (PID=$existing_pid, 端口 $DRAMA_MAKER_BE_PORT)"
        if [ "$2" = "--restart" ]; then
            log_info "--restart 参数，先停止现有进程..."
            stop_drama_maker_backend
        else
            health_check_drama_maker_be
            return 0
        fi
    fi

    ensure_backend_binary "$rebuild_flag"

    log_info "启动 drama_maker，监听 ${BACKEND_HOST}:${DRAMA_MAKER_BE_PORT}..."
    cd "$PROJECT_ROOT"
    export PROJECT_ROOT
    export DRAMA_MAKER_LISTEN_ADDR="${BACKEND_HOST}:${DRAMA_MAKER_BE_PORT}"
    export SNOW_CMD=drama_maker
    export SNOW_LOG="$DRAMA_MAKER_BE_LOG"
    export SNOW_PORT="$DRAMA_MAKER_BE_PORT"
    local ch_pid
    ch_pid=$(daemonize_snow_cmd)
    save_pid "$DRAMA_MAKER_BE_PID_FILE" "$ch_pid"
    log_info "drama_maker API 已启动 (PID=$ch_pid, detached)"
    log_info "drama_maker 日志: $DRAMA_MAKER_BE_LOG"

    health_check_drama_maker_be
}

start_drama_seller_backend() {
    local rebuild_flag=$1
    log_info "========== 启动 drama_seller API =========="

    if check_port $DRAMA_SELLER_BE_PORT; then
        local existing_pid
        existing_pid=$(get_pid_by_port $DRAMA_SELLER_BE_PORT)
        log_warn "drama_seller API 已在运行 (PID=$existing_pid, 端口 $DRAMA_SELLER_BE_PORT)"
        if [ "$2" = "--restart" ]; then
            log_info "--restart 参数，先停止现有进程..."
            stop_drama_seller_backend
        else
            health_check_drama_seller_be
            return 0
        fi
    fi

    ensure_backend_binary "$rebuild_flag"

    log_info "启动 drama_seller，监听 ${BACKEND_HOST}:${DRAMA_SELLER_BE_PORT}..."
    cd "$PROJECT_ROOT"
    export PROJECT_ROOT
    export DRAMA_SELLER_LISTEN_ADDR="${BACKEND_HOST}:${DRAMA_SELLER_BE_PORT}"
    export SNOW_CMD=drama_seller
    export SNOW_LOG="$DRAMA_SELLER_BE_LOG"
    export SNOW_PORT="$DRAMA_SELLER_BE_PORT"
    local ch_pid
    ch_pid=$(daemonize_snow_cmd)
    save_pid "$DRAMA_SELLER_BE_PID_FILE" "$ch_pid"
    log_info "drama_seller API 已启动 (PID=$ch_pid, detached)"
    log_info "drama_seller 日志: $DRAMA_SELLER_BE_LOG"

    health_check_drama_seller_be
}

start_drama_walker_frontend() {
    log_info "========== 启动 drama_walker 前端 (Vite) =========="

    if check_port $DRAMA_WALKER_FE_PORT; then
        local existing_pid
        existing_pid=$(get_pid_by_port $DRAMA_WALKER_FE_PORT)
        log_warn "drama_walker 前端已在运行 (PID=$existing_pid, 端口 $DRAMA_WALKER_FE_PORT)"
        if [ "$1" = "--restart" ]; then
            log_info "--restart 参数，先停止现有进程..."
            stop_drama_walker_frontend
        else
            health_check_drama_walker_fe
            return 0
        fi
    fi

    if [ ! -d "$DRAMA_WALKER_FE_DIR/node_modules" ]; then
        log_warn "未检测到 drama_walker/node_modules，先执行 npm install..."
        cd "$DRAMA_WALKER_FE_DIR"
        npm install
    fi

    log_info "启动 drama_walker Vite（后台脱离终端），监听 ${FRONTEND_HOST}:${DRAMA_WALKER_FE_PORT}..."
    load_google_oauth_env
    export FE_DIR="$DRAMA_WALKER_FE_DIR"
    export FE_LOG="$DRAMA_WALKER_FE_LOG"
    export FE_PORT="$DRAMA_WALKER_FE_PORT"
    export FE_HOST="$FRONTEND_HOST"
    local fe_pid
    fe_pid=$(daemonize_npm_dev)
    save_pid "$DRAMA_WALKER_FE_PID_FILE" "$fe_pid"
    log_info "drama_walker 前端已启动 (PID=$fe_pid, detached)"
    log_info "drama_walker 前端日志: $DRAMA_WALKER_FE_LOG"

    health_check_drama_walker_fe
}

stop_backend() {
    log_info "停止后端 snow..."
    local pid
    pid=$(read_pid "$BACKEND_PID_FILE")
    if [ -z "$pid" ]; then
        pid=$(get_pid_by_port $BACKEND_PORT)
    fi
    kill_pid "$pid" "后端 snow"
    rm -f "$BACKEND_PID_FILE"

    local pprof_pid
    pprof_pid=$(get_pid_by_port $PPROF_PORT)
    if [ -n "$pprof_pid" ] && [ "$pprof_pid" != "$pid" ]; then
        kill_pid "$pprof_pid" "pprof"
    fi
}

stop_frontend() {
    log_info "停止前端 Vite..."
    kill_port "$FRONTEND_PORT" "前端 Vite"
    rm -f "$FRONTEND_PID_FILE"
}

stop_drama_walker_backend() {
    log_info "停止 drama_walker API..."
    local pid
    pid=$(read_pid "$DRAMA_WALKER_BE_PID_FILE")
    if [ -z "$pid" ]; then
        pid=$(get_pid_by_port $DRAMA_WALKER_BE_PORT)
    fi
    kill_pid "$pid" "drama_walker API"
    rm -f "$DRAMA_WALKER_BE_PID_FILE"
}

stop_drama_maker_backend() {
    log_info "停止 drama_maker API..."
    local pid
    pid=$(read_pid "$DRAMA_MAKER_BE_PID_FILE")
    if [ -z "$pid" ]; then
        pid=$(get_pid_by_port $DRAMA_MAKER_BE_PORT)
    fi
    kill_pid "$pid" "drama_maker API"
    rm -f "$DRAMA_MAKER_BE_PID_FILE"
}

stop_drama_seller_backend() {
    log_info "停止 drama_seller API..."
    local pid
    pid=$(read_pid "$DRAMA_SELLER_BE_PID_FILE")
    if [ -z "$pid" ]; then
        pid=$(get_pid_by_port $DRAMA_SELLER_BE_PORT)
    fi
    kill_pid "$pid" "drama_seller API"
    rm -f "$DRAMA_SELLER_BE_PID_FILE"
}

stop_drama_walker_frontend() {
    log_info "停止 drama_walker 前端..."
    kill_port "$DRAMA_WALKER_FE_PORT" "drama_walker 前端"
    rm -f "$DRAMA_WALKER_FE_PID_FILE"
}


start_drama_operations_backend() {
    local rebuild_flag=$1
    log_info "========== 启动 drama_operations API =========="

    if check_port $DRAMA_OPS_BE_PORT; then
        local existing_pid
        existing_pid=$(get_pid_by_port $DRAMA_OPS_BE_PORT)
        log_warn "drama_operations API 已在运行 (PID=$existing_pid, 端口 $DRAMA_OPS_BE_PORT)"
        if [ "$2" = "--restart" ]; then
            log_info "--restart 参数，先停止现有进程..."
            stop_drama_operations_backend
        else
            health_check_drama_operations_be
            return 0
        fi
    fi

    ensure_backend_binary "$rebuild_flag"

    log_info "启动 drama_operations，监听 ${BACKEND_HOST}:${DRAMA_OPS_BE_PORT}..."
    cd "$PROJECT_ROOT"
    export PROJECT_ROOT
    export DRAMA_OPERATIONS_LISTEN_ADDR="${BACKEND_HOST}:${DRAMA_OPS_BE_PORT}"
    export SNOW_CMD=drama_operations
    export SNOW_LOG="$DRAMA_OPS_BE_LOG"
    export SNOW_PORT="$DRAMA_OPS_BE_PORT"
    local ch_pid
    ch_pid=$(daemonize_snow_cmd)
    save_pid "$DRAMA_OPS_BE_PID_FILE" "$ch_pid"
    log_info "drama_operations API 已启动 (PID=$ch_pid, detached)"
    log_info "drama_operations 日志: $DRAMA_OPS_BE_LOG"

    health_check_drama_operations_be
}

start_drama_operations_frontend() {
    local restart_flag=$2
    log_info "========== 启动 drama_operations 前端 (Vite) =========="
    if check_port $DRAMA_OPS_FE_PORT; then
        local existing_pid
        existing_pid=$(get_pid_by_port $DRAMA_OPS_FE_PORT)
        log_warn "drama_operations 前端已在运行 (PID=$existing_pid, 端口 $DRAMA_OPS_FE_PORT)"
        if [ "$1" = "--restart" ] || [ "$restart_flag" = "--restart" ]; then
            stop_drama_operations_frontend
        else
            health_check_drama_operations_fe
            return 0
        fi
    fi
    if [ ! -d "$DRAMA_OPS_FE_DIR/node_modules" ]; then
        log_warn "未检测到 drama_operations/node_modules，先执行 npm install..."
        cd "$DRAMA_OPS_FE_DIR"
        npm install
    fi
    log_info "启动 drama_operations Vite（后台脱离终端），监听 ${FRONTEND_HOST}:${DRAMA_OPS_FE_PORT}..."
    export FE_DIR="$DRAMA_OPS_FE_DIR"
    export FE_LOG="$DRAMA_OPS_FE_LOG"
    export FE_PORT="$DRAMA_OPS_FE_PORT"
    export FE_HOST="$FRONTEND_HOST"
    local fe_pid
    fe_pid=$(daemonize_npm_dev)
    save_pid "$DRAMA_OPS_FE_PID_FILE" "$fe_pid"
    log_info "drama_operations 前端已启动 (PID=$fe_pid, detached)"
    health_check_drama_operations_fe
}


stop_drama_operations_backend() {
    log_info "停止 drama_operations API..."
    local pid
    pid=$(read_pid "$DRAMA_OPS_BE_PID_FILE")
    if [ -z "$pid" ]; then
        pid=$(get_pid_by_port $DRAMA_OPS_BE_PORT)
    fi
    kill_pid "$pid" "drama_operations API"
    rm -f "$DRAMA_OPS_BE_PID_FILE"
}

stop_drama_operations_frontend() {
    log_info "停止 drama_operations 前端..."
    kill_port "$DRAMA_OPS_FE_PORT" "drama_operations 前端"
    rm -f "$DRAMA_OPS_FE_PID_FILE"
}

stop_all() {
    log_info "========== 停止所有服务 =========="
    stop_backend
    stop_frontend
    stop_drama_walker_backend
    stop_drama_maker_backend
    stop_drama_seller_backend
    stop_drama_operations_backend
    stop_drama_walker_frontend
    stop_drama_operations_frontend
    log_success "所有服务已停止"
}

status_all() {
    log_info "========== 服务状态 =========="
    echo ""
    printf "%-15s %-10s %-10s %-50s\n" "服务" "端口" "状态" "PID/说明"
    printf "%-15s %-10s %-10s %-50s\n" "---" "---" "---" "---"

    if check_port $BACKEND_PORT; then
        local pid
        pid=$(get_pid_by_port $BACKEND_PORT)
        printf "%-15s %-10s ${GREEN}%-10s${NC} %-50s\n" "后端 API" "$BACKEND_PORT" "运行中" "PID=$pid"
    else
        printf "%-15s %-10s ${RED}%-10s${NC} %-50s\n" "后端 API" "$BACKEND_PORT" "已停止" ""
    fi

    if check_port $PPROF_PORT; then
        local pid
        pid=$(get_pid_by_port $PPROF_PORT)
        printf "%-15s %-10s ${GREEN}%-10s${NC} %-50s\n" "pprof" "$PPROF_PORT" "运行中" "PID=$pid"
    else
        printf "%-15s %-10s ${YELLOW}%-10s${NC} %-50s\n" "pprof" "$PPROF_PORT" "未启用" "允许失败"
    fi

    if check_port $FRONTEND_PORT; then
        local pid
        pid=$(get_pid_by_port $FRONTEND_PORT)
        printf "%-15s %-10s ${GREEN}%-10s${NC} %-50s\n" "前端 Vite" "$FRONTEND_PORT" "运行中" "PID=$pid"
    else
        printf "%-15s %-10s ${RED}%-10s${NC} %-50s\n" "前端 Vite" "$FRONTEND_PORT" "已停止" ""
    fi

    if check_port $DRAMA_WALKER_BE_PORT; then
        local pid
        pid=$(get_pid_by_port $DRAMA_WALKER_BE_PORT)
        printf "%-15s %-10s ${GREEN}%-10s${NC} %-50s\n" "drama_walker" "$DRAMA_WALKER_BE_PORT" "运行中" "PID=$pid"
    else
        printf "%-15s %-10s ${RED}%-10s${NC} %-50s\n" "drama_walker" "$DRAMA_WALKER_BE_PORT" "已停止" ""
    fi

    if check_port $DRAMA_MAKER_BE_PORT; then
        local pid
        pid=$(get_pid_by_port $DRAMA_MAKER_BE_PORT)
        printf "%-15s %-10s ${GREEN}%-10s${NC} %-50s\n" "drama_maker" "$DRAMA_MAKER_BE_PORT" "运行中" "PID=$pid"
    else
        printf "%-15s %-10s ${RED}%-10s${NC} %-50s\n" "drama_maker" "$DRAMA_MAKER_BE_PORT" "已停止" ""
    fi

    if check_port $DRAMA_SELLER_BE_PORT; then
        local pid
        pid=$(get_pid_by_port $DRAMA_SELLER_BE_PORT)
        printf "%-15s %-10s ${GREEN}%-10s${NC} %-50s\n" "drama_seller" "$DRAMA_SELLER_BE_PORT" "运行中" "PID=$pid"
    else
        printf "%-15s %-10s ${RED}%-10s${NC} %-50s\n" "drama_seller" "$DRAMA_SELLER_BE_PORT" "已停止" ""
    fi

    if check_port $DRAMA_OPS_BE_PORT; then
        local pid
        pid=$(get_pid_by_port $DRAMA_OPS_BE_PORT)
        printf "%-15s %-10s ${GREEN}%-10s${NC} %-50s\n" "drama_ops API" "$DRAMA_OPS_BE_PORT" "运行中" "PID=$pid"
    else
        printf "%-15s %-10s ${RED}%-10s${NC} %-50s\n" "drama_ops API" "$DRAMA_OPS_BE_PORT" "已停止" ""
    fi

    if check_port $DRAMA_WALKER_FE_PORT; then
        local pid
        pid=$(get_pid_by_port $DRAMA_WALKER_FE_PORT)
        printf "%-15s %-10s ${GREEN}%-10s${NC} %-50s\n" "Walker FE" "$DRAMA_WALKER_FE_PORT" "运行中" "PID=$pid"
    else
        printf "%-15s %-10s ${RED}%-10s${NC} %-50s\n" "Walker FE" "$DRAMA_WALKER_FE_PORT" "已停止" ""
    fi

    if check_port $DRAMA_OPS_FE_PORT; then
        local pid
        pid=$(get_pid_by_port $DRAMA_OPS_FE_PORT)
        printf "%-15s %-10s ${GREEN}%-10s${NC} %-50s\n" "Ops FE" "$DRAMA_OPS_FE_PORT" "运行中" "PID=$pid"
    else
        printf "%-15s %-10s ${RED}%-10s${NC} %-50s\n" "Ops FE" "$DRAMA_OPS_FE_PORT" "已停止" ""
    fi

    echo ""
    echo "日志文件:"
    echo "  后端: $BACKEND_LOG"
    echo "  前端: $FRONTEND_LOG"
    echo "  drama_walker API: $DRAMA_WALKER_BE_LOG"
    echo "  drama_maker API: $DRAMA_MAKER_BE_LOG"
    echo "  drama_seller API: $DRAMA_SELLER_BE_LOG"
    echo "  drama_walker 前端: $DRAMA_WALKER_FE_LOG"
    echo ""
    local lan_ip
    lan_ip=$(detect_lan_ip)
    echo "监听地址: ${BACKEND_HOST} / ${FRONTEND_HOST}（全网卡）"
    echo "快速访问:"
    echo "  前端首页: http://${FRONTEND_HOST}:$FRONTEND_PORT/"
    echo "  素材页面: http://${FRONTEND_HOST}:$FRONTEND_PORT/tools/material"
    echo "  drama_walker FE: http://${FRONTEND_HOST}:$DRAMA_WALKER_FE_PORT/"
    echo "  后端 API: http://${BACKEND_HOST}:$BACKEND_PORT/snow/get_material_list"
    echo "  drama_walker API: http://${BACKEND_HOST}:$DRAMA_WALKER_BE_PORT/drama_walker/health"
    echo "  drama_maker API: http://${BACKEND_HOST}:$DRAMA_MAKER_BE_PORT/health"
    echo "  drama_seller API: http://${BACKEND_HOST}:$DRAMA_SELLER_BE_PORT/health"
    echo "  pprof:    http://${BACKEND_HOST}:$PPROF_PORT/debug/pprof/"
    if [ "$lan_ip" != "$HEALTH_HOST" ] && [ "$lan_ip" != "$FRONTEND_HOST" ]; then
        echo "局域网:"
        echo "  前端: http://${lan_ip}:$FRONTEND_PORT/"
        echo "  drama_walker FE: http://${lan_ip}:$DRAMA_WALKER_FE_PORT/"
        echo "  后端: http://${lan_ip}:$BACKEND_PORT/snow/get_material_list"
        echo "  drama_walker API: http://${lan_ip}:$DRAMA_WALKER_BE_PORT/drama_walker/health"
        echo "  drama_maker API: http://${lan_ip}:$DRAMA_MAKER_BE_PORT/health"
        echo "  drama_seller API: http://${lan_ip}:$DRAMA_SELLER_BE_PORT/health"
    fi
}

show_help() {
    cat <<EOF
用法: $0 <命令> [选项]

命令:
  start       启动所有服务 (snow + drama_walker/maker/seller + drama_walker 前端)
  start-be    仅启动 snow 后端
  start-fe    仅启动 snow 前端
  start-ch    仅启动 drama_walker API + drama_walker 前端
  stop        停止所有服务
  stop-be     仅停止 snow 后端
  stop-fe     仅停止 snow 前端
  stop-ch     仅停止 drama_walker + drama_walker 前端
  restart     重启所有服务 (停止 → 启动)
  status      查看所有服务状态
  health      执行健康检查
  doctor      环境自检（Go/Node 版本、端口占用、配置文件、脚本权限），不启停服务
  rebuild     强制重新构建后端并启动
  logs [be|fe|ch-be|ch-fe|maker|seller]  查看日志

选项:
  --rebuild   启动时强制重新构建后端
  --restart   若服务已运行则先停止再启动
  -h, --help  显示此帮助信息

示例:
  $0 start                    # 一键启动全部
  $0 start --rebuild          # 启动前强制重新构建后端
  $0 start-ch                 # 只启 drama_walker API + 用户端 FE
  $0 restart                  # 重启所有服务
  $0 status                   # 查看运行状态
  $0 logs ch-fe               # 查看 drama_walker 前端日志
  $0 stop                     # 停止所有服务
EOF
}

follow_logs() {
    local target=$1
    if [ "$target" = "be" ]; then
        log_info "查看后端日志 (Ctrl+C 退出): $BACKEND_LOG"
        tail -f "$BACKEND_LOG"
    elif [ "$target" = "fe" ]; then
        log_info "查看前端日志 (Ctrl+C 退出): $FRONTEND_LOG"
        tail -f "$FRONTEND_LOG"
    elif [ "$target" = "ch-be" ]; then
        log_info "查看 drama_walker API 日志 (Ctrl+C 退出): $DRAMA_WALKER_BE_LOG"
        tail -f "$DRAMA_WALKER_BE_LOG"
    elif [ "$target" = "ch-fe" ]; then
        log_info "查看 drama_walker 前端日志 (Ctrl+C 退出): $DRAMA_WALKER_FE_LOG"
        tail -f "$DRAMA_WALKER_FE_LOG"
    elif [ "$target" = "maker" ]; then
        log_info "查看 drama_maker API 日志 (Ctrl+C 退出): $DRAMA_MAKER_BE_LOG"
        tail -f "$DRAMA_MAKER_BE_LOG"
    elif [ "$target" = "seller" ]; then
        log_info "查看 drama_seller API 日志 (Ctrl+C 退出): $DRAMA_SELLER_BE_LOG"
        tail -f "$DRAMA_SELLER_BE_LOG"
    else
        log_info "最近日志摘要（Ctrl+C 退出跟踪请指定 be|fe|ch-be|ch-fe|maker|seller）"
        echo "===== snow 后端 ====="
        tail -n 5 "$BACKEND_LOG" 2>/dev/null || echo "(暂无日志)"
        echo ""
        echo "===== snow 前端 ====="
        tail -n 5 "$FRONTEND_LOG" 2>/dev/null || echo "(暂无日志)"
        echo ""
        echo "===== drama_walker API ====="
        tail -n 5 "$DRAMA_WALKER_BE_LOG" 2>/dev/null || echo "(暂无日志)"
        echo ""
        echo "===== drama_maker API ====="
        tail -n 5 "$DRAMA_MAKER_BE_LOG" 2>/dev/null || echo "(暂无日志)"
        echo ""
        echo "===== drama_seller API ====="
        tail -n 5 "$DRAMA_SELLER_BE_LOG" 2>/dev/null || echo "(暂无日志)"
        echo ""
        echo "===== drama_walker 前端 ====="
        tail -n 5 "$DRAMA_WALKER_FE_LOG" 2>/dev/null || echo "(暂无日志)"
        echo ""
        log_warn "实时跟踪: $0 logs be|fe|ch-be|ch-fe|maker|seller"
    fi
}

run_health_check() {
    log_info "========== 健康检查 =========="
    health_check_backend || true
    health_check_pprof || true
    health_check_frontend || true
    health_check_drama_walker_be || true
    health_check_drama_maker_be || true
    health_check_drama_seller_be || true
    health_check_drama_operations_be || true
    health_check_drama_walker_fe || true
    health_check_drama_operations_fe || true
    log_success "健康检查完成"
}

NODE_MIN_MAJOR=18
DOCTOR_PASS=0
DOCTOR_FAIL=0

doctor_pass() { echo "[PASS] $1"; DOCTOR_PASS=$((DOCTOR_PASS + 1)); }
doctor_fail() { echo "[FAIL] $1"; DOCTOR_FAIL=$((DOCTOR_FAIL + 1)); }

# 点分版本号 a >= b 时返回 0；每段只取数字
version_ge() {
    local IFS=.
    local -a a b
    read -r -a a <<< "$1"
    read -r -a b <<< "$2"
    local i x y
    for i in 0 1 2; do
        x=$(echo "${a[$i]:-0}" | tr -cd '0-9'); x=${x:-0}
        y=$(echo "${b[$i]:-0}" | tr -cd '0-9'); y=${y:-0}
        if [ "$((10#$x))" -gt "$((10#$y))" ]; then return 0; fi
        if [ "$((10#$x))" -lt "$((10#$y))" ]; then return 1; fi
    done
    return 0
}

# 监听进程在 log/*.pid 里，或命令行、工作目录含本项目路径，算本项目服务
is_project_pid() {
    local pid=$1
    if cat "$LOG_DIR"/*.pid 2>/dev/null | grep -qx "$pid"; then return 0; fi
    if ps -o command= -p "$pid" 2>/dev/null | grep -qF "$PROJECT_ROOT"; then return 0; fi
    if lsof -a -p "$pid" -d cwd -Fn 2>/dev/null | grep -qF "n$PROJECT_ROOT"; then return 0; fi
    return 1
}

doctor_ports() {
    local port pids pid name foreign has_lsof=1
    command -v lsof >/dev/null 2>&1 || has_lsof=0
    for port in $BACKEND_PORT $PPROF_PORT $FRONTEND_PORT $DRAMA_WALKER_BE_PORT $DRAMA_MAKER_BE_PORT \
        $DRAMA_SELLER_BE_PORT $DRAMA_OPS_BE_PORT $DRAMA_WALKER_FE_PORT $DRAMA_OPS_FE_PORT; do
        if [ "$has_lsof" = 0 ]; then
            doctor_fail "端口 $port 无法检查：找不到 lsof"
            continue
        fi
        pids=$(lsof -nP -iTCP:"$port" -sTCP:LISTEN -t 2>/dev/null | sort -u || true)
        if [ -z "$pids" ]; then
            doctor_pass "端口 $port 空闲"
            continue
        fi
        foreign=""
        for pid in $pids; do
            if ! is_project_pid "$pid"; then
                name=$(ps -o comm= -p "$pid" 2>/dev/null | xargs basename 2>/dev/null || echo "?")
                foreign="$name (PID=$pid)"
                break
            fi
        done
        if [ -n "$foreign" ]; then
            doctor_fail "端口 $port 被 $foreign 占用，不是本项目服务"
        else
            doctor_pass "端口 $port 被本项目服务占用 (PID=$(echo "$pids" | tr '\n' ' ' | sed 's/ $//'))"
        fi
    done
}

run_doctor() {
    local want have node_major f
    want=$(awk '$1 == "go" { print $2; exit }' "$PROJECT_ROOT/back_end/go.mod" 2>/dev/null || true)
    if ! command -v go >/dev/null 2>&1; then
        doctor_fail "找不到 go"
    else
        have=$(go version 2>/dev/null | awk '{ print $3 }' | sed 's/^go//')
        if [ -z "$want" ]; then
            doctor_fail "back_end/go.mod 里没有 go 指令"
        elif version_ge "$have" "$want"; then
            doctor_pass "go ${have}，满足 go.mod 要求的 $want"
        else
            doctor_fail "go $have 低于 go.mod 要求的 $want"
        fi
    fi

    if ! command -v node >/dev/null 2>&1; then
        doctor_fail "找不到 node"
    else
        have=$(node -v 2>/dev/null | sed 's/^v//')
        node_major=$(echo "$have" | cut -d. -f1 | tr -cd '0-9')
        if [ "${node_major:-0}" -ge "$NODE_MIN_MAJOR" ]; then
            doctor_pass "node ${have}，不低于 $NODE_MIN_MAJOR"
        else
            doctor_fail "node $have 低于 $NODE_MIN_MAJOR"
        fi
    fi
    if command -v npm >/dev/null 2>&1; then
        doctor_pass "npm $(npm -v 2>/dev/null || echo '?')"
    else
        doctor_fail "找不到 npm"
    fi

    doctor_ports

    for f in "$PROJECT_ROOT/back_end/conf/snow.conf" "$FRONTEND_DIR/package.json" \
        "$DRAMA_WALKER_FE_DIR/package.json" "$DRAMA_OPS_FE_DIR/package.json"; do
        if [ -r "$f" ]; then
            doctor_pass "配置文件 ${f#"$PROJECT_ROOT"/} 可读"
        else
            doctor_fail "配置文件 ${f#"$PROJECT_ROOT"/} 不存在或不可读"
        fi
    done

    local self="$SCRIPT_DIR/start_all.sh"
    if [ -x "$self" ]; then
        doctor_pass "scripts/start_all.sh 有执行权限"
    else
        doctor_fail "scripts/start_all.sh 没有执行权限（chmod +x）"
    fi
    if bash -n "$self" 2>/dev/null; then
        doctor_pass "scripts/start_all.sh 语法检查通过"
    else
        doctor_fail "scripts/start_all.sh 语法检查不通过（bash -n）"
    fi
    for f in "$BIN_DIR" "$LOG_DIR"; do
        if [ -d "$f" ] && [ -w "$f" ]; then
            doctor_pass "${f#"$PROJECT_ROOT"/}/ 可写"
        else
            doctor_fail "${f#"$PROJECT_ROOT"/}/ 不存在或不可写"
        fi
    done

    echo "doctor: $DOCTOR_PASS 项通过，$DOCTOR_FAIL 项不通过"
    [ "$DOCTOR_FAIL" -eq 0 ]
}

COMMAND=${1:-start}
shift || true

case "$COMMAND" in
    start)
        start_backend "$@"
        start_frontend "$@"
        start_drama_walker_backend "$@"
        start_drama_maker_backend "$@"
        start_drama_seller_backend "$@"
        start_drama_operations_backend "$@"
        start_drama_walker_frontend "$@"
        start_drama_operations_frontend "$@"
        echo ""
        status_all
        ;;
    start-be)
        start_backend "$@"
        status_all
        ;;
    start-fe)
        start_frontend "$@"
        status_all
        ;;
    start-ch)
        start_drama_walker_backend "$@"
        start_drama_walker_frontend "$@"
        echo ""
        status_all
        ;;
    stop)
        stop_all
        ;;
    stop-be)
        stop_backend
        ;;
    stop-fe)
        stop_frontend
        ;;
    stop-ch)
        stop_drama_walker_backend
        stop_drama_walker_frontend
        ;;
    restart)
        stop_all
        sleep 1
        start_backend "$@"
        start_frontend "$@"
        start_drama_walker_backend "$@"
        start_drama_maker_backend "$@"
        start_drama_seller_backend "$@"
        start_drama_operations_backend "$@"
        start_drama_walker_frontend "$@"
        start_drama_operations_frontend "$@"
        echo ""
        status_all
        ;;
    status)
        status_all
        ;;
    health)
        run_health_check
        ;;
    doctor)
        run_doctor
        ;;
    rebuild)
        stop_backend
        stop_drama_walker_backend
        stop_drama_maker_backend
        stop_drama_seller_backend
        stop_drama_operations_backend
        build_backend
        start_backend
        start_frontend
        start_drama_walker_backend
        start_drama_maker_backend
        start_drama_seller_backend
        start_drama_operations_backend
        start_drama_walker_frontend
        start_drama_operations_frontend
        echo ""
        status_all
        ;;
    logs)
        follow_logs "$1"
        ;;
    -h|--help|help)
        show_help
        ;;
    *)
        log_error "未知命令: $COMMAND"
        echo ""
        show_help
        exit 1
        ;;
esac
