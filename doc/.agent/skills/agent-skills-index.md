# .agent-skills 索引

存放 TRAE Agent skill 文件目录。当前所有 skill 已从 `.trae/skills/` 迁移至此，
`.trae/skills/` 已改为软链接 → `doc/.agent/skills/`，实现 skill 与知识库 doc 一体化管理。

## Skill 目录结构

每个 Skill 文件夹名=调用名，内部至少包含 `SKILL.md`（描述+工作流+注意事项）：

```
doc/.agent/skills/
├── agent-skills-index.md          # 本索引文件
├── feishu-cli/                    # 飞书 CLI 集成技能
│   └── SKILL.md                   # 安装 lark-cli、配置、云文档/消息/表格/日历/邮件用法
├── knowledge-aware/               # 知识库联动（先读 main/domain/base；用户要求才同步）
│   └── SKILL.md                   # 三目录读取顺序/同步映射/路径名-index 规范
├── knowledge-builder/             # 知识库目录与文档骨架构建
│   └── SKILL.md                   # 仅 main/domain/base；每目录唯一路径名-index
├── local-deployer/                # 本地部署与启动全栈服务
│   └── SKILL.md                   # scripts/start_all.sh 统一启动：start/stop/restart/status/logs/health
├── mysql-schema-applier/          # MySQL 容器内建表/扩表/schema 同步助手
│   └── SKILL.md                   # 双轨验证（SQL dump直导+Go InitSchema）+ 列/索引/字符集/幂等 5项校验
├── rd-workflow/                   # RD 需求落地：对照 RD005；新增功能 = 需求→技术→代码→progress
│   └── SKILL.md                   # 开新需求 / 已有 RD 加功能：先改 PRD+Tech，代码完成后再勾 progress
├── skill-factory/                 # Skill 工厂：创建本项目自定义 Skill（强制写入此目录）
│   └── SKILL.md                   # 6 步标准流程 + frontmatter/命名/查重/索引约束
├── stripe-cli/                    # Stripe 官方 CLI 安装/登录/沙箱/Webhook/资源 API
│   ├── SKILL.md                   # 安装登录、sandbox、listen/trigger、payment_intents/checkout
│   └── references/
│       └── commands.md            # trigger 事件、listen flags、嵌套参数、插件补充
├── project-layout/                # 本仓库顶级目录落盘规范
│   └── SKILL.md                   # front_end / ios_app / back_end / scripts / sql / doc / data
├── backend-layering/              # back_end 分包分层规范
│   └── SKILL.md                   # 领域分包 handler/service/repo + db/cache/rpc
├── ai-coding-landscape/           # 检索当前 AI Coding 主流思路与落地
│   ├── SKILL.md                   # 知识库 / 流程 / harness / 应用方式 检索步骤与报告模板
│   └── references/
│       └── catalog.md             # 基线目录：思路、开源库、落地 case、来源
├── overseas-payment-research/     # 海外支付平台调研
│   ├── SKILL.md                   # 九维调研步骤：能力、概念、价格、接入、促销、扣费失败、汇率
│   └── references/
│       └── dimensions.md          # 维度定义、报告骨架、官方入口
├── delivery-workflow/             # 需求到部署就绪的七段 Delivery Gate
│   └── SKILL.md                   # Delivery CLI 为唯一真源；先 next；RD vs Scratch；人批 CR
├── visual-research-doc/           # 调研/技术方案可视化整理（适量图+表+附录）
│   ├── SKILL.md                   # 图文表混排；图题不进目录；附录原始参考
│   └── references/
│       └── diagram-catalog.md     # 图类型选型、数量与目录规则、飞书/本地写法
├── illustrated-doc/               # 通用图文文档生成（四类可视化+名词解释）
│   ├── SKILL.md                   # 流程/架构/对象关系/对照表映射；文字简练；新名词必释
│   └── references/
│       └── visual-mapping.md      # 四种图模板、图题规则、名词解释表格式
└── tech-info-summarize/           # RD027 技术信息五维摘要回写
    └── SKILL.md                   # pending 拉取 → 摘要 → PATCH
```

## Skill 详细清单

