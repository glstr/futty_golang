---
name: "delivery-workflow"
description: "按七段 Delivery Gate 推进 RD：先跑 Delivery CLI 的 next，只做下一阶段。Invoke when 从需求做到部署就绪、检查 RD 下一阶段、或落地本仓 AI 交付工作流。"
---

# 交付工作流

把一个 **RD** 从文档做到部署就绪。前一 **Delivery Gate** 没过，就不做后一阶段。自动化测试必须真正执行命令。

**术语**见仓库根 [GLOSSARY.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/GLOSSARY.md)（AI Delivery）。**门禁真源**见 [ADR-0001](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/docs/adr/0001-delivery-cli-is-sole-gate-truth.md)。

和 `rd-workflow` 的边界：开新需求目录、写 PRD 和 Tech Design 骨架，仍走 `rd-workflow`。本 Skill 从已有需求目录开始，检查七阶段并只做下一阶段。

和 `local-deployer` 的边界：只有 `workflow.env` 的部署命令是启动或查看本地服务时，才按 `local-deployer` 执行。部署段默认是**就绪检查**，不是公网生产发布。

## 1. 作用与触发时机

| 场景 | 是否必须 Invoke |
|------|----------------|
| 从需求做到部署就绪、补齐交付门禁、看某个 RD 下一阶段 | 是 |
| 只开一个新的需求目录 | 否，走 rd-workflow |
| 只启动本地服务 | 否，走 local-deployer |
| 只检索 AI Coding 资料、不改仓库 | 否，走 ai-coding-landscape |
| 迷路该用哪条 Matt Skill | 否，先走本 Skill 的 `next`；仍迷路再 `/ask-matt` |

## 2. 前置检查

- [ ] 读 [GLOSSARY.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/GLOSSARY.md) 中 **Delivery Gate / Delivery CLI / RD / Scratch Work / All Passed**
- [ ] 需求目录在 `doc/rd/<分类>/RD<NNN>-<名>/`，里面已有或即将写 `requirement.md`
- [ ] 执行前先跑 **Delivery CLI** `next`；只改 `next_action` 点名的那一阶段
- [ ] 禁止把 `/ai-coding` 静态预览或 Agent 自述当成 **All Passed**

## 3. 执行流程

### 3.1 默认入口（先 CLI，再 Skills）

1. 若用户还没有需求目录，先按 [rd-workflow](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/.agent/skills/rd-workflow/SKILL.md) 写 `requirement.md`，功能用 F 编号，每条有验收。不要先写代码。
2. 跑 CLI 的 `next`。stdout 为 JSON；看 `next_action` 与 `stages`。这是唯一门禁真源。
3. 只做下一阶段（§3.2）。做完再跑 `next`。
4. 迷路（不知该 grill / 拆票 / 实现）时用 **Ask Matt**（`.agents/skills/ask-matt`）。
5. 目标含实跑证据、难题或需要剧本时再用 **Poteto Mode**（`.agents/skills/poteto-mode`）。**Skill 不能代替 Delivery CLI。**
6. 默认单 Agent。同仓冲突明显或用户明确要求并行时，再用 worktree / Poteto Mode 并行 / HAR。不要默认多 Agent 硬并行。

### 3.2 七段（只改当前段）

1. **需求文档**：只改 `requirement.md`。
2. **技术文档**：只改 `tech-design.md`，点名需求里的每个功能编号。
3. **执行方案**：写/改 `progress.md`，按每个 F 分组，组内有 `- [ ]` / `- [x]` 任务行（允许全未勾）。**不要在写文档阶段把 F 勾成完成。**
4. **代码**：先确认需求与技术文档已覆盖本批 F；再在同目录 `workflow.env` 用重复的 `code=` 写下路径并实现。路径相对仓库根。禁止文档未改就开始写新功能代码。
5. **代码评审**：维护 `cr.json`（`status` 仅 `approved` 通过）或配置 `cr=`。**必须人批**；写码 Agent 不得自评合入。新 RD 不要用 `cr_skip=1`（仅存量过渡）。
6. **自动化测试**：写 `test=`，命令要检查行为，退出码 0 才算过。然后执行 `next`，让 CLI 自己跑这条命令。
7. **部署**：写 `release=` 就绪检查。不要写公网生产发布。业务需求若要确认本地服务，把 `release=` 写成启动脚本的状态检查，并按 [local-deployer](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/.agent/skills/local-deployer/SKILL.md) 处理。

