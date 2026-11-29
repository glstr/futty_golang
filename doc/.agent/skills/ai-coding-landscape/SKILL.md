---
name: "ai-coding-landscape"
description: "检索当前 AI Coding 主流思路与落地，覆盖知识库、流程、harness，以及成熟应用模式的用法和优缺点。Invoke when user asks AI coding、应用模式、优缺点、harness、云端 agent、worktree 或 MCP。"
---

# AI Coding 落地检索（ai-coding-landscape）

给「现在主流怎么做 AI Coding」提供可核对的检索流程。范围是知识库、流程、harness，以及日常应用方式：补全、计划模式、并行 worktree、云端 issue 转 PR、MCP、hooks。
基线目录只是起点，回答前必须再做实时检索；星数、版本、榜单分数以本次检索为准。
本 Skill 只产出对比与选型，不改仓库。在本仓库新建 Skill 走 skill-factory；把结论写入 doc/ 知识库须用户明确要求同步。

---

## 0. 硬约束

- 必须先读 [references/catalog.md](references/catalog.md)，再按用户问题做实时检索。禁止只复述基线目录。
- 每条开源库和每个落地 case 必须带可点击来源 URL，以及「检索日期」或「来源自述日期」。
- 基线目录里的星数、版本、分数默认过期。检索未再次看到的数字，写成「基线快照有记载，本次未复核」，禁止当成当前事实。
- 区分三件事：思路（原则）、开源库或产品（可安装或可引用的实现）、落地 case（论文、公开仓库、具名团队写法）。产品名本身不是 case。
- harness 默认指 coding agent 运行时（模型之外的循环、工具、上下文、权限、编排、扩展）。评测用的 SWE-bench harness、以及 LangChain 一类被业务代码 import 的框架，分开写，禁止混称。
- 应用方式是人怎么用这套能力，不是运行时解剖。计划模式、worktree 并行、云端 issue 转 PR、MCP、hooks 写入「应用方式」。只有用户追问循环、沙箱或子系统实现时，才放回 harness。
- 用户问成熟应用模式、怎么用或优缺点时，每个模式必须写成四段：怎么用、优点、缺点、来源。优点和缺点的每一条都要能指回来源里的原句。来源没写的利弊标成「适用边界」，禁止写成厂商结论。
- 用户只要检索或对比时，输出报告后停止。用户明确要求在本仓库落地时，只给出落点文件和建议，改代码前再走 knowledge-aware 与 project-layout。

## 1. 作用与触发时机

| 场景关键词 | 是否必须 Invoke | 读哪一节基线 |
|-----------|----------------|-------------|
| AI Coding 主流方式 / 怎么落地 / 选型 | 是 | 目录全文 |
| 知识库 / AGENTS.md / CLAUDE.md / Skills / repo map / 代码索引 | 是 | §知识库 |
| 流程 / spec-driven / OpenSpec / Spec Kit / BMAD / PRD 驱动编码 | 是 | §流程 |
| harness / agent loop / 沙箱 / Claude Code / Codex / OpenCode / OpenHands | 是 | §harness |
| 补全 / Tab / 计划模式 / worktree / 并行 agent / 云端 agent / issue 转 PR / MCP / hooks / 代码评审 / 成熟应用模式 / 优缺点 | 是 | §应用方式。按模式写怎么用、优点、缺点，不铺 harness 长表 |
| SWE-bench / 评测榜 / mini-swe-agent 分数 | 是 | §评测，并声明这不是 agent harness |
| 给本仓库新建 Skill、改 doc 知识库正文 | 否 | 分别走 skill-factory、knowledge-builder |
| 启动服务、建表、写业务功能 | 否 | 不 Invoke |

## 2. 前置检查

- [ ] 用 Read 读取 [catalog.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/.agent/skills/ai-coding-landscape/references/catalog.md) 里与问题对应的章节
- [ ] 看目录头部的快照日期。距今天超过 60 天时，目录只作检索词表，不作事实
- [ ] 确认问题落在哪一层。若同时问多层，分层回答，禁止合成一张「最佳工具」总榜

## 3. 执行流程

### 3.1 判定检索范围

1. 问题含知识库、规则文件、Skills、repo map、代码索引、RAG → 范围加上「知识库」，并加搜 `AGENTS.md skills SKILL.md`。
2. 问题含流程、规格、spec、PRD、任务拆解 → 范围加上「流程」，并加搜 `OpenSpec Spec Kit BMAD spec-driven`。
3. 问题含 harness、agent loop、沙箱实现、权限模型、工具循环 → 范围加上「harness」，并加搜 `coding agent harness OpenCode Codex Claude Code`。
4. 问题含补全、Tab、计划模式、worktree、并行、云端、issue 转 PR、MCP、hooks、自动评审、后台 agent、成熟应用模式、优缺点 → 范围加上「应用方式」，并加搜 `coding agent plan mode worktree MCP hooks cloud agent`。MCP 或 hooks 只有在问「协议怎么接进运行时」时才同时加上 harness。
5. 问题含榜单、SWE-bench、准确率 → 范围加上「评测」，回答里单独成节，并写明评测 harness 与 agent harness 方向相反。
6. 问题是「成熟应用模式 / 怎么用 / 优缺点」且未点名 harness 或知识库 → 只展开应用方式。知识库、流程、harness 各用不超过 3 行说明边界。
7. 问题是「主流方式 / 怎么落地 / 新思路」且未点名层次 → 知识库、流程、harness、应用方式都检索。应用方式仍按模式写怎么用、优点、缺点。评测只在用户追问分数时展开。