| # | Skill 名 | 触发场景（何时 Invoke） | 入口链接 |
|---|---------|----------------------|---------|
| 1 | **feishu-cli** | 用户要求安装/使用 Feishu/Lark CLI、创建云文档/表格、发飞书消息/日历/邮件/审批等 | [feishu-cli/SKILL.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/.agent/skills/feishu-cli/SKILL.md) |
| 2 | **knowledge-aware** | 新增/修改/删除代码、阅读代码需整体背景、架构/接口/协议/配置/启动/新需求落地等**必须先读 doc/knowledge 三目录（main/domain/base）**；代码改完**不**主动输出同步清单，仅用户明确要求同步时才写入；索引一律「路径名-index」 | [knowledge-aware/SKILL.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/.agent/skills/knowledge-aware/SKILL.md) |
| 3 | **knowledge-builder** | 用户要求创建/更新项目知识库或 `doc/knowledge` 目录结构时：知识库**只保留 main/domain/base**；main=总体设计/模块架构/整体分层/基础规则；domain=领域设计/分层/业务规则与概念（子领域未规定以 domain 为准）；base=接口/协议/存储；**每目录仅一个路径名-index** | [knowledge-builder/SKILL.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/.agent/skills/knowledge-builder/SKILL.md) |
| 4 | **local-deployer** | 用户要求启动/部署/重启/停止服务、排查服务启动问题（后端 8882 + 前端 5173 + MySQL/ES/Kibana）| [local-deployer/SKILL.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/.agent/skills/local-deployer/SKILL.md) |
| 5 | **rd-workflow** | 用户要求**开新需求/立项/写 PRD/开 Tech Design/写测试 Case/给已有 RD 加功能/更新进度**。每个 RD **四件套**：requirement（背景/场景/功能/交互）+ tech-design（架构/方案/拆解/接口）+ progress（任务勾选）+ test-cases（场景/步骤/预期/完成情况）。已有 RD 新增功能：先改文档 → 再写代码 → **完成后**勾 progress 与测试 Case。 | [rd-workflow/SKILL.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/.agent/skills/rd-workflow/SKILL.md) |
| 6 | **skill-factory** | 用户要求**创建/新增/构建 Skill**、设置 Skill 模板、为本项目定制 Skill（注意：与全局 builtin skill-creator 共存，本项目优先走 factory 强制写入本目录机制） | [skill-factory/SKILL.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/.agent/skills/skill-factory/SKILL.md) |
| 7 | **mysql-schema-applier** | 用户要求**建表 / 导入表 / 初始化数据库 / 同步 schema / 应用 DDL**到 `snow` 库；自动走 snow_mysql Docker 容器优先 + 本机 MySQL fallback，双轨验证（第一轨静态 SQL dump 直导 + 第二轨 Go InitSchema 与后端启动链路同源）+ 列数/索引/字符集/幂等 5 项校验，强制 utf8mb3 + BIGINT UNSIGNED unix ms + (status, deleted_at) 软删除双字段三条红线。 | [mysql-schema-applier/SKILL.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/.agent/skills/mysql-schema-applier/SKILL.md) |
| 8 | **stripe-cli** | 用户要求**安装/使用 Stripe CLI**、`stripe login` / `sandbox create`、本地 `listen --forward-to` Webhook 联调、`trigger` 测试事件、或用 CLI 操作 customers / payment_intents / checkout sessions 等资源 API；默认强制 test/sandbox，禁止未授权 live 写操作。 | [stripe-cli/SKILL.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/.agent/skills/stripe-cli/SKILL.md) |
| 9 | **project-layout** | 在本项目**新建/移动/输出文件**、选路径、建目录、脚手架时必须遵守顶级目录：`front_end` 前端、`ios_app` iOS、`back_end` 后端、`scripts` 脚本、`sql` SQL、`doc` 知识库、`data` 数据 | [project-layout/SKILL.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/.agent/skills/project-layout/SKILL.md) |
| 10 | **backend-layering** | 在 `back_end/` **新增/改写/移动 Go 代码**、加 HTTP 接口或仓储时必须遵守分包分层：`actions` CLI、`application/snow_world` 路由；业务落 `projects/<作品墙|common>/{handler,service,repo}/<领域>`；共享 `svcerr`；基础设施 `infra/{db,cache,rpc,sqlkit,models,utils,logger,context,global}` | [backend-layering/SKILL.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/.agent/skills/backend-layering/SKILL.md) |
| 11 | **ai-coding-landscape** | 用户询问 **AI Coding 主流方式 / 落地 / 新思路 / 成熟应用模式 / 优缺点**、知识库、规格流程、**harness**，或应用方式（计划模式、worktree、云端 issue、MCP、hooks、评审）时，检索思路、开源库与落地 case。应用模式必须写怎么用、优点、缺点，且每条利弊附来源；基线目录必须再经实时检索核对，不直接改仓库 | [ai-coding-landscape/SKILL.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/.agent/skills/ai-coding-landscape/SKILL.md) |
| 12 | **overseas-payment-research** | 用户要求调研**海外支付平台**（苹果 App Store、Google Play、Stripe、PayPal 等）的能力、基础概念、商品价格、接入、一次性与订阅促销、扣费失败、支付方式和汇率时，按官方文档成文。安装或联调 Stripe CLI 不走本 Skill | [overseas-payment-research/SKILL.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/.agent/skills/overseas-payment-research/SKILL.md) |
| 13 | **delivery-workflow** | 用户要求**从需求做到部署就绪**、检查某个 RD 下一阶段，或落地本仓 AI 交付工作流。先跑 Delivery CLI `next`，只做下一阶段；页面/自述不算 All Passed。开新需求仍走 rd-workflow；只启动服务仍走 local-deployer | [delivery-workflow/SKILL.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/.agent/skills/delivery-workflow/SKILL.md) |
| 14 | **visual-research-doc** | 用户要求**整理/重写调研或技术方案文档**、飞书文档「可视化 / 加流程图 / 用图表呈现」、或点名架构图、数据流转、状态机、ER 图时：适量流程图/架构图（建议 3～6 张，非全文皆图）、对照用表、**图题/表题不进目录**、文末附录原始参考；写入飞书走 feishu-cli | [visual-research-doc/SKILL.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/.agent/skills/visual-research-doc/SKILL.md) |
| 15 | **illustrated-doc** | 用户要求**生成/撰写/起草文档**，或文档需配**流程图、架构图、对象关系图、功能/数据对照表、名词解释**时：有流程必画流程图、有架构必画架构图、有对象关系必画关系图、有对比必用表；文字准确简练；新名词必须有名词解释。调研飞书重写优先 visual-research-doc；RD 立项走 rd-workflow | [illustrated-doc/SKILL.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/.agent/skills/illustrated-doc/SKILL.md) |
| 16 | **tech-info-summarize** | 用户要求**技术信息摘要**、补 RD027 pending 条目的应用场景/原理/指标/局限，或说「给技术信息补摘要」时：拉 pending → 写四维 → PATCH 回写 | [tech-info-summarize/SKILL.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/.agent/skills/tech-info-summarize/SKILL.md) |










