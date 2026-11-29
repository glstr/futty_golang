#!/bin/bash

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
BIN_DIR="$PROJECT_ROOT/bin"
LOG_DIR="$PROJECT_ROOT/log"
FRONTEND_DIR="$PROJECT_ROOT/front_end/snow_world"
CONTENTHUB_FE_DIR="$PROJECT_ROOT/front_end/content_hub"
BACKEND_LOG="$LOG_DIR/snow_backend.log"
FRONTEND_LOG="$LOG_DIR/snow_frontend.log"
CONTENTHUB_BE_LOG="$LOG_DIR/contenthub_backend.log"
CONTENTHUB_FE_LOG="$LOG_DIR/contenthub_frontend.log"
BACKEND_PID_FILE="$LOG_DIR/snow_backend.pid"
FRONTEND_PID_FILE="$LOG_DIR/snow_frontend.pid"
CONTENTHUB_BE_PID_FILE="$LOG_DIR/contenthub_backend.pid"
CONTENTHUB_FE_PID_FILE="$LOG_DIR/contenthub_frontend.pid"

BACKEND_PORT=8882
BACKEND_HOST=0.0.0.0
PPROF_PORT=8764
FRONTEND_PORT=5173
FRONTEND_HOST=0.0.0.0
CONTENTHUB_BE_PORT=8883
CONTENTHUB_FE_PORT=5174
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
        kill "$pid" 2>/dev/null || true
        sleep 1
        if kill -0 "$pid" 2>/dev/null; then
            log_warn "$name 未正常退出，强制终止..."
            kill -9 "$pid" 2>/dev/null || true
        fi
        log_success "$name 已停止"
    fi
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

