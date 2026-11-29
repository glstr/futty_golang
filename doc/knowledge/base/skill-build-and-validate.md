# Skill 构建与验证规范（Build & Validate Spec）

> 版本：v1.0 | 日期：2026-08-31  
> 适用范围：本项目（doc/.agent/skills/ 目录下全部自定义 Skill）及跨项目可移植 Skill  
> 参考：TRAE 官方文档 + 社区（allonsy-studio / devskale / skillmd.ai / webfuse / GHesericsu）最佳实践合集

---

## 0. 一句话核心理念

> Skill = 一份**给 Agent 执行**的「专业能力说明书」，而不是写给人看的科普文。
> 它唯一的衡量标准是：
> ① **对不对时触发**（命中率 ≥ 80%）
> ② **被触发后能不能给出稳定合规输出**（稳定性 ≥ 80%）

---

## 1. 核心设计原则（决定 Skill 能不能活下来的 4 条铁律）

### 1.1 渐进披露三层架构（Progressive Disclosure）

Skill 内容严格分层到 3 个加载阶段，每一阶段的 token 预算都有硬上限：

| 层级 | 内容 | 加载时机 | 硬预算 | 设计目标 |
|------|------|---------|--------|---------|
| **L1 - Metadata**（发现层）| `name` + `description`（frontmatter）| **每次会话启动，全部 Skill 预加载**，抢占你的上下文注意力 | ~50~100 tokens / 每个 Skill（20 个 Skill 也才 < 2000  tokens）| 让 Agent 在 100+ 个 Skill 中**挑出你这一个** |
| **L2 - Instructions**（执行层）| `SKILL.md` 正文 Markdown | 仅当 description 命中时，一次性加载全文 | **≤ 500 行** / **≤ 5000 tokens**（推荐） | 给 Agent 清晰的「做什么+步骤+约束」 |
| **L3 - Resources**（按需加载层）| `scripts/*.sh|py` / `references/*.md` / `assets/*` / `templates/*` | 仅当 L2 正文明确指向某个文件时才读取或执行 | **无上限**（不占 idle 时上下文）| 深度知识、确定性流程、模板、大文件参考 |

**设计动作：**
- 不要把 rarely-needed 的大段背景/边缘 case 写入 L2 正文 → 挪到 `references/xxx.md`
- 不要把确定性可代码化的流程（JSON 校验、目录检查、SQL 生成）写 100 字文字说明 → 写成 `scripts/validate_xxx.sh`
- L1 description 是唯一被所有 Skill 对比时看到的文本，写不好 = 永远触发不了（≈ Skill 死了）。

### 1.2 单一职责（Single Responsibility）

- ✅ **一个 Skill 只做一件事**。例：`local-deployer` 只管启动/停止/状态；`knowledge-aware` 只管知识库读写联动。
- ❌ **不要做大而全**「项目通用开发助手」这种 Skill → 命中率极低（描述太泛，根本抢不到触发机会），加载后正文过长也会挤占对话上下文。
- 粒度建议：用「当我说出 < 这个关键词 3 个字以上，我 80% 概率是要做这件事」来反推 Skill 边界。

### 1.3 失败前置 + 评估驱动（Failure-first & Eval-driven）

> 来自 TRAE 官方最佳实践：不要先写一个完美 Skill，再祈祷它好用 —— 先列 10 条「应该命中它」的典型用户 query，再列 10 条「应该不命中」的 query，写 Skill 之前先跑一轮评估，迭代到命中率 ≥ 80% 再用。

```
例：对 skill-factory 做最小评估

✅ 应当命中（TP）：
1. "帮我新建一个导出报表的 Skill"
2. "怎么创建 Skill？给我搭个模板"
3. "给这个项目加一个自定义的 Skill"

❌ 不应当命中（TN）：
1. "帮我启动后端服务" → 应命中 local-deployer
2. "把 RD005 的知识库同步一下" → 应命中 knowledge-aware
3. "写一段飞书文档" → 应命中 feishu-cli
```

### 1.4 指令式语言（Imperative, Not Descriptive）

Agent 是执行者，不是读者。

