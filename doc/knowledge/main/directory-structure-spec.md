# 项目目录结构规范

## 1. 总则

本文档规定 `futty_golang` 项目的代码与资源目录的功能划分、命名约定和放置原则。所有新增代码、脚本、SQL、配置、数据文件均需遵循本规范放置到对应目录下。

Agent 落盘时必须 Invoke Skill [project-layout](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/.agent/skills/project-layout/SKILL.md)。架构分层说明见 [architecture-modules.md](./architecture-modules.md)。

## 2. 七个规范顶级目录（强制，名称不可改）

| 目录 | 用途 |
|------|------|
| `front_end` | 前端项目 |
| `ios_app` | ios app 项目 |
| `back_end` | 后端项目 |
| `scripts` | 项目脚本 |
| `sql` | 项目涉及到sql 语句 |
| `doc` | 项目知识库 |
| `data` | 项目用到的数据 |

禁止再造 `frontend/`、`backend/`、`ios/`、`docs/` 等别名目录；禁止把业务文件直接写到仓库根。

```
futty_golang/
├── go.work / go.work.sum / Dockerfile / README.md
├── front_end/                  # 前端项目
│   ├── snow_world/             # 作品墙 React + Vite + TS
│   ├── drama_walker/           # 用户端
│   └── drama_operations/       # 配置后台
├── ios_app/cotton_candy/
├── back_end/                   # 后端 Go module
│   ├── main.go / actions/ conf/
│   ├── application/            # 每独立 Server 一目录：snow_world / drama_walker / drama_operations / …
│   ├── projects/               # 每独立业务一目录：*/{handler,service,repo}
│   └── infra/                  # db cache rpc sqlkit models utils logger context global
├── scripts/ sql/ doc/ data/
```

后端分包强制约定见 [code-packaging-spec.md](./code-packaging-spec.md)。

根目录还可有工作区/产物（不要扩张用途）：`.gitignore`、`.vscode/`、`.cursor/`、`bin/`、`log/`、`leetcode/`。

## 3. 前端代码目录（front_end/）

### 3.1 强制约定

> **所有前端工程（React/Vue/小程序等）必须放置在 `front_end/` 目录下，禁止在项目根目录或其他目录创建前端工程。**

### 3.2 子目录结构

```
front_end/
└── <工程名>/              # 一个独立前端工程一个子目录
    ├── public/            # 静态资源（浏览器直访问，不经过打包）
    │   └── images/        # 页面插画、图标等
    ├── src/
    │   ├── assets/        # 需要打包的静态资源（SVG、样式、字体等）
    │   ├── components/    # 可复用组件（Navbar/CatFollower 等）
    │   ├── pages/         # 路由页面（每页一个子目录或一对 .tsx+.css）
    │   ├── config/        # 配置（API baseURL、环境变量映射等）
    │   ├── App.tsx        # 路由配置 & 根组件
    │   └── main.tsx       # 入口
    ├── index.html
    ├── vite.config.ts     # 或 webpack.config.js 等构建配置
    ├── package.json
    └── tsconfig.json
```

### 3.3 新增前端工程流程

1. 在 `front_end/` 下新建目录，命名格式：`<项目代号>` 或 `<产品线>-<用途>`，例如 `snow_world`、`admin-dashboard`。
2. 初始化工程（`npm create vite@latest` 或其他脚手架）。
3. 在 `doc/knowledge/main/architecture-modules.md` §6 前端路由表中补充说明。
4. 若该工程调用后端 API，在对应 `doc/knowledge/domain/<领域>/overview.md` §3.2 下游调用方中登记。

## 3.5 iOS App 目录（ios_app/）

> **所有 iOS / Xcode / Swift 工程必须放在 `ios_app/`，禁止与 `front_end/` 网页工程混放，禁止在仓库根新建 `ios/`。**

当前工程：`ios_app/cotton_candy/`。

## 4. 脚本目录（scripts/）

### 4.1 强制约定

> **所有自动化脚本（Shell、Python、Node 等）必须放置在 `scripts/` 目录下，禁止散落在项目根目录或其他业务代码目录中。**
>
> 历史遗留目录：
> - `bash/`（Shell 脚本）→ 建议逐步迁移至 `scripts/`
> - `pytool/`（Python 工具）→ 建议逐步迁移至 `scripts/`
> - 根目录 `*.sh`（`build.sh`、`start.sh`、`load.sh`、`install_package.sh` 等）→ 建议逐步迁移至 `scripts/`

### 4.2 子目录结构建议

