---
name: "local-deployer"
description: "在本地部署和启动项目所有服务（后端API、前端、MySQL、ES/Kibana）。Invoke when user asks to start/deploy/run services locally or troubleshoot service startup."
---

# Local Deployer

本地部署与启动服务技能。用于在本地一键/分步启动本项目的所有依赖与自建服务，并做必要的环境检查、端口占用排查、日志查看和常见问题处理。

> **核心原则（2026-08-28 更新）：优先通过 `futty_golang/scripts/start_all.sh` 统一脚本管理所有服务的启动/停止/状态检查。**

> workspace 根执行启动命令时使用 `futty_golang/scripts/start_all.sh`。进入 `futty_golang/` 之后，脚本仍按该仓内的 `scripts/start_all.sh` 运行。
> 脚本内置：快速路径（复用现有二进制）→ 健康检查 → 降级自动重建。无需手动拼接命令。

> 本项目：Futty Golang (snow) + Snow World 前端

---

## 0. 统一启动脚本（首选入口）

**所有启动/停止/状态操作优先走 `futty_golang/scripts/start_all.sh`，不要手动执行零散命令。**

脚本位置：[futty_golang/scripts/start_all.sh](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/scripts/start_all.sh)

### 0.1 命令速查

| 命令 | 作用 |
|------|------|
| `futty_golang/scripts/start_all.sh start` | **一键启动**：snow + drama_walker/maker/seller/operations + walker/ops 前端 |
| `futty_golang/scripts/start_all.sh start --rebuild` | 启动前**强制重新构建**后端（代码改动后用） |
| `futty_golang/scripts/start_all.sh start --restart` | 若服务已运行则先停止再启动（覆盖式重启） |
| `futty_golang/scripts/start_all.sh start-be` | 仅启动 snow 后端 |
| `futty_golang/scripts/start_all.sh start-fe` | 仅启动 snow 前端 |
| `futty_golang/scripts/start_all.sh start-ch` | 仅启动 drama_walker API :8883 + 用户端 :5174 |
| `futty_golang/scripts/start_all.sh stop` | 停止所有服务（含 drama_* 与 walker/ops FE） |
| `futty_golang/scripts/start_all.sh stop-be` / `stop-fe` / `stop-ch` | 单独停止 snow 后端 / 前端 / walker FE |
| `futty_golang/scripts/start_all.sh restart` | 停止 → 启动 全量重启 |
| `futty_golang/scripts/start_all.sh status` | 查看所有服务运行状态 + 端口 + PID + 快速链接 |
| `futty_golang/scripts/start_all.sh health` | 健康检查（snow + drama_* API + Vite 前端） |
| `futty_golang/scripts/start_all.sh rebuild` | 强制重建后端二进制并重启所有服务 |
| `futty_golang/scripts/start_all.sh logs be` / `fe` / `ch-be` / `ch-fe` | 实时查看对应日志 |
| `futty_golang/scripts/start_all.sh -h` | 显示完整帮助 |

### 0.2 脚本设计要点

1. **快速路径优先**：`bin/snow` 存在且无占用 → 直接启动，不重新编译
2. **`--rebuild` 强制构建**：检测到代码改动时显式指定
3. **后台脱离终端**：后端用双 fork + `setsid`（`daemonize_snow_cmd`）；前端 Vite 同样双 fork + `setsid`（`daemonize_npm_dev`）。脚本命令返回后进程仍存活，**不需要**终端一直开着，也**不要**用 `block_until_ms: 0` 把 Vite 挂在 Agent 会话里
4. **PID 文件管理**：`log/*.pid` 记录监听端口上的进程；停止时按端口杀进程组，避免 npm/vite 父子残留
5. **端口占用检测**：启动前检查对应端口，已占用则跳过或配合 `--restart` 覆盖
6. **自动健康检查**：启动后最多等待 15~20 秒；`curl --noproxy '*'` 探测本机，避免 `http_proxy` 造成假 502
7. **pprof 容忍失败**：仅 Warn，不连带判定后端启动失败
8. **彩色输出**：INFO / OK / WARN / ERROR 分色，一眼定位
9. **日志独立文件**：后端 `log/snow_backend.log` / `log/drama_*_backend.log`，前端 `log/snow_frontend.log` / `log/drama_walker_frontend.log` 等