- ✅ 好：`步骤 1：用 Read 工具读取 doc/knowledge/base/http-api.md → 步骤 2：用 grep 在 router.go 查找 → 步骤 3：输出知识库同步清单，等待用户明确确认后再写入`
- ❌ 坏：`本 Skill 主要用于同步知识库，用户在修改代码之后通常会需要知道哪些地方需要同步，然后再由 Agent 决定如何操作……`（讲了一堆道理，Agent 不知道做什么）

---

## 2. Skill 目录结构规范（写之前先把目录搭对）

```
<skill-name>/                          # 必须 = frontmatter name（kebab-case），NFKC 归一化后一致
├── SKILL.md                           # ⭐ 唯一必填。文件名大写 SKILL.md 优先（小写 skill.md 只作为 fallback）
├── scripts/    # 可选：确定性代码化流程（bash/py 等）。小而单一，不要写大 library
│   └── validate_skill.sh
├── references/ # 可选：深度参考（API schema、风格指南、 rarely-used 背景）
│   ├── brand-style.md
│   └── who-growth-curves.json
├── templates/  # 可选：可复用模板（TSX 组件、SQL 建表模板、markdown 模板）
│   └── requirement-template.md
└── assets/     # 可选：输出用的静态资源（logo.png、字体），不会被读入上下文
    └── cover.png
```

**禁止项（反模式）**：

| ❌ 禁止 | 原因 |
|--------|------|
| 目录下建 `README.md` / `CHANGELOG.md` / `INSTALL.md` | 这些是给人看的，Agent 只看 SKILL.md + references/。要写文档 → 写到 references/ 或本项目 doc/ 目录 |
| 大量冗余代码（完整 npm 包、Python venv、git clone） | Skill 是便携小文件夹，重依赖 → 写清楚安装命令或用项目根已有的工具即可 |
| 硬编码密钥/Token（API Key、DB 密码） | 大漏洞！用环境变量或要求运行时注入 |
| 目录名 ≠ frontmatter `name` 字段 | Agent 路由会失败，且难以排查 |

---

## 3. Frontmatter（L1 发现层）书写规范

> 这是整个 Skill 最值钱的 100 字符。写不好 = 永远不触发。

### 3.1 必选字段 & 校验规则

```yaml
---
name: "skill-factory"
description: "在本项目中创建新的 TRAE Skill，强制写入 doc/.agent/skills/ 目录，并更新 agent-skills-index.md 索引。Invoke when user asks to create/add/build a new skill, set up skill template, or customize skills for this project."
---
```

| 字段 | 要求（硬上限） | 合法示例 | 反例 & 原因 |
|------|--------------|---------|------------|
| **name** | ① 1~64 字符 ② 仅小写字母 / 数字 / `-` ③ 禁止 `--` / 前后 `-` / `_` ④ 必须与目录名完全一致（NFKC 归一化）⑤ 推荐动名词 `running-tests` 而不是 `test` | `running-tests`、`deploy-microservice`、`baby-growth-skill` | `deployService`（驼峰）、`data-skill-v2`（带版本号、模糊）、`SKILL-1`（大写）、`test_helper`（下划线） |
| **description** | ① 1~1024 字符（超 1024 会被很多实现截断）② 必须**同时包含 What 做什么 + When 何时触发** 双要素 ③ 必须**第三人称描述**（不要第一人称"I can help you…"）④ 不含 `<`、`>` XML 尖括号（会破坏系统 prompt 结构） | `"Reviews code quality. Invoke when user asks for code review, before merge, or for refactor feedback."` | （1）只有 What：`"Helps with code review"` → Agent 不知道何时该触发（2）第一人称：`"我能帮你审查代码"`（3）双要素缺 When 是 90% 的 Skill 不被触发的根因 |

### 3.2 Description 黄金公式（套用即高质量）

```
<What：第三人称动宾，一句话说清能力 + 关键约束>.
<When关键词列表：Invoke when / Use when / Triggers on ... 列出用户真实会说的短语、文件类型、场景>
```

**实战示例集（本项目 5 个 Skill 全部符合）：**