### 3.2 实时检索

1. 对每个命中的层次至少做 1 次 WebSearch。综合问题至少 4 次，查询词从基线目录的「检索词」列取，并带上当前年份。
2. 优先打开一级来源：官方文档、仓库 README、论文。博客榜单只作线索。星数和版本只在打开仓库或官方发布页后写入「本次复核」。
3. 用户给了具体 URL 时，用 WebFetch 读该页，再补 1 次 WebSearch 核对是否已有更新实现。
4. 检索失败或只有营销页时，报告里保留基线条目，并在该行标注「本次检索失败，以下为基线快照」。

### 3.3 对照基线并写报告

1. 基线与检索冲突时，采用检索结果，并写明冲突点与两侧日期。
2. 按下面模板输出。综合问题先给 5 行以内的结论，再分层展开。
3. 知识库、流程、harness、评测每层至少 3 条「思路 → 库 → case」。不足 3 条时写明检索覆盖不足，禁止用未核实名字凑数。
4. 应用方式不使用上面的简表交差。目录 §应用方式 里每个被问到的模式单独成节，四段都写。检索推翻了基线里的优点或缺点时，采用检索结果并写明两侧日期。
5. 结尾给一条默认建议，且必须指回报告中的某一节。问落地选型时：增量改动优先知识库文件加轻量规格流程，要换运行时再单列 harness。问日常用法时：小改动留在 Ask 或单次对话，跨文件用计划模式，批量改动用 worktree，云端任务仍由人批准合并。

报告模板：

```markdown
# AI Coding 检索（YYYY-MM-DD）

## 结论
- 问题落在：知识库 / 流程 / harness / 应用方式 / 评测
- 默认建议：…
- 本次未复核、不能当当前事实的数字：…

## <层次名>
知识库、流程、harness、评测用表：

| 思路 | 开源库或产品 | 落地 case | 来源 | 日期 |
|------|-------------|-----------|------|------|

应用方式按模式改用：

### <模式名>
- 怎么用：
- 优点：每条后附来源
- 缺点：每条后附来源
- 适用边界：来源没写、只是任务规模判断的句子放这里
- 落地 case：

## 和本仓库的关系
- 已有落点：doc/ 知识库、doc/.agent/skills/、rd-workflow
- 若要落地：只写建议路径，不直接改代码
```

## 4. 常见失败 → 处理映射

| 现象 | 可能原因 | 处理方式 |
|------|---------|---------|
| 检索结果全是「2026 最佳工具」榜单，没有仓库或论文 | 查询词太泛 | 改查基线里的具体库名加 `github` 或论文标题，仍无一级来源则不要写入星数和分数 |
| 把 SWE-bench harness 和 Claude Code 算成同一类 | 两个「harness」方向相反 | 评测单独成节：评测包住 agent 打分，agent harness 包住模型让它改仓库 |
| 计划模式、MCP、云端 agent 被写进 harness 子系统表 | 应用方式和运行时解剖混在一层 | 挪到「应用方式」。运行时内部实现仍留在 harness |
| 优缺点写得很满，但没有来源原句 | 把适用边界写成了厂商结论 | 删掉或改标「适用边界」。保留的每一条必须附 URL |
| 基线星数、版本和检索不一致 | 目录是 2026-10-18 快照 | 以检索页为准，基线数字标成未复核 |
| 用户接着说「就按这个装到本仓库」 | 本 Skill 只检索 | 停止安装。若选的是规格流程或规则文件，说明应改的路径；若选的是新建 Skill，改走 skill-factory |

## 5. 文档位置

- 基线目录：[catalog.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/.agent/skills/ai-coding-landscape/references/catalog.md)
- Skill 索引：[agent-skills-index.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/.agent/skills/agent-skills-index.md)
- 本仓库知识库入口：[doc-index.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/doc-index.md)

## 6. 最小示例

- 输入：「现在 AI coding 的 harness 主流怎么落地？给开源库和 case」
- 行为：读 catalog.md 的 harness 与评测边界 → WebSearch `coding agent harness 2026 OpenCode` 与论文或仓库页 → 输出表，含思路、库、case、URL、日期 → 不安装、不改代码