health_check_backend() {
    local max_attempts=15
    local attempt=1
    log_info "等待后端 API 就绪 (端口 $BACKEND_PORT)..."
    while [ $attempt -le $max_attempts ]; do
        local code
        code=$(curl -s -o /dev/null -w '%{http_code}' "http://$HEALTH_HOST:$BACKEND_PORT/snow/get_material_list" 2>/dev/null || echo "000")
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
    code=$(curl -s -o /dev/null -w '%{http_code}' "http://$HEALTH_HOST:$PPROF_PORT/debug/pprof/" 2>/dev/null || echo "000")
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
        code=$(curl -s -o /dev/null -w '%{http_code}' "http://$HEALTH_HOST:$FRONTEND_PORT/" 2>/dev/null || echo "000")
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

health_check_contenthub_be() {
    local max_attempts=15
    local attempt=1
    log_info "等待 Content Hub API 就绪 (端口 $CONTENTHUB_BE_PORT)..."
    while [ $attempt -le $max_attempts ]; do
        local code
        code=$(curl --noproxy '*' -s -o /dev/null -w '%{http_code}' "http://$HEALTH_HOST:$CONTENTHUB_BE_PORT/content/health" 2>/dev/null || echo "000")
        if [ "$code" = "200" ]; then
            log_success "Content Hub API 就绪 (HTTP=$code)"
            return 0
        fi
        printf "  尝试 %d/%d...\r" $attempt $max_attempts
        sleep 1
        attempt=$((attempt + 1))
    done
    echo ""
    log_warn "Content Hub API 健康检查超时"
    return 1
}

health_check_contenthub_fe() {
    local max_attempts=20
    local attempt=1
    log_info "等待 Content Hub 前端就绪 (端口 $CONTENTHUB_FE_PORT)..."
    while [ $attempt -le $max_attempts ]; do
        local code
        code=$(curl --noproxy '*' -s -o /dev/null -w '%{http_code}' "http://$HEALTH_HOST:$CONTENTHUB_FE_PORT/" 2>/dev/null || echo "000")
        if [ "$code" = "200" ]; then
            log_success "Content Hub 前端就绪 (http://${FRONTEND_HOST}:$CONTENTHUB_FE_PORT)"
            return 0
        fi
        printf "  尝试 %d/%d...\r" $attempt $max_attempts
        sleep 1
        attempt=$((attempt + 1))
    done
    echo ""
    log_warn "Content Hub 前端健康检查超时，Vite 可能仍在编译中"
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

    log_info "启动前端 Vite，监听 ${FRONTEND_HOST}:${FRONTEND_PORT}..."
    cd "$FRONTEND_DIR"
    nohup npm run dev -- --host "$FRONTEND_HOST" --port "$FRONTEND_PORT" --strictPort >"$FRONTEND_LOG" 2>&1 &
    local frontend_pid=$!
    save_pid "$FRONTEND_PID_FILE" "$frontend_pid"
    log_info "前端进程已启动 (PID=$frontend_pid)"
    log_info "前端日志: $FRONTEND_LOG"

    health_check_frontend
}

start_contenthub_backend() {
    local rebuild_flag=$1
    log_info "========== 启动 Content Hub API =========="

    if check_port $CONTENTHUB_BE_PORT; then
        local existing_pid
        existing_pid=$(get_pid_by_port $CONTENTHUB_BE_PORT)
        log_warn "Content Hub API 已在运行 (PID=$existing_pid, 端口 $CONTENTHUB_BE_PORT)"
        if [ "$2" = "--restart" ]; then
            log_info "--restart 参数，先停止现有进程..."
            stop_contenthub_backend
        else
            health_check_contenthub_be
            return 0
        fi
    fi

    ensure_backend_binary "$rebuild_flag"

    log_info "启动 contenthub，监听 ${BACKEND_HOST}:${CONTENTHUB_BE_PORT}..."
    cd "$PROJECT_ROOT"
    export PROJECT_ROOT
    export CONTENTHUB_LISTEN_ADDR="${BACKEND_HOST}:${CONTENTHUB_BE_PORT}"
    export SNOW_CMD=contenthub
    export SNOW_LOG="$CONTENTHUB_BE_LOG"
    export SNOW_PORT="$CONTENTHUB_BE_PORT"
    local ch_pid
    ch_pid=$(daemonize_snow_cmd)
    save_pid "$CONTENTHUB_BE_PID_FILE" "$ch_pid"
    log_info "Content Hub API 已启动 (PID=$ch_pid, detached)"
    log_info "Content Hub 日志: $CONTENTHUB_BE_LOG"

    health_check_contenthub_be
}

start_contenthub_frontend() {
    log_info "========== 启动 Content Hub 前端 (Vite) =========="

    if check_port $CONTENTHUB_FE_PORT; then
        local existing_pid
        existing_pid=$(get_pid_by_port $CONTENTHUB_FE_PORT)
        log_warn "Content Hub 前端已在运行 (PID=$existing_pid, 端口 $CONTENTHUB_FE_PORT)"
        if [ "$1" = "--restart" ]; then
            log_info "--restart 参数，先停止现有进程..."
            stop_contenthub_frontend
        else
            health_check_contenthub_fe
            return 0
        fi
    fi

    if [ ! -d "$CONTENTHUB_FE_DIR/node_modules" ]; then
        log_warn "未检测到 content_hub/node_modules，先执行 npm install..."
        cd "$CONTENTHUB_FE_DIR"
        npm install
    fi

    log_info "启动 Content Hub Vite，监听 ${FRONTEND_HOST}:${CONTENTHUB_FE_PORT}..."
    cd "$CONTENTHUB_FE_DIR"
    nohup npm run dev -- --host "$FRONTEND_HOST" --port "$CONTENTHUB_FE_PORT" --strictPort >"$CONTENTHUB_FE_LOG" 2>&1 &
    local fe_pid=$!
    save_pid "$CONTENTHUB_FE_PID_FILE" "$fe_pid"
    log_info "Content Hub 前端已启动 (PID=$fe_pid)"
    log_info "Content Hub 前端日志: $CONTENTHUB_FE_LOG"

    health_check_contenthub_fe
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
    local pid
    pid=$(read_pid "$FRONTEND_PID_FILE")
    if [ -z "$pid" ]; then
        pid=$(get_pid_by_port $FRONTEND_PORT)
    fi
    kill_pid "$pid" "前端 Vite"
    rm -f "$FRONTEND_PID_FILE"
}

stop_contenthub_backend() {
    log_info "停止 Content Hub API..."
    local pid
    pid=$(read_pid "$CONTENTHUB_BE_PID_FILE")
    if [ -z "$pid" ]; then
        pid=$(get_pid_by_port $CONTENTHUB_BE_PORT)
    fi
    kill_pid "$pid" "Content Hub API"
    rm -f "$CONTENTHUB_BE_PID_FILE"
}

stop_contenthub_frontend() {
    log_info "停止 Content Hub 前端..."
    local pid
    pid=$(read_pid "$CONTENTHUB_FE_PID_FILE")
    if [ -z "$pid" ]; then
        pid=$(get_pid_by_port $CONTENTHUB_FE_PORT)
    fi
    kill_pid "$pid" "Content Hub 前端"
    rm -f "$CONTENTHUB_FE_PID_FILE"
}

stop_all() {
    log_info "========== 停止所有服务 =========="
    stop_backend
    stop_frontend
    stop_contenthub_backend
    stop_contenthub_frontend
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

    if check_port $CONTENTHUB_BE_PORT; then
        local pid
        pid=$(get_pid_by_port $CONTENTHUB_BE_PORT)
        printf "%-15s %-10s ${GREEN}%-10s${NC} %-50s\n" "ContentHub API" "$CONTENTHUB_BE_PORT" "运行中" "PID=$pid"
    else
        printf "%-15s %-10s ${RED}%-10s${NC} %-50s\n" "ContentHub API" "$CONTENTHUB_BE_PORT" "已停止" ""
    fi

    if check_port $CONTENTHUB_FE_PORT; then
        local pid
        pid=$(get_pid_by_port $CONTENTHUB_FE_PORT)
        printf "%-15s %-10s ${GREEN}%-10s${NC} %-50s\n" "ContentHub FE" "$CONTENTHUB_FE_PORT" "运行中" "PID=$pid"
    else
        printf "%-15s %-10s ${RED}%-10s${NC} %-50s\n" "ContentHub FE" "$CONTENTHUB_FE_PORT" "已停止" ""
    fi

    echo ""
    echo "日志文件:"
    echo "  后端: $BACKEND_LOG"
    echo "  前端: $FRONTEND_LOG"
    echo "  Content Hub API: $CONTENTHUB_BE_LOG"
    echo "  Content Hub 前端: $CONTENTHUB_FE_LOG"
    echo ""
    local lan_ip
    lan_ip=$(detect_lan_ip)
    echo "监听地址: ${BACKEND_HOST} / ${FRONTEND_HOST}（全网卡）"
    echo "快速访问:"
    echo "  前端首页: http://${FRONTEND_HOST}:$FRONTEND_PORT/"
    echo "  素材页面: http://${FRONTEND_HOST}:$FRONTEND_PORT/tools/material"
    echo "  Content Hub: http://${FRONTEND_HOST}:$CONTENTHUB_FE_PORT/"
    echo "  后端 API: http://${BACKEND_HOST}:$BACKEND_PORT/snow/get_material_list"
    echo "  Content Hub API: http://${BACKEND_HOST}:$CONTENTHUB_BE_PORT/content/health"
    echo "  pprof:    http://${BACKEND_HOST}:$PPROF_PORT/debug/pprof/"
    if [ "$lan_ip" != "$HEALTH_HOST" ] && [ "$lan_ip" != "$FRONTEND_HOST" ]; then
        echo "局域网:"
        echo "  前端: http://${lan_ip}:$FRONTEND_PORT/"
        echo "  Content Hub: http://${lan_ip}:$CONTENTHUB_FE_PORT/"
        echo "  后端: http://${lan_ip}:$BACKEND_PORT/snow/get_material_list"
        echo "  Content Hub API: http://${lan_ip}:$CONTENTHUB_BE_PORT/content/health"
    fi
}

show_help() {
    cat <<EOF
用法: $0 <命令> [选项]

命令:
  start       启动所有服务 (snow 后端/前端 + Content Hub 后端/前端)
  start-be    仅启动 snow 后端
  start-fe    仅启动 snow 前端
  start-ch    仅启动 Content Hub (API + 前端)
  stop        停止所有服务
  stop-be     仅停止 snow 后端
  stop-fe     仅停止 snow 前端
  stop-ch     仅停止 Content Hub
  restart     重启所有服务 (停止 → 启动)
  status      查看所有服务状态
  health      执行健康检查
  rebuild     强制重新构建后端并启动
  logs [be|fe|ch-be|ch-fe]  查看日志

选项:
  --rebuild   启动时强制重新构建后端
  --restart   若服务已运行则先停止再启动
  -h, --help  显示此帮助信息

示例:
  $0 start                    # 一键启动全部（含 Content Hub）
  $0 start --rebuild          # 启动前强制重新构建后端
  $0 start-ch                 # 只启 Content Hub
  $0 restart                  # 重启所有服务
  $0 status                   # 查看运行状态
  $0 logs ch-fe               # 查看 Content Hub 前端日志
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
        log_info "查看 Content Hub API 日志 (Ctrl+C 退出): $CONTENTHUB_BE_LOG"
        tail -f "$CONTENTHUB_BE_LOG"
    elif [ "$target" = "ch-fe" ]; then
        log_info "查看 Content Hub 前端日志 (Ctrl+C 退出): $CONTENTHUB_FE_LOG"
        tail -f "$CONTENTHUB_FE_LOG"
    else
        log_info "最近日志摘要（Ctrl+C 退出跟踪请指定 be|fe|ch-be|ch-fe）"
        echo "===== snow 后端 ====="
        tail -n 5 "$BACKEND_LOG" 2>/dev/null || echo "(暂无日志)"
        echo ""
        echo "===== snow 前端 ====="
        tail -n 5 "$FRONTEND_LOG" 2>/dev/null || echo "(暂无日志)"
        echo ""
        echo "===== Content Hub API ====="
        tail -n 5 "$CONTENTHUB_BE_LOG" 2>/dev/null || echo "(暂无日志)"
        echo ""
        echo "===== Content Hub 前端 ====="
        tail -n 5 "$CONTENTHUB_FE_LOG" 2>/dev/null || echo "(暂无日志)"
        echo ""
        log_warn "实时跟踪: $0 logs be|fe|ch-be|ch-fe"
    fi
}

run_health_check() {
    log_info "========== 健康检查 =========="
    health_check_backend || true
    health_check_pprof || true
    health_check_frontend || true
    health_check_contenthub_be || true
    health_check_contenthub_fe || true
    log_success "健康检查完成"
}

COMMAND=${1:-start}
shift || true

case "$COMMAND" in
    start)
        start_backend "$@"
        start_frontend "$@"
        start_contenthub_backend "$@"
        start_contenthub_frontend "$@"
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
        start_contenthub_backend "$@"
        start_contenthub_frontend "$@"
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
        stop_contenthub_backend
        stop_contenthub_frontend
        ;;
    restart)
        stop_all
        sleep 1
        start_backend "$@"
        start_frontend "$@"
        start_contenthub_backend "$@"
        start_contenthub_frontend "$@"
        echo ""
        status_all
        ;;
    status)
        status_all
        ;;
    health)
        run_health_check
        ;;
    rebuild)
        stop_backend
        stop_contenthub_backend
        build_backend
        start_backend
        start_frontend
        start_contenthub_backend
        start_contenthub_frontend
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
