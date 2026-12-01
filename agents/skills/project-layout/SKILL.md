---
name: "project-layout"
description: "本项目根目录落盘规范：front_end/ios_app/back_end/scripts/sql/doc/data/agents。Invoke when creating, moving, or writing any project file, scaffolding, or choosing where a new path should live. New skills must go under agents/skills/."
---

# Project Layout（本项目目录规范）

后续在本项目**输出/新建/移动任何文件**时必须遵守本规范。路径一律相对仓库根目录。

## 1. 作用与触发时机

| 场景 | 是否必须 Invoke |
|------|----------------|
| 新建源码、配置、脚本、SQL、文档、数据文件 | 是 |
| 新建 / 修改 Skill 或 command | 是（必须落 `agents/`） |
| 选路径 / 建目录 / 搬家 / 脚手架 | 是 |
| 只改已有文件内容、不新增路径 | 否（已在正确目录内则无需再判） |

落盘前先定顶级目录，禁止把业务文件直接写到仓库根。

## 2. 前置检查

- [ ] 确认目标路径落在下表规范目录之一（或明确的例外）
- [ ] 不把 SQL 塞进 `back_end/`、不把脚本塞进 `doc/`、不把运行时数据塞进源码树
- [ ] 知识库正文只写 `doc/`；**Skill / command 只写 `agents/`**（禁止已废弃的 `doc/.agent/`）

## 3. 规范目录（必须使用用户给定名称）

| 目录 | 用途（原文） | 写入什么 | 不要写入 |
|------|--------------|----------|----------|
| `front_end` | 前端项目 | Web/Vite/React 等前端源码与前端配置 | 后端 Go、原生 iOS、SQL dump |
| `ios_app` | ios app 项目 | iOS / Xcode / Swift 工程 | 网页前端、服务端 |
| `back_end` | 后端项目 | Go 服务、handler、service、DAL、后端配置 | 前端页面、仓库级 shell、独立 SQL 脚本 |
| `scripts` | 项目脚本 | 启动/构建/导入/校验等项目脚本 | 业务源码、知识库正文、SQL DDL 正文 |
| `sql` | 项目涉及到sql 语句 | DDL/DML/dump、可重复执行的 SQL | 用 SQL 字符串硬编码替代独立 `.sql`（schema 变更应同时落 `sql/`） |
| `doc` | 项目知识库 | 知识库、RD、模板（**不含 Skill/command**） | Skill、command、可执行代码、运行时媒体 |
| `agents` | Agent 配置（仓库根） | Skill、command、agent 索引 | 业务源码、知识库正文 |
| `data` | 项目用到的数据 | 本地媒体、备份 zip、模型/静态数据文件 | 源代码、文档、可复用脚本 |

### 3.1 现有落点（保持，不要平行再造一套）

- 前端：`front_end/snow_world/`、`front_end/drama_walker/`、`front_end/drama_operations/`
- iOS：`ios_app/cotton_candy/`
- 后端入口：`back_end/main.go`；HTTP：`back_end/application/snow_world/`（内部再走 `backend-layering`）
- 启动脚本：`scripts/start_all.sh`
- Schema dump：`sql/snow_schema.sql`
- Skill：**必须** `agents/skills/<name>/SKILL.md`（`.cursor/skills` / `.trae/skills` 为软链；**后续新建一律先落此目录**）
- command：`agents/command/`
- Agent 索引：`agents/agent-index.md`
- 手账媒体等：`data/baby-growth/` 等子目录

### 3.2 判定流程

1. 文件是页面/组件/CSS/前端构建配置 → `front_end/`
2. 文件是 iOS 工程或 Swift/ObjC → `ios_app/`
3. 文件是 Go 服务或后端 conf → `back_end/`
4. 文件是可执行/可复用的项目脚本（`.sh` 等）→ `scripts/`
5. 文件是 SQL 语句或 schema dump → `sql/`
6. 文件是 Skill（`SKILL.md` / skill 目录）→ `agents/skills/`（走 skill-factory）
7. 文件是 Agent command → `agents/command/`
8. 文件是说明/PRD/知识/模板 → `doc/`
9. 文件是运行或展示用的数据（图/音视频/zip/xdb 等）→ `data/`
10. 都不符合 → **先问用户**，不要在根目录发明新的业务顶级目录

### 3.3 禁止

- 在仓库根新建业务源码或业务数据文件
- 把 Skill / command 写到 `doc/`、已废弃的 `doc/.agent/`、用户全局 skills 或软链目录实体文件
- 把 `.sql` 只写在对话里或只改 Go 字符串、不更新 `sql/`
- 把启动/运维脚本写进 `back_end/` 或 `front_end/`
- 把知识库 md 写到 `front_end/` / `back_end/` / 根目录
- 把上传/备份/素材数据写进 `doc/` 或源码目录
- 再造 `frontend/`、`backend/`、`ios/`、`docs/` 等别名目录

### 3.4 根目录允许存在（不要扩张用途）

工作区文件：`go.work`、`Dockerfile`、`README.md`、`.gitignore`、`.vscode/`、`.cursor/`、`agents/`。  
产物/日志：`bin/`、`log/`。历史练习：`leetcode/`。这些不是业务落盘目录，新增业务不要往里塞。

## 4. 常见失败 → 处理

| 现象 | 原因 | 处理 |
|------|------|------|
| 新页面写到仓库根或 `back_end/` | 未按类型分流 | 挪到 `front_end/snow_world/` |
| 建表 SQL 只改了 Go | 忘记 `sql/` | 同步 `sql/`（通常 `snow_schema.sql`） |
| Skill 写到 `~/.cursor/skills`、`doc/` 或软链实体 | 绕过本仓库 Skill 机制 | 只写 `agents/skills/` |
| command 写到已废弃的 `doc/.agent/command` | 旧路径 | 挪到 `agents/command/` |
| 测试图放进 `front_end/public` 长期堆积 | 把数据当源码 | 放到 `data/` 再按需引用 |

## 5. 对应位置

- 本 Skill：[SKILL.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/agents/skills/project-layout/SKILL.md)
- Skill 索引：[agent-skills-index.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/agents/skills/agent-skills-index.md)
- Agent 总索引：[agent-index.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/agents/agent-index.md)
- 知识库入口：[doc-index.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/workspace/doc/doc-index.md)
- 架构总览：[architecture-modules.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/workspace/doc/knowledge/main/architecture-modules.md)