---

## 1. 服务清单与端口

| 服务 | 启动方式（脚本封装） | 默认端口 | 外部/自建 | 说明 |
|------|---------------------|---------|----------|------|
| **Golang HTTP API (snow)** | `futty_golang/scripts/start_all.sh start-be` | **8882** | 自建 | 所有 `/snow/...` 接口，CORS 全开 |
| **pprof** | 随 snow 自动 goroutine 启动 | **8764** | 自建 | Go 性能分析（`/debug/pprof`）；`tool/httpserver.go` 已改为失败仅 Warn，不 panic 连带退出 HTTP |
| **前端 Snow World (Vite Dev)** | `futty_golang/scripts/start_all.sh start-fe` | **5173** | 自建 | 开发模式热更新；首次自动 `npm install` |
| **drama_walker API** | `futty_golang/scripts/start_all.sh start-ch`（或随 `start`） | **8883** | 自建 | `/drama_walker/...` 用户端；`bin/snow drama_walker` |
| **drama_operations API** | 随 `start` | **8886** | 自建 | `/ops/...` 配置；`bin/snow drama_operations` |
| **drama_maker API** | 随 `start` | **8884** | 自建 | drama/novel/imap/story_jokes；`bin/snow drama_maker` |
| **drama_seller API** | 随 `start` | **8885** | 自建 | 健康检查空壳；`bin/snow drama_seller` |
| **drama_walker 前端** | 同上 | **5174** | 自建 | `futty_golang/front_end/drama_walker` Vite（代理到 :8883） |
| **drama_operations 前端** | 随 `start` | **5175** | 自建 | `futty_golang/front_end/drama_operations` Vite（代理到 :8886） |
| **MySQL** | 本机 Docker/ brew / 自带 | **3306** | 外部 | db=`snow`, user=`snow`, pwd=`301025` |
| **Elasticsearch** | Docker / 自带 | **9200** | 外部 | repo/db/es 写入/读取/搜索 |
| **Kibana** | Docker / 自带 | **5601** | 外部 | 前端 ESStorage 页 iframe 嵌入 |
| **Gemini API** | 云端（无需本地启动） | https | 外部 | 设置环境变量 GEMINI_API_KEY |

---

## 2. 标准启动流程（AI Agent 执行模板）

### 2.1 用户说「启动服务 / 启动后端 / 运行项目」

```bash
# 步骤 1：进入 workspace 根
cd <workspace>

# 步骤 2：用脚本一键启动（后台脱离终端；如需强制重建，加 --rebuild）
bash futty_golang/scripts/start_all.sh start

# 步骤 3：查看状态（确认端口仍在 LISTEN）
bash futty_golang/scripts/start_all.sh status
```

> **无需**手动检查二进制/端口/健康状态，脚本全部内置。
>
> **Agent 注意**：直接跑 `start` / `start-ch` / `start-fe` 即可，等命令正常结束。前后端都是 detached，不要为了「保活」把 Vite 挂在交互终端或 Agent 后台 shell。本机有 `http_proxy` 时，用 `curl --noproxy '*'` 或脚本自带的 `status`/`health` 检查。
>
> 启动成功后，`status` 输出末尾会给出快速访问链接：前端首页、素材页面、drama_walker FE、后端 API、pprof。
>
> drama_walker 若要启用真实 Google 登录，启动前 export `DRAMA_WALKER_GOOGLE_CLIENT_ID` 与 `VITE_GOOGLE_CLIENT_ID`（同一 Client ID），再跑 `start-ch`；可选从 workspace 根 `.local/google-oauth.env` source（该目录已 gitignore）。

### 2.2 用户说「重启 / 重新构建 / 代码改了需要生效」

```bash
# 方案 A：仅重启进程（不重新编译）
futty_golang/scripts/start_all.sh restart

# 方案 B：强制重新构建后端 + 重启（代码有改动时用）
futty_golang/scripts/start_all.sh rebuild
# 或
futty_golang/scripts/start_all.sh start --rebuild
```