```
scripts/
├── *.sh / *.py              # 跨领域通用脚本（放根下即可，若量少无需再分层）
│
├── build/                   # 构建相关
│   └── build_snow.sh
├── deploy/                  # 部署相关
│   └── start_all.sh
├── data-migration/          # 数据迁移/导入
│   └── import_images_to_seaweedfs.sh
├── validation/              # 验证/质量检查
│   └── validate_skill.sh
└── tooling/                 # 开发工具脚本
    ├── install_tools.sh
    └── add_vim-go.sh
```

### 4.3 脚本命名规范

- 语义化命名：`<动作>_<对象>[_<环境>].sh`，例如 `import_images_to_seaweedfs.sh`、`validate_skill.sh`、`start_all.sh`。
- 可执行权限：需要直接执行的脚本 `chmod +x`，并在文件首行添加 Shebang（`#!/bin/bash`、`#!/usr/bin/env python3` 等）。

## 4.5 SQL 目录（sql/）

> **项目涉及到的 SQL 语句（DDL/DML/dump）必须放在 `sql/`。schema 变更不能只改 Go 字符串，须同步更新 `sql/`（当前主文件 `sql/snow_schema.sql`）。**

禁止把独立 `.sql` 写进 `back_end/` 或 `doc/` 充当执行脚本；知识库里可以引用/摘录，源文件仍在 `sql/`。

## 5. 后端业务代码目录（back_end/）

> **所有 Go 服务源码必须放在 `back_end/`。禁止再创建 `dal/`、顶层扁平 `service/<领域>`、或把业务 handler 塞回 application。** 路径均相对 `back_end/`。分包约束全文：[code-packaging-spec.md](./code-packaging-spec.md)。Agent 必须 Invoke [backend-layering](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/.agent/skills/backend-layering/SKILL.md)。

### 5.1 application/ — 独立 Server

```
application/
├── snow_world/              # Snow World API：server.go / router.go / controller/{middleware,views}
├── drama_walker/            # 用户端 API :8883
├── drama_operations/        # 配置 API :8886
├── drama_maker/             # 制作 API :8884
├── drama_seller/            # 分销空壳 :8885
└── initschema/              # schema 工具应用
```

- 新增独立 HTTP 进程 → 新建 `application/<名>/`，在 `actions/` 挂 CLI。
- 路由只做注册；业务 handler 在 `projects/*/handler/`。

### 5.2 projects/ — 独立业务功能

```
projects/<project>/
├── handler/<领域>/          # 流程编排
├── service/<领域>/          # 业务逻辑
└── repo/<领域>/             # 抽象业务对象存储（可无）
```

- project 与 `doc/rd/<分类>/` 同名（baby-journal / drama_walker / drama_maker / drama_seller / …）；跨分类复用 → `common`。
- handler 禁止 import repo / `infra/db`；须调 service。
- 账号/手账/家庭/宝宝合在 `projects/baby-journal/.../identity`。

### 5.3 infra/ — 基础设施

```
infra/
├── db/ cache/ rpc/ sqlkit/ models/
└── utils/ logger/ context/ global/
```

- 存储 → `infra/db/<名>/`；缓存 → `infra/cache/`；RPC → `infra/rpc/<名>/`。
- 配置：`infra/global` + `actions` 的 `initClientResource`。

### 5.4 actions/

CLI action 与进程级 init；新增 `snow xxx` 子命令注册在 `main.go`。禁止新建 `back_end/cmd/<tool>/main.go` 独立二进制（与 snow_world 一样走 actions + application）。

## 6. 配置、数据、日志目录

### 6.1 conf/ — 配置文件（在 back_end/conf/）

```
back_end/conf/
├── snow.conf                # 主配置（JSON 格式：MySQL/日志/HTTP 端口等）
└── nginx_conf/              # Nginx 反向代理配置
```

- 新增配置项 → 修改 `back_end/infra/global/config.go` 结构体 + `back_end/conf/snow.conf` 示例。
- 若新增独立子服务配置，放 `conf/<服务名>/` 下。

### 6.2 data/ — 本地静态数据文件

> 与 Go 代码包严格区分：
> - `data/`（项目根）= **静态数据文件**（IP 库、照片、二进制资源、模型文件等）
> - `back_end/projects/*/repo/` = **业务对象仓储**
> - `back_end/infra/{db,sqlkit,...}` = **存储 client / SQL 辅助**

```
data/
├── ip2region_v4.xdb
├── baby-growth/             # 手账媒体（image/audio/video）
├── backup/                  # 备份 zip
├── pet/                     # 桌面宠物 .riv 等
├── picture/                 # 本地照片库
└── game_material/
```

