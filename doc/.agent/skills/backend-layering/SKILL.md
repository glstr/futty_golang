---
name: "backend-layering"
description: "back_end 分包分层：actions/application/snow_world + projects/<分类|common>/{handler,service,repo}。Invoke when writing, adding, or moving Go files under back_end."
---

# Backend Layering（back_end 分包规范）

在 `back_end/` **新建、改写、移动 Go 代码**时必须遵守本规范。规范原文：[项目代码分层规则](https://m17ztitv4v8.feishu.cn/wiki/KStBw1lYyiPanDkpTlcca5VBnSg)。仓库顶级目录仍走 `project-layout`；本 Skill 只管 `back_end/` 内部。

Go module：`github.com/glstr/futty_golang/back_end`。

## 1. 作用与触发时机

| 场景 | 是否必须 Invoke |
|------|----------------|
| 在 `back_end/` 新增 handler / service / 仓储 / DB / 三方 client | 是 |
| 给已有 HTTP API 加字段、加接口、改业务流程 | 是 |
| 只改 logger/utils 实现、不新增业务包 | 否（仍禁止把业务逻辑塞进工具包） |
| 前端 / iOS / SQL 文件落盘 | 否（分别走 `project-layout` / `mysql-schema-applier`） |

## 2. 前置检查

- [ ] 业务域落在 `back_end/projects/<分类|common>/{handler,service,repo}/`（分类与 `doc/rd/<分类>/` 对齐）；基础设施落在 `back_end/infra/{db,cache,rpc,sqlkit,models,utils,logger,context,global}/`；禁止再创建 `dal/`、顶层 `service/<领域>/`、或 `application/**/controller/handler/<领域>/`
- [ ] 新代码依赖方向符合第 4 节 DAG，禁止下层 import 上层
- [ ] 建表/改表 SQL 仍落 `sql/`（本 Skill 不替代 `mysql-schema-applier`）

## 3. 分层对照（飞书名 → 本仓库路径）

飞书文档列出的包名保持语义；本仓库已落地路径如下，**新代码写到「本仓库路径」**。

| 飞书分层 | 本仓库路径 | 职责 | 允许写什么 | 禁止写什么 |
|----------|------------|------|------------|------------|
| actions | `back_end/actions/` | CLI action 入口 | urfave action、进程级 init（conf/log/client/schema）、调用 application | 业务规则、SQL、Gin handler |
| application | `back_end/application/` | 每个 action 对应的应用 | 应用组装、HTTP 进程启动 | 领域 CRUD、直连 DB SDK |
| httpserver | `back_end/application/snow_world/` | HTTP 服务入口 | `server.go`、`router.go`、路由注册 | 业务判断、SQL |
| handler | `back_end/projects/<项目>/handler/<领域>/` | HTTP API 入口，**流程编排** | 绑参、调对应 `projects/<项目>/service/<领域>`、填 views 响应 | 业务规则细节、直接 import `repo`、SQL |
| middleware | `application/snow_world/controller/middleware/` | 中间层 | 鉴权、公共响应、参数中间件 | 领域逻辑 |
| views | `application/snow_world/controller/views/` | 返回构造 | 错误码、统一响应结构 | 查库、编排 |
| service | `back_end/projects/<项目>/service/<领域>/` | 业务逻辑层：实现业务、编排流程 | 用例编排、DTO、调用同名 repo | Gin Context 当领域、新表仓储 |
| repo（业务域） | `back_end/projects/<项目>/repo/<领域>/` | 业务领域层：领域对象增删改查 | 领域模型、仓储接口与领域 SQL | HTTP、handler 直调 |
| db | `back_end/infra/db/` | 持久化存储 client | mysql / es / seaweedfs / weaviate | 业务编排、HTTP、缓存实现 |
| db/mysql | `back_end/infra/db/mysql/` | MySQL CRUD 与 DB 初始化 | 连接、Ping、InitMysql | 业务编排、HTTP |
| db/seaweedfs | `back_end/infra/db/seaweedfs/` | SeaweedFS CRUD 与初始化 | 对象存储 client | 业务编排 |
| cache | `back_end/infra/cache/` | 缓存 | LRU、localcache、后续 redis | 业务规则、HTTP |
| rpc / client | `back_end/infra/rpc/` | 其他三方依赖 | llm / mq 等 SDK 封装 | 业务规则、HTTP handler |
| utils | `back_end/infra/utils/` | 工具包 | 无业务含义的纯函数 | 按宝宝/订单等业务分支 |
| logger | `back_end/infra/logger/` | 日志包 | 日志初始化与输出 | 业务状态机 |
| context | `back_end/infra/context/` | 请求上下文 | Logid / LogBuffer 等 | 业务规则 |
| global | `back_end/infra/global/` | 全局配置 | 配置结构体 | 业务编排 |
| sqlkit | `back_end/infra/sqlkit/` | SQL Builder 与扫描辅助 | 纯 SQL 辅助 | 业务编排 |
| models | `back_end/infra/models/` | 跨域遗留模型（禁止扩张） | 旧共享模型 | 新业务模型 |
**Go 脚本工具**不要新建 `back_end/cmd/<tool>/main.go` 独立二进制。与 httpserver 一样：`actions.ActionXxx` + `application/<name>`，挂到 `snow <command>`。示例：`snow init-mysql-schema` → `actions.ActionInitMysqlSchema` → `application/initschema`。

### 3.1 按 RD 业务分类分包（强制）

业务 handler / service / repo **按与 `doc/rd/<分类>/` 对齐的分类**收拢到 `back_end/projects/<分类>/`，分类内按领域子包划分。禁止再往旧扁平 `projects/<旧作品key>/` 加文件。

| 分类 key | 对应 RD 分类 | 领域包（handler/service/repo 按有则放） |
|----------|--------------|----------------------------------------|
| `baby-journal` | 宝宝手账 | identity, record, growth, gift, explore, backup；service 另有 `who` |
| `drama_walker` | 内容分发用户端 | user, content, monetize, growth |
| `drama_operations` | 配置后台 | product, ad, portrait, page |
| `drama_maker` | 内容制作 | drama, novel, imap, storyjokes |
| `drama_seller` | 分销 | （占位，暂无领域包） |
| `ai-workbench` | AI 工作台 | delivery, skill, secondbrain |
| `data-display` | 数据获取和展示 | datacollect, codelayer, material, abtest, datadisplay |
| `frontier-intel` | 前沿信息获取 | techinfo, intel |
| `wechat-minigame` | 微信小游戏 | （按需追加） |
| `common` | 跨分类共享 | media, video, chat, cmd, debug, router；service: nettool, task, svcerr, sqlop, pcloud, model |

共享包：

| 包 | 路径 | 用途 |
|----|------|------|
| svcerr | `projects/common/service/svcerr` | 跨领域业务错误 |
| sqlkit | `back_end/infra/sqlkit` | SQL Builder 与扫描辅助 |
| identity | `projects/baby-journal/{handler,service,repo}/identity` | 账号/手账/家庭/宝宝合包，避免循环 import |

`projects/common/service/model/` 仍为旧领域模型，禁止扩张；新模型放对应 `projects/<分类>/repo/<领域>/` 或 `back_end/infra/models/`。

基础设施统一落在 `back_end/infra/`；禁止再在顶层放 `utils/`/`logger/`/`context/`/`global/`，禁止再创建 `back_end/repo/{db,cache,rpc,...}`。

### 3.2 历史迁移

`back_end/service/data/` 已迁入业务 repo；原 `dal/` 与顶层 `repo/{db,cache,rpc,sqlkit,models}`、以及 `utils`/`logger`/`context`/`global` 已迁入 `infra/`。扁平业务 `service/<领域>` / `controller/handler/<领域>` / 顶层业务 `repo/<领域>` 已迁入 `projects/`。禁止再创建 `service/data/`、`dal/`、顶层基础设施包、或上述扁平业务路径。

## 4. 依赖方向（必须）

只允许箭头方向的 import（`infra/utils` / `infra/logger` / `infra/context` / `infra/global` 除外，它们可被各层使用）：

```
actions → application/snow_world → projects/*/handler → projects/*/service → projects/*/repo
                                      ↘ views / middleware
                                                              ↘ back_end/infra/{db,cache,rpc,sqlkit,models}
```

跨项目：业务项目可依赖 `projects/common` 与 `back_end/infra/*`；避免无关作品墙项目互相 import。

禁止：

- `handler` import 业务/存储 repo（含 `infra/db/*`、`infra/cache/*`、`infra/rpc/*`、`projects/*/repo/*`）
- `service` import `gin` 或 `application/snow_world`
- 业务 `repo` 及其子包 import `service` 或 `handler`
- `repo` / `infra` 子包 import `application` / `actions`
- 在 `handler` 里写 SQL 或直接 `db.Query`
- 再创建 `back_end/dal/`；mysql 只能在 `infra/db/mysql`
- 再往 `back_end/service/`、顶层 `utils|logger|context|global`、`application/**/controller/handler/` 写包

## 5. 执行流程（往分包写代码时按序）

### 5.1 先定层再落文件

1. CLI 新子命令 → `actions/` + `application/<工具名>/`（挂 `snow <command>`，禁止 `back_end/cmd/` 新 main）
2. HTTP 路由/启停 → `application/snow_world/`；用户端 → `application/drama_walker/`；配置后台 → `application/drama_operations/`；制作 → `application/drama_maker/`；分销 → `application/drama_seller/`
3. URL 入参出参 → `projects/<项目>/handler/<领域>` + 必要时 `views`
4. 「先做什么再做什么」的用例 → `projects/<项目>/service/<领域>`
5. 领域对象与持久化语义 → `projects/<项目>/repo/<领域>`
6. 具体 `INSERT/SELECT`、连接池 → `infra/db/mysql`（或 `infra/db/seaweedfs`）
7. Stripe / LLM / MQ → `infra/rpc/`；ES 等存储 → `infra/db/`；redis/内存缓存 → `infra/cache/`。不要在 service 里直接 new SDK

新功能先对照作品墙选 `<项目>`；对不上任何作品墙入口的 → `common`。

### 5.2 handler 清单（缺一则未完成协议层）

- 用 middleware 公共响应 + `views` 错误码
- 只调用对应领域 `projects/<项目>/service/<领域>`，把 resp 填进 HTTP body
- 不在 handler 里开事务、拼 SQL、调 Feishu/Stripe SDK

### 5.3 service 清单

- 编排 repo / client，处理业务错误
- 不引用 `gin.Context` 作为领域入参（需要的话只传已解析字段或 `context.Context`）

### 5.4 持久化清单

- 表结构变更：`sql/` + `mysql-schema-applier`，不要只改 Go
- 新表：领域仓储写 `projects/<项目>/repo/<领域>/`，连接走 `infra/db/mysql`；不要新建 `service/data/` 或 `dal/`

## 6. 常见失败 → 处理

| 现象 | 原因 | 处理 |
|------|------|------|
| 新接口只加了 handler | 业务规则写在编排层 | 抽出 service，handler 只做流程编排 |
| 在 service 里 `db.Exec` | 跳过 repo | SQL 放到 `projects/<项目>/repo/<领域>` / `infra/db/mysql` |
| 新建 `back_end/dal/` 或把 mysql 挂在非 `infra/db` 路径 | 未对齐 infra | 存储写 `infra/db/<名>/`，缓存写 `infra/cache/`，RPC 写 `infra/rpc/` |
| 新仓储放进 `service/data/` 或顶层 `service/<领域>` | 旧路径已废弃 | 写 `projects/<项目>/repo/<领域>/` |
| 业务文件堆在旧 handler/service/repo 根目录 | 未按作品墙项目分包 | 放入 `projects/<项目|common>/...`；共享错误走 `svcerr`，SQL 辅助走 `infra/sqlkit` |
| 工具函数里出现宝宝/家庭 ID 规则 | utils 被当成业务层 | 逻辑放到 service 或 repo |

## 7. 对应位置

- 规范原文：[飞书 Wiki](https://m17ztitv4v8.feishu.cn/wiki/KStBw1lYyiPanDkpTlcca5VBnSg)
- CLI 入口：[actions.go](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/back_end/actions/actions.go)
- HTTP 应用：[server.go](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/back_end/application/snow_world/server.go)
- handler 示例：[baby.go](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/back_end/projects/baby-journal/handler/identity/baby.go)
- 顶级落盘：[project-layout/SKILL.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/.agent/skills/project-layout/SKILL.md)
- Skill 索引：[agent-skills-index.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/.agent/skills/agent-skills-index.md)