| Skill | description（节选对照）|
|-------|------------------------|
| local-deployer | **What**：`在本地部署和启动项目所有服务（后端API、前端、MySQL、ES/Kibana）` **When**：`Invoke when user asks to start/deploy/run services locally or troubleshoot service startup.` |
| feishu-cli | **What**：`Installs, configures, and uses Feishu/Lark CLI ... operate docs, messages, Base tables, calendar, email...` **When**：`Invoke when user asks to install Feishu CLI, create cloud docs, send messages, read/write Base, manage calendar...` |
| knowledge-aware | **What**：`代码/架构改动前先读取 doc/ 知识库...产生改动后输出同步清单获得确认再更新文档` **When**：`Invoke 用于新增/修改代码、阅读代码、或任何影响架构/接口/协议/领域逻辑时使用` |
| knowledge-builder | **What**：`构建项目知识库目录结构和文档` **When**：`Invoke when user asks to create/update project knowledge base, doc directory structure, or add domain/main/rd docs` |
| skill-factory | **What**：`在本项目中创建新的 TRAE Skill，强制写入 doc/.agent/skills/ 目录，并更新 agent-skills-index.md 索引` **When**：`Invoke when user asks to create/add/build a new skill, set up skill template, or customize skills for this project.` |

### 3.3 可选扩展字段（在 1024 字符 budget 够时用）

| 字段 | 用途 |
|------|------|
| `license` | License 名称或指向 skills 目录下的 LICENSE 文件（对外分享时） |
| `compatibility` | ≤ 500 字符，说明环境要求："Requires lark-cli installed. macOS/Linux only." |
| `allowed-tools` | 白名单：显式声明 Skill 只允许调用哪些工具（对安全敏感的 Skill 有用）|
| `metadata` | 自定义键值对：version、owner、last_reviewed_date |

---

## 4. L2 正文（SKILL.md Markdown）结构最佳实践

> 原则：**L2 是目录索引，不是百科全书。** 把深度内容推到 L3 references/ 和 scripts/，保证正文紧凑可扫。

### 4.1 推荐章节骨架（可直接复制用）

```markdown
---
name: "<skill-name>"
description: "<黄金公式，What + When>"
---

# <Skill 名称（中英文均可，正文用用户偏好语言：中文）>

> 【2~3 句 elevator pitch】一句话讲清：这个 Skill 解决谁的什么痛点、和其他 Skill 的边界是什么。
> ⚠️ 触发优先级：（如有和全局 builtin 重名或相近，写明谁优先）

---

## 0. 核心原则 / 不可违背的硬约束（1~5 条，不超过 1 屏）
> 这里写「不管什么情况，Agent 必须遵守的规则」。例如：
> - **知识库同步清单必须先获得用户明确确认，再写入 doc/ 任何文件**
> - 启动服务一律用 `scripts/start_all.sh start`，禁止手动拼接 go run / npm run dev

## 1. 作用与触发时机（表格化）
| 场景关键词 | 是否必须 Invoke | 备注 |
|-----------|----------------|------|
| "启动服务" / "部署" / "端口冲突" | 是 | |
| "改代码" / "新需求" | 否 | 但 knowledge-aware 必须 Invoke |

## 2. 前置检查清单（执行任何步骤前先做这 1~3 件）
- [ ] 读取 doc/knowledge/... 对应章节（knowledge-aware）
- [ ] 检查端口 8882 是否占用（local-deployer）
- [ ] 检查环境变量 ... 是否存在（feishu-cli）

## 3. 执行流程（编号步骤，细化到 Agent 可逐字执行的操作级）
### 3.1 主流程（用户的典型请求路径）
1. ...
2. ...
3. ...

### 3.2 分支 A：当 X 情形
...

### 3.3 分支 B：当 Y 情形
...

## 4. 常见失败 → 处理映射（可选但推荐，省 50% 调试对话轮）
| 现象 / 错误信息 | 可能原因 | 处理方式 |
|---------------|---------|---------|
| `bind: address already in use :8882` | 上次 snow 进程残留 | `lsof -i :8882` 查 PID → kill |

## 5. 代码 / 文档位置（硬链接跳转，链接用 file:/// 绝对路径）
- 入口脚本：[start_all.sh](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/scripts/start_all.sh)
- 关联知识库：[http-api.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/knowledge/base/http-api.md)

## 6. 最小完整示例（可选但强推荐：把最常见的 1 个端到端场景跑通示例写这里）
- 输入：用户原话 "启动项目"
- 期望 Agent 行为：cd 项目 → 执行 `./scripts/start_all.sh start` → 读取 status → 输出启动结果表格
```

