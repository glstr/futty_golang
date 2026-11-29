# 项目代码分包规范（约束说明）

> 同步日期：2026-11-29。以仓库 `back_end/` 现状为准。Agent 落盘须同时遵守 Skill [backend-layering](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/.agent/skills/backend-layering/SKILL.md)、[project-layout](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/.agent/skills/project-layout/SKILL.md)。

本文约束 **Golang 后端如何分包**：业务按 **application + projects** 组织；公共能力进 **infra**。`projects/` 顶层与 `doc/rd/<分类>/` **同名对齐**。

## 1. 总原则

1. Go 业务代码按两大类落盘：**application（应用）** 与 **projects（业务项目）**。
2. **每一个独立的 HTTP/进程 Server** 对应 `application/` 下 **一个独立目录**。
3. **每一个 RD 分类**对应 `projects/` 下 **一个独立目录**（slug 与 `doc/rd/<分类>/` 一致）；分类内按领域再分子包。
4. 每个 `projects/<分类>/` 内固定三层：**handler → service → repo**。
5. 存储 client、工具、日志等横切包统一放 `infra/`，禁止再散落在 `back_end/` 顶层。

**图 1：back_end 分包总览**

```mermaid
flowchart TB
  subgraph apps [application]
    SW[snow_world]
    DW[drama_walker]
    DO[drama_operations]
    DM[drama_maker]
    DS[drama_seller]
    IS[initschema]
  end
  subgraph projs [projects]
    BJ[baby-journal]
    Walker[drama_walker]
    Ops[drama_operations]
    Maker[drama_maker]
    Seller[drama_seller]
    AI[ai-workbench]
    DD[data-display]
    FI[frontier-intel]
    WM[wechat-minigame]
    Common[common]
  end
  subgraph infraBox [infra]
    DB[db / cache / rpc]
    Cross[utils / logger / context / global]
  end
  SW --> BJ
  SW --> AI
  SW --> DD
  SW --> FI
  SW --> Common
  DW --> Walker
  DO --> Ops
  DM --> Maker
  DS --> Seller
  BJ --> DB
  Common --> Cross
```

## 2. application（应用）

**定义**：可独立启动的服务进程（或与之对等的应用组装入口）。路由注册、CORS、中间件、统一响应视图挂在这里；**不写领域业务规则，不写 SQL**。

| 目录 | 对应 Server / 用途 |
|------|-------------------|
| `application/snow_world/` | Snow World API（原 httpserver）：`:8882`，路由 `/snow/...` |
| `application/drama_walker/` | 用户端：`:8883`，`/drama_walker/...` |
| `application/drama_operations/` | 配置后台：`:8886`，`/ops/...` |
| `application/drama_maker/` | 内容制作：`:8884`，drama/novel/imap/story_jokes |
| `application/drama_seller/` | 分销空壳：`:8885`，仅 health |
| `application/initschema/` | `snow init-mysql-schema` 等工具型应用组装 |

典型内容：`server.go`、`router.go`、`controller/middleware/`、`controller/views/`。  
handler **不**再放在 application 下，而在对应 `projects/*/handler/`。

## 3. projects（业务项目）

**定义**：一块可独立理解、与作品墙或独立产品能力对齐的业务边界。新功能先选/建 project，再在其下写三层。

### 3.1 目录与三层职责

```
projects/<project>/
├── handler/<领域>/   # 流程编排（HTTP 入参出参、调用 service、填响应）
├── service/<领域>/   # 业务逻辑（用例、规则、编排 repo / infra client）
└── repo/<领域>/      # 抽象业务对象存储（领域模型与持久化语义；无 HTTP）
```

| 层 | 职责（强制） | 允许 | 禁止 |
|----|--------------|------|------|
| **handler** | **流程编排**：绑参 → 调 service → 写 views 错误码/响应 | Gin Context、middleware、调本 project（或 common）的 service | 业务规则、SQL、直接 import repo / infra/db |
| **service** | **业务逻辑**：用例与领域规则 | 调本 project 的 repo、`projects/common`、`infra/*` | Gin Context 当领域入参、新表仓储堆在 service |
| **repo** | **抽象的业务对象存储** | 领域对象 CRUD、领域 SQL、仓储接口 | HTTP、import handler/service、直连业务编排 |