## 关键说明

1. **链接机制**：`/项目根/.trae/skills/` → 符号链接 → `/项目根/doc/.agent/skills/`，
   TRAE 运行时从 `.trae/skills/` 读取 skill，实际编辑维护只需修改 `doc/.agent/skills/` 下的源文件。**禁止**直接向 `.trae/skills/` 写入真实文件，必须走本目录。
2. **索引命名规范**：遵循 knowledge-builder 规范，索引文件名使用 `路径-` 格式，本索引即 `agent-skills-index.md`。
3. **同步规范**：修改/新增任一 Skill 的 SKILL.md 后，需在 knowledge-aware 输出知识库同步清单，得到用户确认后同步更新本索引文件与相关 doc。
4. **新增 Skill 标准化入口**：请使用 `skill-factory` 按 6 步流程创建（确认要素 → frontmatter → 正文骨架 → 写入本目录 → 更新本索引表格 → 3 项验证），避免手工散建。
5. **查重说明**：禁止与本索引 1~5 重名，禁止与全局 builtin（`skill-creator`、`code-review`、`debugger`、`generate-mini-app`、`feishu-cli`、`local-deployer`、`knowledge-aware`、`knowledge-builder`）同名，必要时加 `project-` / 领域前缀。
6. **构建规范 & 自动化验证（关键工具）**：
   - 完整规范文档（3 层架构/黄金公式/L0 L1 L2 三级验证清单/评分卡）：[doc/knowledge/base/skill-build-and-validate.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/knowledge/base/skill-build-and-validate.md)
   - 一键验证脚本（L0 12 项 100% 自动化 + L1 6 项启发式）：`./scripts/validate_skill.sh <skill-name|all>`，位置 [scripts/validate_skill.sh](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/scripts/validate_skill.sh)
   - 当前本项目 5 个 Skill 基线：FAIL=0，L0 60/60=100%，L1 24/24=96%，综合 5 个 A+。每次新增/修改 Skill 后必跑。