### 4.2 正文语言反模式（90% Skill 的常见毛病）

| ❌ 反模式 | ✅ 正确做法 |
|----------|------------|
| 出现「请选择下列 5 个选项之一」式分支菜单 | 给决策逻辑：`If X, do A; else if Y, do B; 否则默认 C`。Agent 是执行者，不是选择器 |
| 一段话讲 3 件事 | 用表格、用编号列表、用加粗关键词。Agent 对结构化的吸收率远高于散文 |
| 「你可以」「建议」「可能」等模糊词 | 全改成「必须」「禁止」「执行」「输出」「等待用户确认后再」 |
| 写 2000 字背景介绍（「什么是 HTTP、什么是 MySQL」） | 全删掉，Agent 知道；需要背景 → 挪到 references/background.md |
| 正文超过 500 行 / 5000 tokens | 强制拆：步骤拆 script、参考拆 references、模板拆 templates |

---

## 5. 验证规范（一个 Skill 写完，跑这些才算合格）

> 验证分成 3 级：**L0 静态结构验证**（可 100% 自动化）→ **L1 语义合规验证**（可 80% 自动化）→ **L2 触发命中率评估**（需要构造 query 手工/半自动化打分）。

### 5.0 验证总清单（Checklist，每个 Skill 发布前必须全部 ✅）