### 2.3 用户说「停止服务 / 关掉前后端」

```bash
futty_golang/scripts/start_all.sh stop
# 或只停一个
futty_golang/scripts/start_all.sh stop-be
futty_golang/scripts/start_all.sh stop-fe
```

### 2.4 用户说「看日志 / 排查问题」

```bash
# 后端日志（logrus + Gin + stdout）
futty_golang/scripts/start_all.sh logs be
# 等价于 tail -f log/snow_backend.log

# 前端日志（Vite 编译日志 + HMR）
futty_golang/scripts/start_all.sh logs fe
# 等价于 tail -f log/snow_frontend.log
```

---

## 3. 脚本降级 → 手动构建与排查（仅脚本启动失败后）

> ⛔ 优先脚本；脚本失败 / 报告错误时，才走本节手动步骤。

### 3.1 完整环境检查

```bash
# Go 版本（要求 1.24+）
go version && go env GOPATH GOMODCACHE

# Node（前端需要时）
node -v; npm -v

# 端口占用（全量）
lsof -i :8882 -i :8764 -i :5173 -i :3306 -i :9200 -i :5601

# 配置文件
ls -la futty_golang/back_end/conf/snow.conf futty_golang/front_end/snow_world/package.json futty_golang/back_end/go.mod
cat futty_golang/back_end/conf/snow.conf

# 脚本本身权限
ls -lh futty_golang/scripts/start_all.sh && bash -n futty_golang/scripts/start_all.sh && echo "SYNTAX_OK"
```

### 3.2 端口被占用 → 手动清理（脚本正常情况无需手动）

```bash
# 清理 8882 和 8764（snow 进程）
PIDS=$(lsof -ti :8882 :8764 2>/dev/null)
[ -n "$PIDS" ] && echo "killing: $PIDS" && kill -9 $PIDS
sleep 1

# 前端 5173 需要时：
lsof -ti :5173 | xargs -r kill -9
```

### 3.3 手动重新构建 snow

```bash
mkdir -p bin log
go mod download
# 注意：一定要用绝对路径，避免沙箱 cwd 问题
ABS=$GOPATH/src/github.com/glstr/futty_golang
go build -o $ABS/bin/snow -C $ABS/back_end .
# 或：cd $ABS/back_end && go build -o $ABS/bin/snow .
ls -lh $ABS/bin/snow
```

### 3.4 常见构建/启动失败 → 定位

#### 3.4.1 编译错误
- `logger.Warnf` / 方法不存在 → 检查 `logger/logger.go` 实际 API（本项目是 `Warn(format, v...)`，无 `f` 后缀）
- `go build ./...` 报空文件 EOF → `service/agent/agent.go` / `repo/db/mysql/client.go` 为空，仅构建 `main.go` 即可，不受影响

#### 3.4.2 启动 panic
| 现象 | 处理 |
|------|------|
| `listen tcp :8764: bind: address already in use` → 连带退出 | 旧代码 `initPprof` 是 `panic(err)`；新版已改为 `logger.Warn`。**用 `tool/httpserver.go` 第 41 行的 Warn 版本重新编译**，或执行 §3.2 清理 8764 |
| MySQL 1045 / 1049 → DB 连不上 | 启动 Docker MySQL（下方 §5）或改 `conf/snow.conf` |
| `no such file or directory: ./bin/snow` | 实际是二进制不在当前 cwd → 用 `$ABS/bin/snow` 绝对路径跑 |

#### 3.4.3 启动后路由 500
- 查 `log/snow_backend.log` + `log/rdguard_go.log` 或 stdout 的 Gin 日志
- `/snow/chat` 失败 → `GEMINI_API_KEY` 无效或无网
- `/snow/router/trace` 失败 → ICMP 需要 sudo 权限

### 3.5 手动启动 + 健康检查（已被脚本封装，通常无需）

```bash
./bin/snow httpserver &
sleep 3
curl -s -w '\nHTTP=%{http_code}\n' http://localhost:8882/snow/get_material_list | head -c 600
curl -s http://localhost:8764/debug/pprof/ | head -c 200
```