依赖方向：

```
application/*/router → projects/*/handler → projects/*/service → projects/*/repo
                                                              ↘ infra/{db,cache,rpc,...}
```

### 3.2 当前 project 一览（与 `doc/rd/<分类>/` 对齐）

**表 1：projects 分类与主要领域包**

| project（分类）       | 对应 RD 分类  | 主要领域包                                                                  |
| ----------------- | --------- | ---------------------------------------------------------------------- |
| `baby-journal`    | 宝宝手账      | identity, record, growth, gift, explore, backup；service 另有 who         |
| `drama_walker`    | 内容分发用户端 | user, content, monetize, growth |
| `drama_operations` | 配置后台 | product, ad, portrait, page |
| `drama_maker`     | 内容制作      | drama, novel, imap, storyjokes                                         |
| `drama_seller`    | 分销        | （占位）                                                                   |
| `ai-workbench`    | AI 工作台    | delivery, skill, secondbrain                                           |
| `data-display`    | 数据获取和展示   | datacollect, codelayer, material, abtest, filedisplay                  |
| `frontier-intel`  | 前沿信息获取    | techinfo, intel                                                        |
| `wechat-minigame` | 微信小游戏     | （按需建领域包）                                                               |
| `common`          | 跨分类共享     | media, video, chat, cmd, debug, router, …；svcerr 等                     |

跨分类复用 → 放 `common`；单分类内能力 → 放对应分类 project，不要再建旧式顶层包（baby/pay/aicoding 等已废弃）。

## 4. infra（基础设施）

横切与存储 client，可被各层引用，**不承载业务状态机**：

| 包 | 用途 |
|----|------|
| `infra/db` | mysql / es / seaweedfs / weaviate |
| `infra/cache` | LRU、localcache 等 |
| `infra/rpc` | llm / mq 等三方 SDK |
| `infra/sqlkit` | SQL Builder |
| `infra/models` | 遗留跨域模型（禁止扩张） |
| `infra/utils` | 无业务含义纯函数 |
| `infra/logger` | 日志 |
| `infra/context` | 请求上下文 / LogBuffer |
| `infra/global` | 全局配置与客户端句柄 |

禁止再在 `back_end/` 顶层新建 `utils/`、`logger/`、`repo/db` 等平行目录。

## 5. 新增代码决策

**图 2：新 Go 文件落点决策**

```mermaid
flowchart TD
  Start[新增 Go 代码] --> Q1{独立 Server / 启停组装?}
  Q1 -->|是| App[application/新或已有目录]
  Q1 -->|否| Q2{作品墙或独立业务功能?}
  Q2 -->|是| Proj[projects/对应项目]
  Q2 -->|共用工具域| Common[projects/common]
  Q2 -->|存储client/工具/日志| Infra[infra/...]
  Proj --> Layer{哪一层?}
  Common --> Layer
  Layer -->|HTTP流程编排| H[handler/领域]
  Layer -->|业务逻辑| S[service/领域]
  Layer -->|对象存储| R[repo/领域]
```

## 6. 名词解释

| 名词 | 英文/路径 | 一句话定义 |
|------|-----------|------------|
| application | `back_end/application/<server>/` | 独立 Server 的进程入口与路由/中间件组装，不含领域业务 |
| project | `back_end/projects/<名>/` | 一块独立业务功能边界，内含 handler/service/repo |
| handler | `projects/*/handler/` | HTTP 侧流程编排：协议进出与调用 service |
| service | `projects/*/service/` | 业务逻辑与用例编排 |
| repo | `projects/*/repo/` | 抽象业务对象的存储与领域持久化 |
| infra | `back_end/infra/` | 与业务无关的基础设施与横切包 |
| common | `projects/common/` | 非作品墙独占、可复用的业务/工具域合集 |
| 作品墙 | 前端 `/` Profile | Snow World 首页上的产品入口列表，后端 project 划分的主要对齐依据 |
