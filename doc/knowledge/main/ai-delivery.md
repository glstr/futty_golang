# AI 交付（仓库级规则）

Agent 把需求从文档做到部署就绪时，遵守本页。工作台页面、Skill 管理、第二大脑的领域说明见 [domain/ai-workbench](../domain/ai-workbench/knowledge-domain-ai-workbench-index.md)。术语以仓库根 [GLOSSARY.md](../../../GLOSSARY.md) 为准。

## 1. 真源

只有 **Delivery CLI**（`scripts/delivery_workflow`）判定每个 **Delivery Gate** 是否通过。`/ai-coding` 静态预览、Go 未执行命令的摘要、Agent 自述都不算 **All Passed**。见 [ADR-0001](../../../docs/adr/0001-delivery-cli-is-sole-gate-truth.md)。

**All Passed** 表示部署就绪检查过，不等于已合默认分支，不等于生产已发布。

## 2. 默认入口

1. 已有 **RD** 目录：先跑 `npx --yes tsx scripts/delivery_workflow/src/cli.ts next <需求目录>`，只做 JSON 里 `next_action` 指向的阶段。
2. 还没有 RD：走 `rd-workflow` 开目录、写需求骨架。
3. 迷路再用 **Ask Matt**；要实跑证据或剧本再用 **Poteto Mode**。Skill 不能代替 CLI。
4. 默认单 Agent。同仓冲突或明确并行时再 worktree / Poteto 并行 / HAR。

操作细节见 Skill [delivery-workflow](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/.agent/skills/delivery-workflow/SKILL.md)。

## 3. RD 与 Scratch Work

| 层 | 路径 | 角色 |
|----|------|------|
| **RD** | `doc/rd/<分类>/RD…/` | 正式交付真源（四件套 + `workflow.env` / `cr.json`） |
| **Scratch Work** | `.scratch/<feature>/` | 单次 Agent 施工（spec / tickets / wayfinder），可丢弃 |

Scratch 结论须人确认后再并回 RD。禁止用 Scratch 票冒充门禁通过。Tracker 约定见 [docs/agents/issue-tracker.md](../../../docs/agents/issue-tracker.md)。

## 4. 七段门禁（摘要）

顺序短路：需求文档 → 技术文档 → 执行方案 → 代码 → 代码评审 → 自动化测试 → 部署就绪。

- 测试段必须真跑 `test=`；部署段是就绪检查，不是生产发布。
- 新 RD 的代码评审必须人批（`cr.json` 为 `approved` 或 `cr=` 退出 0）。写码 Agent 不得自评合入。`cr_skip` 仅存量。
- `progress.md` 的 F 勾选：七段 All Passed 之后再勾，写文档阶段不假装完成。
- 改 Delivery CLI 本身：`test=` 必须跑 `self-test`。

## 5. 工作台

`/ai-coding` 只展示状态并触发 CLI（如 `POST /snow/delivery/gate/run`）。实现落在 `projects/ai-workbench` 与前端工作台页面，领域边界见 domain overview。