---

## 4. 前端完整启动 / 构建（已被 start-fe 封装，通常无需）

```bash
cd futty_golang/front_end/snow_world
npm install     # 首次 / 改动 package.json 后
npm run dev     # 开发模式
# 或
npm run build && npm run preview   # 生产构建预览
```

---

## 5. 外部依赖启动（MySQL / ES / Kibana）

按需启动，只在需要时走：

### 5.1 MySQL（Docker）
```bash
docker run --name snow-mysql -d \
  -p 3306:3306 \
  -e MYSQL_ROOT_PASSWORD=301025 \
  -e MYSQL_DATABASE=snow \
  -e MYSQL_USER=snow \
  -e MYSQL_PASSWORD=301025 \
  mysql:8.0 --character-set-server=utf8mb3 --collation-server=utf8mb3_general_ci
```
然后创建 `post_record` 表（DDL 见 [spec-db-schema.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/workspace/doc/knowledge/base/spec-db-schema.md)）。

### 5.2 ES + Kibana（Docker Compose）
```yaml
version: '3.8'
services:
  es:
    image: docker.elastic.co/elasticsearch/elasticsearch:8.13.4
    ports: ["9200:9200","9300:9300"]
    environment:
      - discovery.type=single-node
      - xpack.security.enabled=false
    mem_limit: 2g
  kibana:
    image: docker.elastic.co/kibana/kibana:8.13.4
    ports: ["5601:5601"]
    depends_on: [es]
    environment:
      ELASTICSEARCH_HOSTS: '["http://es:9200"]'
```

---

## 6. 环境变量

```bash
export GEMINI_API_KEY="你的key"
export VITE_API_BASE_URL="http://localhost:8882"
export VITE_KIBANA_BASE_URL="http://localhost:5601"
```

---

## 7. 停止服务（优先脚本，通常无需手动）

```bash
# 优先：
futty_golang/scripts/start_all.sh stop

# 手动兜底（脚本失败时）：
# 后端 snow
PIDS=$(lsof -ti :8882 :8764 2>/dev/null)
[ -n "$PIDS" ] && kill -9 $PIDS
# 或者：killall snow

# 前端
lsof -ti :5173 | xargs -r kill -9
```

---

## 8. 日志查看

| 日志文件 | 来源 | 说明 |
|---------|------|------|
| `log/snow_backend.log` | start_all.sh 封装的 snow stdout/stderr | 启动日志 + Gin 请求日志 + panic 堆栈（**排查启动问题首选**） |
| `log/snow_frontend.log` | start_all.sh 封装的 Vite stdout/stderr | Vite 编译 / HMR / 错误日志（**前端白屏/编译失败首选**） |
| `log/rdguard_go.log` | snow (logrus) | 业务聚合日志（每条请求完整 LogBuffer） |
| `conf/nginx_conf/access.log` | Nginx | 生产若用 nginx 代理 |

```bash
# 推荐：通过脚本查看
futty_golang/scripts/start_all.sh logs be
futty_golang/scripts/start_all.sh logs fe

# 手动（等价）：
tail -f log/snow_backend.log
tail -f log/snow_frontend.log
tail -f log/rdguard_go.log
```

---

## 9. 常见问题排查速查表