具体建议子目录分类见 `architecture-modules.md` §3.1 项目级数据目录。

### 6.3 日志目录

| 目录/文件 | 功能 | 说明 |
|----------|------|------|
| `log/*.log`、`*.pid` | 运行时日志输出目录 | `snow_backend.log`、`snow_frontend.log` 等；可加入 `.gitignore` |
| `infra/logger/` | 日志封装代码 | `Debug/Notice/Warn` 分级 + logrus 实现 |

## 7. 文档 & 知识库目录（doc/）

知识库 `doc/knowledge/` **只保留三个子目录**：`main`、`domain`、`base`。每个目录只保留一个索引，命名为**路径名-index**（如 `knowledge-main-index.md`）。禁止再使用裸名 `index.md` 作知识库索引；禁止在 knowledge 下再建 methodology / personal / candidate。

```
doc/
├── doc-index.md             # doc 根索引
│
├── knowledge/               # ★ 知识库（仅三子目录）
│   ├── knowledge-index.md   # knowledge 层唯一索引
│   ├── main/                # 项目总体设计、模块架构、代码整体分层、基础规则
│   │   ├── knowledge-main-index.md
│   │   ├── project-overview.md
│   │   ├── architecture-modules.md
│   │   ├── code-packaging-spec.md
│   │   ├── directory-structure-spec.md   ← 本文件
│   │   └── ai-delivery.md                # Agent 交付：CLI 门禁真源
│   ├── domain/              # 与 rd/projects 分类同名；子领域未规定的以 domain 为准
│   │   ├── knowledge-domain-index.md
│   │   └── <分类-slug|common>/
│   │       ├── knowledge-domain-<分类>-index.md  # 该分类唯一索引
│   │       └── overview.md 等（总体设计/架构/规则/概念；可含子主题 md）
│   └── base/                # 接口、协议、存储等基础内容
│       ├── knowledge-base-index.md
│       ├── http-api.md / db-schema.md / storage-protocol.md / …
│
├── rd/                      # 需求四件套（与 knowledge 同级，不占用三目录）
│   ├── rd-index.md
│   └── <分类-slug>/         # 业务分类层（见 §7.1）
│       ├── <分类-slug>-index.md
│       └── RD<编号>-<名称>/ # 单个需求四件套
├── template/                # 文档模板（与 knowledge 同级）
└── .agent/                  # AI Agent 配置
    ├── agent-index.md
    ├── skills/
    └── command/
```

详细规范见 `knowledge-builder` Skill。

### 7.1 `doc/rd/` 分类层级 + 四件套硬约束

落盘路径：`doc/rd/<分类-slug>/RD<NNN>-<名称>/`。

| 分类-slug | 中文分类 | 后端项目 |
|-----------|----------|----------|
| `baby-journal` | 宝宝手账 | `back_end/projects/baby-journal/` |
| `drama_walker` | 内容分发用户端 | `back_end/projects/drama_walker/` |
| `drama_operations` | 配置后台 | `back_end/projects/drama_operations/` |
| `drama_maker` | 内容制作 | `back_end/projects/drama_maker/` |
| `drama_seller` | 分销 | `back_end/projects/drama_seller/` |
| `ai-workbench` | AI 工作台（Skill、AI 工作流、知识库） | `back_end/projects/ai-workbench/` |
| `data-display` | 数据获取和展示 | `back_end/projects/data-display/` |
| `frontier-intel` | 前沿信息获取 | `back_end/projects/frontier-intel/` |
| `wechat-minigame` | 微信小游戏 | `back_end/projects/wechat-minigame/` |

每个分类目录有 `<分类-slug>-index.md`；总索引为 `doc/rd/rd-index.md`。  
**RD 序号按分类独立从 RD001 递增**（跨分类可同号）。跨分类共享代码仍放 `back_end/projects/common/`。

每个 `RD<NNN>-<名称>/` **必须**包含：

| 文件 | 约束摘要 |
|------|----------|
| `requirement.md` | 写清需求背景、业务场景、业务功能、交互流程 |
| `tech-design.md` | 写清系统架构、技术方案、功能拆解、接口协议 |
| `progress.md` | 拆分具体任务，按完成状态勾选跟踪进度 |
| `test-cases.md` | 罗列测试 Case；每条含场景、操作步骤、预期结果、测试完成情况 |
| `rd-RD<NNN>-<名称>-index.md` | 登记上述文档链接 |

开新需求走 `rd-workflow`；缺件不算文档齐全。