**All Passed** 表示部署就绪检查过，不等于已合默认分支，不等于生产已发布。

七阶段都显示通过后：**再**按 rd-workflow 勾该需求 `progress.md` 的 F。

### 3.3 RD 与 Scratch Work

- **RD**（`doc/rd/`）是正式交付真源。
- **Scratch Work**（`.scratch/<feature>/`）只服务单次 Agent 构建（Matt `to-spec` / `to-tickets` / wayfinder）。
- Scratch 结论须**人确认后**并回 `doc/rd/`（requirement / tech-design / progress）。禁止 Agent 自动覆盖 RD；也不要把 Scratch 当门禁真源。

### 3.4 工作台

`/ai-coding` 只展示并触发门禁（例如 `POST .../gate/run` 调 CLI）。列表或静态评估不得当作 All Passed。

### 3.5 改本工作流本身

改 `scripts/delivery_workflow` 时，`test=` 必须跑 CLI `self-test` 且通过。样例需求：[RD002-ai-coding-workbench](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/rd/ai-workbench/RD002-ai-coding-workbench/requirement.md)。

命令：

```bash
npx --yes tsx scripts/delivery_workflow/src/cli.ts status doc/rd/ai-workbench/RD002-ai-coding-workbench
npx --yes tsx scripts/delivery_workflow/src/cli.ts next doc/rd/ai-workbench/RD002-ai-coding-workbench
npx --yes tsx scripts/delivery_workflow/src/cli.ts self-test
```

`workflow.env` 示例：

```
code=scripts/delivery_workflow/src/cli.ts
test=npx --yes tsx scripts/delivery_workflow/src/cli.ts self-test
release=test -f scripts/delivery_workflow/src/cli.ts
```

同目录可放 `cr.json`：`{"status":"approved","note":"manual"}`。

## 4. 常见失败 → 处理映射

| 现象 | 可能原因 | 处理 |
|------|----------|------|
| 技术文档未覆盖某个 F 编号 | Tech 漏写 | 把该编号写进 `tech-design.md`，不要从需求里删掉来凑通过 |
| 执行方案未通过 | progress 未按 F 分组或无勾选行 | 按 F 分组并加 `- [ ]` / `- [x]` |
| CR 未通过 | 无人批或写码方自评 | 等人把 `cr.json` 改为 `approved`，或修好 `cr=`；禁止 Agent 自批 |
| 自测退出非 0 | 实现或测试命令错 | 看命令输出，修实现或修测试，再跑 `next` |
| 代码未过但自测命令被执行了 | CLI 短路缺陷 | 先跑 `self-test` |
| 部署命令想发布生产 | 把 release 写成上线 | 不要写。部署检查只确认就绪条件 |
| 把页面绿灯当 All Passed | 静态评估冒充 CLI | 必须再跑 Delivery CLI `next`/`status` |
| 用 Scratch 票代替 RD | 混淆施工层与正式真源 | 人确认后再并回 `doc/rd/` |

## 5. 对应代码 / 文档位置

- Delivery CLI：[cli.ts](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/scripts/delivery_workflow/src/cli.ts)
- 术语：[GLOSSARY.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/GLOSSARY.md)
- ADR：[0001-delivery-cli-is-sole-gate-truth.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/docs/adr/0001-delivery-cli-is-sole-gate-truth.md)
- Issue tracker 约定：[issue-tracker.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/docs/agents/issue-tracker.md)
- 开新 RD：[rd-workflow/SKILL.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/.agent/skills/rd-workflow/SKILL.md)