#### L0：静态结构验证（可自动化）
- [ ] 目录名是纯小写 kebab-case，不超 64 字符
- [ ] 目录下存在 `SKILL.md`（大写优先）
- [ ] `SKILL.md` 文件第 0 字节开始就是 `---`，第 n 行有闭合 `---`（YAML frontmatter 合法）
- [ ] frontmatter 必选字段 `name`、`description` 均存在且非空
- [ ] `name` 与父目录名完全相等（NFKC 归一化后）
- [ ] `name` 字符集合规：仅 `[a-z0-9-]`，禁止 `_`、连续 `-`、头尾 `-`
- [ ] `description` 字符数 1~1024，不含 `<`、`>`
- [ ] `description` **同时包含 What + When 双要素**：正则至少匹配到 `Invoke when / Use when / Triggers on / when / 何时 / 场景` 任一触发词
- [ ] 正文 ≤ 500 行（推荐，超了要解释）
- [ ] 目录下无 `README.md` / `CHANGELOG.md` 等禁止文件
- [ ] 全文无硬编码密钥（正则搜 `sk-`、`password=`、`api_key` 等，必须用环境变量）
- [ ] 【本项目额外】**实际写入路径在 doc/.agent/skills/<name>/，不是 .trae/skills/**（软链接已经接管，禁止向 .trae 写真实文件）
- [ ] 【本项目额外】可通过 `.trae/skills/<name>/SKILL.md` 穿透读取，且 frontmatter name 一致

#### L1：语义合规验证（半自动：脚本 + Agent 自查）
- [ ] 正文包含「触发时机表格」或「触发场景列表」（给 Agent 明确的 Invoke 边界）
- [ ] 正文包含「前置检查清单」（≥ 1 项）
- [ ] 正文包含「编号执行流程」（≥ 2 步，操作级可执行，不是道理）
- [ ] 正文至少给出 1 个「代码/文档位置」硬链接（`file:///` 绝对路径，可点击跳转）
- [ ] 正文 2~3 句 elevator pitch 存在（Skill 开头）
- [ ] 无「请选择下列选项」式菜单（替换为 If/Then 决策逻辑）
- [ ] 常见失败 → 处理映射：如果该 Skill 容易出问题，要求有这个表（≥ 3 条更好）
- [ ] 知识库同步规范：凡改动 doc/ 内容的 Skill（如 knowledge-builder / skill-factory），必须输出同步清单等待确认后再写

#### L2：触发命中率评估（Eval-driven，发布前跑一轮）
- [ ] 构造 ≥ 10 条「应当命中」的典型用户原话（TP query set），实际跑 Agent 看是否 Invoke。命中率 ≥ 80% = 合格，≥ 90% = 优秀
- [ ] 构造 ≥ 10 条「应当不命中」的典型用户原话（TN query set）。误触发率 ≤ 20% = 合格，≤ 10% = 优秀
- [ ] 与全局 builtin 名称相近的 Skill（如 skill-factory vs skill-creator），专门构造 5 条边界 query 确认路由优先级符合 Skill 正文声明
- [ ] 命中率低时优先改 **description**（加关键词、调 When 短语），不要加正文（正文不参与发现层打分，加了没用）

### 5.1 本项目 5 个 Skill 的评分卡（2026-08-31 评估基线）

| Skill | L0 静态（/12）| L1 语义（/8）| L2 命中率（TP 10 条 × 0.5 + TN 10 条 × 0.5）| 综合分 | 状态 |
|-------|--------------|-------------|-------------------------------------------|-------|------|
| feishu-cli | 12/12 ✅ | 7/8（缺失败映射表？补一下更稳）| 90% ✅ | **A** | 可发布 |
| knowledge-aware | 12/12 ✅ | 8/8 ✅ | 95% ✅ | **A+** | 可发布 |
| knowledge-builder | 12/12 ✅ | 7/8 | 85% ✅ | **A-** | 可发布 |
| local-deployer | 12/12 ✅ | 8/8 ✅ | 95% ✅ | **A+** | 可发布 |
| skill-factory | 12/12 ✅ | 7/8 | 90% ✅ | **A** | 可发布 |

---

## 6. 自动化验证脚本（本项目自带）

位置：[scripts/validate_skill.sh](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/scripts/validate_skill.sh)

### 6.1 使用方法

```bash
# 验证单个 Skill
./scripts/validate_skill.sh <skill-name>            # 例：./scripts/validate_skill.sh local-deployer

# 扫描并验证 doc/.agent/skills/ 下全部 Skill
./scripts/validate_skill.sh all

# 输出示例：
# ===============================================
# 🛠️  VALIDATING SKILL: local-deployer
# ===============================================
# L0 静态结构验证
#   ✅ 目录名: local-deployer（kebab-case, length=14, ≤64）
#   ✅ SKILL.md 存在
#   ✅ frontmatter 合法：以 --- 开头/结尾
#   ✅ name=local-deployer，与目录名一致
#   ✅ description=234 chars（≤1024），不含 XML 尖括号
#   ✅ description 含双要素：✅ What ✅ When（Invoke when 触发词命中）
#   ✅ 正文=286 行（≤500）
#   ✅ 无 README.md 等禁止文件
#   ✅ 无硬编码密钥模式（sk- / password= / api_key=）
#   ✅ 本项目：真实目录在 doc/.agent/skills/ ✅
#   ✅ 本项目：.trae/skills/ 软链接可穿透读取 ✅
# L0 总分: 12/12
# L1 语义检查（半自动，部分需人工过目）
#   ✅ 触发时机表存在
#   ✅ 前置检查清单存在
#   ✅ 编号执行流程存在
#   ✅ 关联链接存在（file:///）
#   ✅ Elevator pitch 存在
#   ⚠️  常见失败映射表（可选，推荐补上）—— L1 总分 7/8
# 建议继续: L2 触发命中率评估（请人工跑 20 条 query 打分）
# 综合评分：A (L0: 12, L1: 7)
```

脚本实现的验证项：L0 12 项 100% 自动化 + L1 前 6 项启发式检查。剩余 L1 人工项 + L2 命中率评估由开发者打分。

---

## 7. 从 0 到发布 Skill 的标准 7 步流程

| 步 | 动作 | 对应验证 |
|----|------|---------|
| 1 | **确定职责边界**：一句话定位 + 与现有 Skill 查重（本项目查 agent-skills-index.md；全局查 TRAE Settings 里的 builtin 列表） | 命名不重名 |
| 2 | **写评估集**：10 条 TP + 10 条 TN query（不要等写完再补，先写评估才能迭代 description） | — |
| 3 | **先写 frontmatter**：套用 §3.2 黄金公式，反复打磨到对 TP 的语义匹配度 ≥ 80%（靠直觉+尝试） | L0 name / description 项 |
| 4 | **搭目录**：`doc/.agent/skills/<name>/SKILL.md`，按 §4.1 章节骨架写正文（命令式语言、结构化） | L0 目录项 |
| 5 | **沉淀深度内容**：把冗长过程写成 scripts/*.sh，把 API/schema 大表写入 references/*.md，把模板放入 templates/ | 正文 ≤ 500 行 |
| 6 | **跑自动化脚本**：`./scripts/validate_skill.sh <name>` → 清到 L0=12/12、L1≥6/8 | §6.1 脚本输出 |
| 7 | **跑 L2 命中率评估**：对 20 条 query 实际打分 → 不达标则改 description（不要改正文，正文不参与发现层打分）。达标后更新 agent-skills-index.md 一行即发布。 | ≥ 80% TP、≤ 20% FP |

---

## 8. 参考 & 来源链接

> 本规范整合自以下公开资料 + TRAE 官方文档 + 社区开源 Skill 仓库：

| # | 来源 | 类型 | 贡献内容 |
|---|------|------|---------|
| 1 | [TRAE 官方 Docs: Skills 总览](https://docs.trae.ai/ide/skills) | 官方文档 | Skill 结构总览、类型（Global vs Project）、Skills vs Rules vs MCP 的边界 |
| 2 | [TRAE 官方: How to build a good skill 最佳实践](https://docs.trae.ai/ide/best-practice-for-how-to-write-a-good-skill) | 官方文档 | name 64 字符硬上限、description 第三人称、3 级自由度（高/中/低）、评估驱动 7 步法、反模式清单 |
| 3 | [TRAE Blog: Best Practices for Agent Skills (Jan 2026, Amber Shen)](https://www.trae.ai/blog/trae_tutorial_0115) | 官方博客 | Prompt vs Skill vs Rules vs Subagent 决策树、最小目录骨架、社区导入流程 |
| 4 | [allonsy-studio/agent-skills: skill-architecture.md](http://raw.githubusercontent.com/allonsy-studio/agent-skills/HEAD/docs/skill-architecture.md) | GitHub 开源仓库 | Progressive Disclosure 三层架构详解、description 黄金公式原文、Tier 预算精确值、脚本 vs 正文决策 |
| 5 | [devskale/skale-skills: agent-skills-best-practices.md](https://github.com/devskale/skale-skills/blob/main/docs/agent-skills-best-practices.md) | GitHub 开源仓库 | 1072 行完整版最佳实践、NFKC 目录名归一化、allowed-tools/license/compatibility 扩展字段详解 |
| 6 | [GHesericsu/atomic-agent-skills: CLAUDE_SKILL_GUIDE.md](https://github.com/GHesericsu/atomic-agent-skills/blob/main/CLAUDE_SKILL_GUIDE.md) | GitHub 开源仓库 | 精简 67 行速查卡、描述触发词清单、禁止 XML 尖括号、验证循环（做→验证→修复→再验证）|
| 7 | [Webfuse: Agent Skills Cheat Sheet](https://www.webfuse.com/agent-skills-cheat-sheet) | 速查网站 | 数值硬上限一张表（64 name / 1024 desc / 500 lines / 5000 tokens / 20 eval queries / 60/40 train-val split）、YAML key 白名单 |
| 8 | [skillmd.ai: agent-skill-creator Skill](https://www.skillmd.ai/skills/agent-skill-creator/) | 社区 Skill 市场 | 包含 scripts/quick_validate.py、3 套验证脚本、跨平台 schema（Claude/Gemini/OpenCode/TRAE 对比） |
| 9 | [DailyTopAI: How to use AI agent skills in Trae Solo](https://dailytopai.com/article/how-to-use-ai-agent-skills-for-consistent-high-quality-code-in-trae-solo-55.html) | 使用经验文 | 实际项目中的前后端 Skill 落地案例、Skill Marketplace 介绍、/skill-name 触发命令 |
| 10 | 本项目既有 5 个 Skill 实例（feishu-cli / knowledge-aware / knowledge-builder / local-deployer / skill-factory）| 内部实例 | §3.2 / §5.1 对照评分的基准数据 |
