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

当前落点：`front_end/snow_world/`、`front_end/drama_walker/`、`ios_app/cotton_candy/`、`back_end/main.go`、`scripts/start_all.sh`、`sql/snow_schema.sql`、`doc/`、`data/`。Skill 只写 `doc/.agent/skills/`（`.cursor/skills`、`.trae/skills` 为软链）。

## 1. 代码目录结构总览

```
futty_golang/
├── go.work / go.work.sum
├── front_end/
│   ├── snow_world/              # 作品墙前端 :5173
│   ├── drama_walker/            # 用户端 :5174
│   └── drama_operations/        # 配置后台 :5175
├── ios_app/cotton_candy/
├── back_end/
│   ├── main.go / actions/       # CLI
│   ├── application/
│   │   ├── snow_world/          # Snow API :8882（server/router/middleware/views）
│   │   ├── drama_walker/        # 用户端 :8883（/drama_walker）
│   │   ├── drama_operations/    # 配置后台 :8886（/ops）
│   │   ├── drama_maker/         # 内容制作 :8884
│   │   ├── drama_seller/        # 分销空壳 :8885
│   │   └── initschema/          # schema 工具应用
│   ├── projects/                # 业务项目（作品墙对齐）
│   │   ├── baby-journal|drama_walker|drama_operations|drama_maker|drama_seller|ai-workbench|data-display|frontier-intel|wechat-minigame|common/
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
| gldrama | `data/gldrama/` | catalog / 上传 |
| 短剧台 | `data/drama_studio/` | store.json 等 |

### 3.2 业务按 projects 划分（与 `doc/rd/<分类>/` 对齐）

| project（分类） | 核心路径 | 功能说明 |
|---------|----------|----------|
| baby-journal | `projects/baby-journal/{handler,service,repo}/…` | 账号/家庭/宝宝/手账/成长/礼物/探索/备份 |
| drama_walker | `projects/drama_walker/…` | 用户端：user/content/monetize/growth |
| drama_operations | `projects/drama_operations/…` | 配置：product/ad/portrait/page |
| drama_maker | `projects/drama_maker/…` | 短剧台、小说、地图、笑话抓取、内容后台 |
| drama_seller | `projects/drama_seller/…` | 分销占位 |
| ai-workbench | `projects/ai-workbench/…` | AI Coding 门禁、Skill、第二大脑 |
| data-display | `projects/data-display/…` | 数据收集、代码分层、素材、A/B、文件展示 |
| frontier-intel | `projects/frontier-intel/…` | 技术信息雷达、关键词情报 |
| wechat-minigame | `projects/wechat-minigame/` | 微信小游戏后端落点（按需） |
| common | `projects/common/…` | media/chat/cmd/debug/router 等跨分类共享；`svcerr` |

知识库 `domain/<分类>/` 与上表 projects / `doc/rd/<分类>/` 同名对齐（另有 `domain/common/`）；**代码落点以 projects 为准**。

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

drama_walker / drama_operations / drama_maker / drama_seller 走 `actions` 中独立启动链，各自加载对应 application。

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
| `/` `/profile` | Profile | **作品墙**：按 RD 分类各一个入口 |
| `/wall/:slug` | CategoryHub | 分类落地页，列出该分类下作品 |
| `/baby/*` | 宝宝手账 | baby-journal |
| `/pay` `/ads` `/recommend` `/portrait` | 遗留路由（避免死链） | 配置已迁 drama_operations :5175 |
| `/drama` `/imap` `/novels` `/story-jokes` | 内容制作 | drama_maker |
| （暂无） | 分销占位 | drama_seller |
| `/ai-coding` `/skills` `/second-brain` | AI 工作台 | ai-workbench |
| `/data-collect` `/code-layers` `/ab` … | 数据展示 | data-display |
| `/tech-info` `/intel-radar` | 前沿信息 | frontier-intel |
| `/casual-game` | 小游戏 | wechat-minigame |
| drama_walker / 配置后台 | 外链 `:5174` / `:5175` | 同一分类落地页两项 |

分类配置：`front_end/snow_world/src/config/wallCategories.ts`。另有 `/tools/*` 等工具页，后端多落 `projects/common`。

## 7. 启动端口与外部依赖

| 端口/地址 | 归属 | 作用 |
|----------|------|------|
| :8882 | application/snow_world | Snow HTTP API |
| :8883 | application/drama_walker | 用户端 `/drama_walker` |
| :8884 | application/drama_maker | 内容制作 API |
| :8885 | application/drama_seller | 分销空壳 |
| :5173 | front_end/snow_world | 作品墙前端 |
| :5174 | front_end/drama_walker | drama_walker 用户端 |
| :5175 | front_end/drama_operations | 配置后台 |
| :8886 | application/drama_operations | 运营配置 API |
| :8764 | pprof | 性能分析 |
| 3306 | MySQL | 主库 snow |
| Gemini / ES / Kibana 等 | 外部 | 见 infra/rpc、infra/db |

## 8. 已知待完善项（Candidate）

1. `infra/sqlkit` WHERE 拼接是否缺 `=` 需复核。
2. 部分 `infra/rpc`、cache 仍为占位。
3. ES 初始化是否已挂入 snow_world 启动链需按配置确认。
4. 知识库 `domain/<分类>/` 内子主题若仍写旧扁平 `service/` 路径，以本文 / code-packaging-spec 为准逐步改。
