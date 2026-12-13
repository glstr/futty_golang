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

1. 若用户还没有需求目录，先按 [rd-workflow](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/workspace/agents/skills/rd-workflow/SKILL.md) 写 `requirement.md`，功能用 F 编号，每条有验收。不要先写代码。
2. 跑 CLI 的 `next`。stdout 为 JSON；看 `next_action` 与 `stages`。这是唯一门禁真源。
3. 只做下一阶段（§3.2）。做完再跑 `next`。
4. 迷路（不知该 grill / 拆票 / 实现）时用 **Ask Matt**（`agents/skills/ask-matt`）。
5. 目标含实跑证据、难题或需要剧本时再用 **Poteto Mode**（`agents/skills/poteto-mode`）。**Skill 不能代替 Delivery CLI。**
6. 默认单 Agent。同仓冲突明显或用户明确要求并行时，再用 worktree / Poteto Mode 并行 / HAR。不要默认多 Agent 硬并行。

### 3.2 七段（只改当前段）

前一段没过，不要做后一段。`next` 若给出 `rewind_to`，先重做那一段。`needs_human=true` 时停下来问人从哪一段重开，不要自行连改多段。

1. **需求文档**：只改 `requirement.md`。功能编号、验收之外，必须写**用户动线**和一张 mermaid `flowchart` 动线图。
2. **技术文档**：改 `tech-design.md`，并同时落盘 HTTP 接口测试脚本（需求目录 `tests/be.py`，用 Python 编写）。点名每个功能编号。整体架构要有架构图和功能流程时序图。详细设计写清前后端落点、关键技术细节、风险和全部修改点；多方案要对比优劣并写明选择。接口写请求、返回和示例，每个接口标明 `变更：新增` 或 `变更：修改`。表结构写索引和查询语句。测试方案写前端浏览器关键操作流程。后端测试要列出全部用例：每个新增接口、每个修改接口都有正向 case 和反向 case（`BE-` 编号、变更、方向、方法和路径）。`tests/be.py` 必须在脚本内写「使用说明」（如何执行、地址参数、退出码），包含这些编号，用标准库或 requests 发起 HTTP 请求，并对返回参数做断言。这一阶段不执行脚本。
3. **执行方案**：写/改 `progress.md`，按每个 F 分组，组内有 `- [ ]` / `- [x]` 任务行（允许全未勾）。**不要在写文档阶段把 F 勾成完成。**
4. **代码**：先确认设计已覆盖本批修改点；再在 `workflow.env` 用 `code=` 写下路径并实现。路径必须落在知识库允许的目录，并符合分包规范，且文件名出现在技术文档里。禁止文档未改就开始写新功能代码。
5. **代码评审**：Invoke **code-review** skill。证据写入 `cr.json`：`status` 为 `approved`，`skill` 为 `code-review`，`blocking` 为空数组。有阻塞项即未通过。写码 Agent 不得自评合入。新 RD 不要用 `cr_skip=1`（仅存量）。
6. **自动化测试**：写 `test_fe=` 与 `test_be=`。`test_be=` 指向技术文档阶段已经写好的 Python HTTP 脚本，脚本里要有全部 `BE-` 用例编号。前端脚本按设计里的浏览器操作流程跑，后端脚本打 HTTP API 并断言返回参数。后端脚本的标准输出必须是测试报告：开头是全部用例的总结（用例总数、通过数、未通过数，以及每条用例的名称、接口和是否通过），后面是每条用例的明细，包含名称、测试接口、测试场景、测试预期、请求内容、返回结果、是否通过。然后执行 `next`，让 CLI 自己跑这两条命令。失败时脚本输出必须能看出原因，报告仍要打出来。
7. **部署**：前面六段都通过后，才写并执行 `release=` 就绪检查。不要写公网生产发布。业务需求若要确认本地服务，把 `release=` 写成启动脚本的状态检查，并按 [local-deployer](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/workspace/agents/skills/local-deployer/SKILL.md) 处理。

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
test_fe=npx --yes tsx scripts/delivery_workflow/src/cli.ts self-test
test_be=npx --yes tsx scripts/delivery_workflow/src/cli.ts self-test
release=test -f scripts/delivery_workflow/src/cli.ts
```

同目录 `cr.json`：`{"status":"approved","skill":"code-review","blocking":[]}`。

人工决定重开阶段后：

```bash
npx --yes tsx scripts/delivery_workflow/src/cli.ts reset-retry <需求目录>
```

## 4. 常见失败 → 处理映射

| 现象 | 可能原因 | 处理 |
|------|----------|------|
| 技术文档未覆盖某个 F 编号 | Tech 漏写 | 把该编号写进 `tech-design.md`，不要从需求里删掉来凑通过 |
| 技术文档未通过，原因是用例或 HTTP 脚本 | 新增/修改接口没有正向和反向 case，或 `tests/be.py` 不是带使用说明的 Python 脚本 | 按接口补齐用例表，用 Python 重写脚本并在开头写使用说明 |
| 执行方案未通过 | progress 未按 F 分组或无勾选行 | 按 F 分组并加 `- [ ]` / `- [x]` |
| CR 未通过 | 没用 code-review，或仍有阻塞项 | 用 code-review skill 评审；`blocking` 清空且 `status=approved` 后再跑 `next` |
| 自测退出非 0 | 前端或后端脚本失败 | 看 CLI 带回的测试报告和原因，修实现或修脚本，再跑 `next` |
| 自动化测试未输出报告 | 后端脚本没有「总结在前、明细在后」的报告 | 按用例补上名称、测试接口、测试场景、测试预期、请求内容、返回结果、是否通过 |
| 同一阶段第二次仍失败 | 自动回退已经用过一次 | 停下来问人从哪一段重开，然后 `reset-retry` |
| 代码未过但自测命令被执行了 | CLI 短路缺陷 | 先跑 `self-test` |
| 部署命令想发布生产 | 把 release 写成上线 | 不要写。部署检查只确认就绪条件 |
| 把页面绿灯当 All Passed | 静态评估冒充 CLI | 必须再跑 Delivery CLI `next`/`status` |
| 用 Scratch 票代替 RD | 混淆施工层与正式真源 | 人确认后再并回 `doc/rd/` |

## 5. 对应代码 / 文档位置

- Delivery CLI：[cli.ts](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/scripts/delivery_workflow/src/cli.ts)
- 术语：[GLOSSARY.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/GLOSSARY.md)
- ADR：[0001-delivery-cli-is-sole-gate-truth.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/docs/adr/0001-delivery-cli-is-sole-gate-truth.md)
- Issue tracker 约定：[issue-tracker.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/docs/agents/issue-tracker.md)
- 开新 RD：[rd-workflow/SKILL.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/workspace/agents/skills/rd-workflow/SKILL.md)