| 现象 | 可能原因 | 处理（路径） |
|------|---------|-------------|
| `futty_golang/scripts/start_all.sh: Permission denied` | 脚本未加执行权限 | `chmod +x futty_golang/scripts/start_all.sh` |
| 8882 LISTEN 中 `curl` 返回 200 | — | 服务正常，`status` 显示绿色 |
| 启动 `panic: listen tcp :8764: bind` 连带 HTTP 死 | 旧代码 `initPprof` 用了 `panic(err)` | ① `futty_golang/scripts/start_all.sh restart`（脚本会清理端口） ② 或确保 [actions/httpserver.go](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/back_end/actions/httpserver.go) 已改为 `logger.Warn(...)`（无 f 后缀）后 `rebuild` |
| `go build` 报 `undefined: logger.Warnf` | 本项目 logger 只有 `Warn(format, v...)` | 把 `Warnf` → `Warn` 后 `rebuild` |
| `./bin/snow: No such file or directory` | 沙箱 cwd 与项目根不一致 | `cd $GOPATH/.../futty_golang` 再运行；脚本内部已自动切 PROJECT_ROOT |
| MySQL 1045 / 1049 | 用户/库不存在 | §5.1 Docker 启动；或 `CREATE DATABASE snow + CREATE USER snow` |
| `/snow/chat` 500 | GEMINI_API_KEY 无效/无网 | §6 export 正确 key 后 `restart` |
| Kibana iframe 白屏 Refused | CSP / X-Frame-Options | Kibana `server.customResponseHeaders` 去 `X-Frame-Options` |
| `/snow/router/trace` 错误 | ICMP raw socket 权限 | macOS/Linux 需 `sudo`；可单独 `sudo ./bin/snow httpserver` |
| Vite 5173 已在跑但页面 HMR 不更新 | 旧缓存进程残留 | `futty_golang/scripts/start_all.sh restart`（脚本会 kill 旧 PID 再启动） |
| 前端 node_modules 缺失 / npm install 失败 | 首次运行或 package.json 改动 | 脚本 start-fe 会自动检测并 `npm install`；手动失败时检查 Node 版本 ≥ 18 |
| 脚本启动后端后 status 仍显示红色已停止 | 进程立刻 panic 退出 | `futty_golang/scripts/start_all.sh logs be` 查看 panic 堆栈 → 定位修复 → `rebuild` |

---

## 10. 健康检查清单（部署后必跑，已被 status + health 封装）

```bash
# 优先脚本：
futty_golang/scripts/start_all.sh health
futty_golang/scripts/start_all.sh status

# 手动深度检查（脚本 OK 时通常不需要）：
# 后端
curl -s -X POST http://localhost:8882/snow/chat \
  -H 'Content-Type: application/json' \
  -d '{"service":"gemini_service","message":"ping"}' | head -c 500
echo
curl -s http://localhost:8882/snow/get_material_list | python3 -m json.tool | head -n 40

# pprof
curl -s -o /dev/null -w 'pprof=%{http_code}\n' http://localhost:8764/debug/pprof/

# 前端
open http://localhost:5173/
```

---

## 11. 对应代码位置

| 条目 | 文件 |
|------|------|
| **统一启动脚本（核心入口）** | [futty_golang/scripts/start_all.sh](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/scripts/start_all.sh) |
| **本 Skill 文档（调用方参考）** | [.trae/skills/local-deployer/SKILL.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/workspace/agents/skills/local-deployer/SKILL.md) |
| CLI 入口 / ActionHttpServer | [main.go](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/back_end/main.go)、[actions/actions.go](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/back_end/actions/actions.go) |
| 初始化顺序 conf→log→client→pprof（**pprof 已降级为 Warn**） | [actions/httpserver.go](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/back_end/actions/httpserver.go) |
| Gin CORS + e.Run(":8882") | [application/snow_world/server.go](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/back_end/application/snow_world/server.go) |
| 路由清单 | [application/snow_world/router.go](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/back_end/application/snow_world/router.go) |
| 配置项 snow.conf | [futty_golang/back_end/conf/snow.conf](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/back_end/conf/snow.conf)、[infra/global/config.go](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/back_end/infra/global/config.go) |
| logger API（Warn 没有 f 后缀） | [infra/logger/logger.go](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/back_end/infra/logger/logger.go) |
| 前端 vite 配置 | [futty_golang/front_end/snow_world/vite.config.ts](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/front_end/snow_world/vite.config.ts) |
| 前端 API / Kibana URL | [futty_golang/front_end/snow_world/src/config/api.ts](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/front_end/snow_world/src/config/api.ts) |
| 构建 / 启动脚本 | [build_backend.sh](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/scripts/build_backend.sh)、[start_all.sh](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/scripts/start_all.sh) |
| Nginx 代理配置（可选） | [nginx.conf](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/back_end/conf/nginx_conf/nginx.conf) |
| 更详细的架构文档 | [doc/knowledge/base/spec-architecture.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/workspace/doc/knowledge/base/spec-architecture.md) |

