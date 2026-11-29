# 项目模块划分与架构说明

> ⚠️ **同步 2026-11-14**：后端已改为 `application/`（每 Server 一目录）+ `projects/<业务>/`（handler/service/repo）+ `infra/`。强制分包见 [code-packaging-spec.md](./code-packaging-spec.md)。顶级落盘见 [directory-structure-spec.md](./directory-structure-spec.md)；Agent：[project-layout](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/.agent/skills/project-layout/SKILL.md)、[backend-layering](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/.agent/skills/backend-layering/SKILL.md)。

## 0. 仓库顶级目录规范（强制）

| 目录 | 用途 |
|------|------|
| `front_end` | 前端项目 |
| `ios_app` | ios app 项目 |
| `back_end` | 后端项目 |
| `scripts` | 项目脚本 |
| `sql` | 项目涉及到sql 语句 |
| `doc` | 项目知识库 |
| `data` | 项目用到的数据 |

当前落点：`front_end/snow_world/`、`front_end/content_hub/`、`ios_app/cotton_candy/`、`back_end/main.go`、`scripts/start_all.sh`、`sql/snow_schema.sql`、`doc/`、`data/`。Skill 只写 `doc/.agent/skills/`（`.cursor/skills`、`.trae/skills` 为软链）。

## 1. 代码目录结构总览

```
futty_golang/
├── go.work / go.work.sum
├── front_end/
│   ├── snow_world/              # 作品墙前端 :5173
│   └── content_hub/             # Content Hub 前端 :5174
├── ios_app/cotton_candy/
├── back_end/
│   ├── main.go / actions/       # CLI
│   ├── application/
│   │   ├── snow_world/          # Snow API :8882（server/router/middleware/views）
│   │   ├── contenthub/          # Content Hub API
│   │   └── initschema/          # schema 工具应用
│   ├── projects/                # 业务项目（作品墙对齐）
│   │   ├── baby|pay|aicoding|skill|codelayer|formula|imap|novel|datacollect|drama|contenthub|common/
│   │   └── <project>/{handler,service,repo}/<领域>/
│   ├── infra/                   # db cache rpc sqlkit models utils logger context global
│   └── conf/
├── scripts/ sql/ doc/ data/
```

## 2. 分层架构

**图 1：请求分层**

```mermaid
flowchart TB
  FE[front_end/snow_world]
  App[application/snow_world router]
  H[projects/*/handler 流程编排]
  S[projects/*/service 业务逻辑]
  R[projects/*/repo 对象存储]
  I[infra db/cache/rpc]
  FE -->|HTTP JSON| App --> H --> S --> R --> I
```

依赖只允许自上而下；handler 禁止直连 repo / infra/db。细则见 [code-packaging-spec.md](./code-packaging-spec.md)。

## 3. 领域划分

### 3.1 项目级数据目录（data/）

`data/` = 运行时静态数据文件；与 `projects/*/repo`（Go 仓储包）、`infra/db`（存储 client）严格区分。

| 分类 | 路径示例 | 说明 |
|------|----------|------|
| IP 库 | `data/ip2region_v4.xdb` | nettool 属地查询 |
| 手账媒体 | `data/baby-growth/` | 图片/音视频 |
| 备份 | `data/backup/` | zip |
| Content Hub | `data/content_hub/` | catalog / 上传 |
| 短剧台 | `data/drama_studio/` | store.json 等 |

### 3.2 业务按 projects 划分

| project | 核心路径 | 功能说明 |
|---------|----------|----------|
| baby | `projects/baby/{handler,service,repo}/…` | 账号/家庭/宝宝/手账/成长/礼物/探索/备份 |
| pay | `projects/pay/…/product` | 商品与付费墙 |
| aicoding | `projects/aicoding/…/delivery` | AI Coding 五阶段门禁 |
| skill | `projects/skill/…/skill` | Skill 管理与评分 |
| codelayer | `projects/codelayer/…/codelayer` | Go/TS 分层依赖扫描 |
| formula | `projects/formula/…/formula` | 公式墙 |
| imap | `projects/imap/…/imap` | 互动地图 |
| novel | `projects/novel/…/novel` | 互动小说 |
| datacollect | `projects/datacollect/…/datacollect` | 数据收集 |
| drama | `projects/drama/…/drama` | 短剧制作台 |
| contenthub | `projects/contenthub/…` | Content Hub / Glstr API |
| common | `projects/common/…` | media/chat/cmd/debug/router/abtest 等非墙上域；`svcerr` |

知识库旧 domain 目录（material/llm/…）仍可作领域说明；**代码落点以 projects 为准**。

## 4. 核心数据流

### 4.1 请求处理（以 `/snow/chat` 为例）

```
前端 Chat.tsx
  ↓ POST JSON
application/snow_world/router.go → projects/common/handler/chat
  ↓ 流程编排
projects/common/service/chat → infra/rpc/llm（Gemini）
  ↓
views 错误码 + infra/logger + infra/context 归还
```

### 4.2 初始化链路（snow httpserver / snow_world 应用）

```
main.go → actions.ActionHttpServer
  → initConf / initLog / initClientResource（infra/db/mysql、可选 seaweedfs）
  → initDBSchema
  → snow_world.StartHttpServer()  → :8882
```

Content Hub 走 `actions` 中独立 contenthub 启动链，只加载对应 application。

## 5. 跨模块标准约定

### 5.1 Handler（流程编排）模板

```go
func XXXHandler(c *gin.Context) {
    ctx := context.GetContext()
    // 绑参 → 调 projects/.../service → 填 views 错误码 → JSON
}
```

### 5.2 错误码

经 `application/snow_world/controller/views` 映射；业务错误类型多来自 `projects/common/service/svcerr`。

### 5.3 前端 API

`front_end/snow_world/src/config/api.ts`：默认 `http://localhost:8882`，路径前缀 `/snow/...`。

## 6. 前端路由（snow_world 作品墙相关）

| 路径 | 页面 | 说明 |
|------|------|------|
| `/` `/profile` | Profile | **作品墙** |
| `/baby/*` | 宝宝手账 | baby |
| `/pay` | 商品付费 | pay |
| `/ai-coding` | AI Coding | aicoding |
| `/skills` | Skill 管理 | skill |
| `/code-layers` | 代码分层 | codelayer |
| `/formulas` | 公式墙 | formula |
| `/imap` | 互动地图 | imap |
| `/novels` | 互动小说 | novel |
| `/data-collect` | 数据收集 | datacollect |
| `/drama` | 短剧制作台 | drama |
| Content Hub | 外链 `:5174` | contenthub |

另有 `/chat`、`/tools/*`、`/cotton-candy` 等工具页，后端多落 `projects/common`。

## 7. 启动端口与外部依赖

| 端口/地址 | 归属 | 作用 |
|----------|------|------|
| :8882 | application/snow_world | Snow HTTP API |
| :5173 | front_end/snow_world | 作品墙前端 |
| :5174 | front_end/content_hub | Content Hub 前端 |
| :8764 | pprof | 性能分析 |
| 3306 | MySQL | 主库 snow |
| Gemini / ES / Kibana 等 | 外部 | 见 infra/rpc、infra/db |

## 8. 已知待完善项（Candidate）

1. `infra/sqlkit` WHERE 拼接是否缺 `=` 需复核。
2. 部分 `infra/rpc`、cache 仍为占位。
3. ES 初始化是否已挂入 snow_world 启动链需按配置确认。
4. 知识库 `domain/*` 索引路径若仍写旧 `service/` 扁平路径，以本文 / code-packaging-spec 为准逐步改。