推进已有 RD 的七段门禁走 `delivery-workflow`；规则见 [ai-delivery.md](./ai-delivery.md)。单次 Agent 施工可写 `.scratch/<feature>/`，人确认后再并回本目录。仓库根 `GLOSSARY.md`、`docs/adr/`、`docs/agents/` 为 Matt/pstack 约定，不替代 `doc/rd/`。

## 8. 历史遗留目录（后续清理建议）

以下目录为历史遗留，**禁止再向其中新增代码**，并建议后续按对应原则清理/迁移：

| 目录 | 现状 | 建议动作 |
|------|------|---------|
| `rpc/`（仓库根历史目录） | 与 `infra/db/es` 等可能重复的历史客户端 | 删除历史根目录 `rpc/`，只保留 `infra/rpc` |
| `bash/` | 早期 Shell 脚本集合（`send_msg.sh`、`upload_file.sh` 等） | 按 §4 脚本命名规范迁移至 `scripts/` 对应子目录 |
| `pytool/` | `downloader.py`、`fund_data.ipynb` 等 Python 工具 | 迁移至 `scripts/tooling/` 或 `scripts/data-migration/` |
| `static/` | `home.html`、`sweety.html` 等早期静态页面 | 功能已由 `front_end/` 替代；确认无引用后归档或删除 |
| `bak/` | `.bak` 备份文件 | 禁止提交重要代码；确认无用后删除 |
| `leetcode/`、`libfun/` | 算法练习/库函数测试 | 不进入生产构建；如需保留可新建 `sandbox/` 统一放置 |
| 根目录 `*.sh`（`build.sh`、`start.sh` 等） | 零散脚本 | 按 §4 迁移至 `scripts/` 对应子目录 |
| 根目录 `feishu_cli_intro.md` | 飞书 CLI 介绍文档 | 已复制至 `doc/knowledge/main/tools-feishu-cli-intro.md`，根目录版本确认无用后删除 |

## 9. 新增文件/目录放置决策流程

当需要在项目中新增代码或文件时，按以下顺序判断放置位置：

```
新增内容是什么？
├─ 前端工程 / 前端页面 / 前端组件  → front_end/<工程名>/
├─ iOS / Xcode / Swift             → ios_app/<工程名>/
├─ Shell / Python / Node 项目脚本  → scripts/
├─ SQL 语句 / schema dump          → sql/
├─ 需求文档 / 知识 / 模板 / Skill  → doc/
├─ Agent 单次施工票 / spec         → .scratch/<feature>/（非正式 RD）
├─ 运行时数据 / 媒体 / 备份 / 模型 → data/
│
├─ 独立 Server 启停 / 路由 / 中间件 / views → back_end/application/<server>/
├─ 业务流程编排（Handler）          → back_end/projects/<project>/handler/<领域>/
├─ 业务逻辑（Service）              → back_end/projects/<project>/service/<领域>/
├─ 业务对象存储（Repo）             → back_end/projects/<project>/repo/<领域>/
├─ 持久化存储 client（mysql/es/…）  → back_end/infra/db/<名称>/
├─ 缓存（redis/localcache/LRU）     → back_end/infra/cache/
├─ 三方 RPC（llm/mq/…）            → back_end/infra/rpc/<名称>/
├─ 跨领域通用工具函数               → back_end/infra/utils/
├─ 全局配置 / 全局客户端            → back_end/infra/global/
├─ CLI 子命令实现                   → back_end/actions/ + application/<工具名>/
├─ 请求上下文 / 日志聚合            → back_end/infra/context/
└─ 日志封装实现                     → back_end/infra/logger/
```

## 10. 更新记录

| 日期 | 更新人 | 更新内容 |
|------|-------|---------|
| 2026-11-29 | AI | 链到 ai-delivery.md；§7.1 / §9 补充 Scratch vs RD |
| 2026-11-29 | AI | §7.1：rd 增加分类层级 `doc/rd/<分类-slug>/RD…/` |
| 2026-11-14 | AI | §7.1：rd 目录强制四件套（requirement / tech-design / progress / test-cases）+ 索引 |
| 2026-11-14 | AI | 对齐 application/projects/infra；新增 code-packaging-spec；handler=流程编排、service=业务逻辑、repo=对象存储 |
| 2026-10-03 | AI | repo 下三分 db/cache/rpc：存储进 db，缓存进 cache，其余进 rpc |
| 2026-10-03 | AI | 对齐现行七目录：front_end / ios_app / back_end / scripts / sql / doc / data；后端路径统一到 back_end/ |
| 2026-09-12 | AI | 初始版本：明确 front_end/ 与 scripts/ 强制目录，梳理各代码目录功能与放置原则，列出历史遗留目录清理建议 |
