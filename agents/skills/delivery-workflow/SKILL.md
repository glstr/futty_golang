---
name: "delivery-workflow"
description: "按十段 Delivery Gate 推进 RD：主 Agent 跑 Delivery CLI 的 next 并调度，每一段交给只带本段上下文的新子 Agent；本段通过就自动做下一段，失败则从导致失败的阶段重做。需求评审必须人工明确通过。技术评审默认关闭，只有需求澄清写明开启才人工确认。Invoke when 从需求做到合入主干、检查 RD 下一阶段、或落地本仓 AI 交付工作流。"
---

# 交付工作流

把一个 **RD** 从文档做到合入主干。前一 **Delivery Gate** 没过，就不做后一阶段。自动化测试必须真正执行命令。

整条工作流在一个**主 Agent** 里执行。主 Agent 只调度：跑 CLI、维护 `workflow-context.md`、判断下一步。每一段的具体工作由新建的**子 Agent** 完成，子 Agent 只拿本段需要的上下文。主 Agent 根据子 Agent 的返回和 CLI 结果，决定进入下一段，还是重新执行之前有问题的阶段。见 §3.6。

**术语**见仓库根 [GLOSSARY.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/GLOSSARY.md)（AI Delivery）。**门禁真源**见 [ADR-0001](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/docs/adr/0001-delivery-cli-is-sole-gate-truth.md)。

和 `rd-workflow` 的边界：开新需求目录、写需求澄清和 PRD，仍走 `rd-workflow`。Tech Design 要等需求评审人工通过后再写。本 Skill 从已有需求目录开始，检查十阶段。当前段通过后自动做下一段；失败则从导致失败的阶段重做。需求评审未获人工明确通过时停下来问人。技术评审默认关闭；只有 `clarification.md` 写明开启时，才在人工明确通过前停下来问人。

和 `local-deployer` 的边界：自动化测试前必须按 `local-deployer` 重编前后端并启动本地服务（`deploy_local=`）。部署段是把开发分支推到远端并合入默认分支，不是公网生产发布。

## 1. 作用与触发时机

| 场景 | 是否必须 Invoke |
|------|----------------|
| 从需求做到合入主干、补齐交付门禁、看某个 RD 下一阶段 | 是 |
| 只开一个新的需求目录 | 否，走 rd-workflow |
| 只启动本地服务 | 否，走 local-deployer |
| 只检索 AI Coding 资料、不改仓库 | 否，走 ai-coding-landscape |
| 迷路该用哪条 Matt Skill | 否，先走本 Skill 的 `next`；仍迷路再 `/ask-matt` |

## 2. 前置检查

- [ ] 读 [GLOSSARY.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/GLOSSARY.md) 中 **Delivery Gate / Delivery CLI / RD / Scratch Work / All Passed**
- [ ] 需求目录在 `doc/rd/<分类>/RD<NNN>-<名>/`，里面已有或即将写 `requirement.md`
- [ ] 开工先读需求目录里的 `workflow-context.md`；没有就在跑完 `next` 后按 §3.0 建一份
- [ ] 执行前先跑 **Delivery CLI** `next`；只改 `next_action` 点名的那一阶段。文件和 CLI 不一致时以 CLI 为准，并改写该文件
- [ ] 本回合结束前用最新 CLI 结果更新 `workflow-context.md`
- [ ] 禁止把 `/ai-coding` 静态预览或 Agent 自述当成 **All Passed**

## 3. 执行流程

### 3.0 工作流上下文文件

每个需求目录有一份 `workflow-context.md`。它是下一轮开工入口：记下当前进展，以及下一轮必须先读的上下文文件。它不代替 Delivery CLI。过不过仍只看 CLI。

**开工**：已有需求目录时，先读 `workflow-context.md` 的「下一步」和「上下文文件」，再跑 `next`。文件缺失、或其中的阶段状态和 CLI 不一致时，以 CLI 为准，按下面模板重写文件，然后只做 CLI 点名的那一段。不要从聊天记录恢复阶段。

**收工**：做完当前阶段，或本回合结束前，用同一次 `next` 或 `status` 的结果覆盖更新该文件。

```md
# 工作流上下文

- 需求目录：`doc/rd/<分类>/RD<NNN>-<名>/`
- 更新时间：YYYY-MM-DD HH:mm
- 最近命令：`npx --yes tsx workflow/src/cli.ts next <需求目录>`
- 下一步：<next_action 原文>
- 开发分支：`<一组写 feat-短名；多组且组之间无依赖时，每组一个 feat-短名-组名。代码阶段之前写「无」>`
- 需要人工：是/否

## 进展

| 阶段 | 状态 | 说明 |
|------|------|------|
| 需求澄清 | 通过 / 未通过 / 未开始 | |
| 需求文档 | | |
| 需求评审 | | |
| 技术文档 | | |
| 技术评审 | | |
| 执行方案 | | |
| 代码 | | |
| 代码评审 | | |
| 自动化测试 | | |
| 部署 | | |

## 上下文文件

下一轮先读这些路径，再做「下一步」那一段。路径相对仓库根。只列已经存在、且下一轮必须读的文件。本轮改过的文件在说明列写明。

| 用途 | 路径 | 说明 |
|------|------|------|
| 澄清 | `doc/rd/<分类>/RD<NNN>-<名>/clarification.md` | 还没有就不要列 |
| 需求 | `doc/rd/<分类>/RD<NNN>-<名>/requirement.md` | 还没有就不要列 |
| 需求评审 | `doc/rd/<分类>/RD<NNN>-<名>/requirement-review.json` | 还没有就不要列 |
| 技术 | `doc/rd/<分类>/RD<NNN>-<名>/tech-design.md` | 还没有就不要列 |
| 技术评审 | `doc/rd/<分类>/RD<NNN>-<名>/tech-review.json` | 还没有就不要列 |
| 进度 | `doc/rd/<分类>/RD<NNN>-<名>/progress.md` | |
| 测试 Case | `doc/rd/<分类>/RD<NNN>-<名>/test-cases.md` | |
| 后端脚本 | `doc/rd/<分类>/RD<NNN>-<名>/tests/be.py` | 还没有就不要列 |
| 门禁命令 | `doc/rd/<分类>/RD<NNN>-<名>/workflow.env` | 还没有就不要列 |
| 评审报告 | `doc/rd/<分类>/RD<NNN>-<名>/cr-report.md` | 还没有就不要列 |
| 评审证据 | `doc/rd/<分类>/RD<NNN>-<名>/cr.json` | 还没有就不要列 |
| 本文件 | `doc/rd/<分类>/RD<NNN>-<名>/workflow-context.md` | 续跑入口 |

## 本轮

- 做了：
- 未决：
```

新会话只拿到需求目录时，读这份文件，跑 CLI `next` 核对后做那一段。该段通过就继续下一段。

### 3.1 默认入口（先上下文文件，再 CLI）

1. 若用户还没有需求目录，先按 [rd-workflow](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/workspace/agents/skills/rd-workflow/SKILL.md) 写 `clarification.md`，再据此写 `requirement.md`，功能用 F 编号，每条有验收。不要先写代码。需求文档写完后先停下来做需求评审，人工明确通过之前不要写技术文档。rd-workflow 会同时落下初始 `workflow-context.md`。
2. 先读 `workflow-context.md`（没有就先跑 CLI，再按 §3.0 创建）。然后跑 CLI 的 `next`。stdout 为 JSON；看 `next_action` 与 `stages`。这是唯一门禁真源。
3. 主 Agent 按 §3.6 为 CLI 点名的阶段（§3.2）新建子 Agent，等它返回后再跑 `next` 判断。这一段通过后立刻为下一段新建子 Agent，直到某段失败或十段都通过。需求评审不交给子 Agent 自评，主 Agent 把文档交给人，停下等明确结论。技术评审仅在澄清写明开启时同样交给人。每次阶段结果变化后，主 Agent 按 §3.0 更新 `workflow-context.md`。
4. 迷路（不知该 grill / 拆票 / 实现）时用 **Ask Matt**（`agents/skills/ask-matt`）。
5. 写自动化 case（后端用例表、`tests/be.py`、前端自动化脚本）之前，必须先读 §3.2 列出的 poteto-mode 测试相关 skill。其他时候，目标含实跑证据、难题或需要剧本时再用 **Poteto Mode**（`futty_golang/.agents/skills/poteto-mode`）。**Skill 不能代替 Delivery CLI。**
6. 同一时刻默认只有一个子 Agent 在干活。只有代码段多组且组之间无依赖时，才为每组各建一个子 Agent 并行，各自在自己的分支上做。同仓冲突明显时用 worktree 隔开。

### 3.2 十段

前一段没过，不要做后一段。本段通过后，同一回合继续下一段。需求评审除外：必须等人明确通过，不能自动进入下一段。技术评审默认关闭，澄清未写明开启时本段直接通过并进入执行方案；澄清写明开启时，必须等人明确通过。`next` 的 `cause_stage`（与 `rewind_to` 相同）是导致失败的阶段：从那里重新执行，通过后自动进入后续阶段。不要默认退回紧挨着的上一段。`needs_human=true` 时停下来问人从哪一段重开。

1. **需求澄清**：只写 `clarification.md`。必须写明五件事：需求提出人、修改背景、修改的项目、修改的具体内容、边界。任一项空着、写「待定」或「待补充」，就停下来问人，不要编。同时写明技术评审是关闭还是开启：用户没说要开启就写 `## 技术评审` / `关闭`。只有用户明确要开启，才写 `开启`。这一段不写 `requirement.md`。
2. **需求文档**：基于已通过的 `clarification.md` 写 `requirement.md`。提出人、背景、项目、具体内容和边界要和澄清一致。功能编号、验收之外，必须写**用户动线**和一张 mermaid `flowchart` 动线图。功能列表里的功能如果涉及前端（页面、界面或前端行为），该功能要有对应的**原型图**和**交互图**。原型图必须是实际页面的示意图，按页面从上到下的区块标出每个前端模块及其功能，禁止用流程图。交互图用一块 mermaid 图。写完后进入需求评审，不要接着写技术文档。
3. **需求评审**：主 Agent 把 `requirement.md` 交给人看。人可以提意见；有意见就回到需求文档按意见修改，改完再交人看。人没有明确说通过，就不能写 `requirement-review.json` 的 `status=approved`，也不能进入技术文档。人工明确通过后，写入 `requirement-review.json`：`status` 为 `approved`，`reviewer` 为人名，`comments` 为空数组，`sha256` 为当前 `requirement.md` 的 sha256。之后若改了需求文档，旧评审失效，必须重新人工确认。Agent 不得代替人写 approved。
4. **技术文档**：需求评审通过后才改 `tech-design.md`，并同时落盘 HTTP 接口测试脚本（需求目录 `tests/be.py`，用 Python 编写）。点名每个功能编号。整体架构要有架构图和功能流程时序图。详细设计写清前后端落点、关键技术细节、风险，并列出全部改动点。每个改动点写影响面。对现有流程或现有功能有影响的，标明受影响的流程和功能；没有则写「无」。功能点多、且不是一条总依赖链时，按依赖关系聚成多组。有依赖的功能点必须在同一组，组内写清依赖关系和实现顺序。组与组之间不互相依赖，可以分开实现。不要把有依赖的功能点拆进两个组。`test-cases.md` 里，每个标明了现有流程或现有功能影响的改动点至少一条 Case，场景要点名该流程或功能。多方案要对比优劣并写明选择。接口写请求、返回和示例，每个接口标明 `变更：新增` 或 `变更：修改`。表结构写索引和查询语句。测试方案写前端浏览器关键操作流程。后端测试要列出全部用例：每个新增接口、每个修改接口都有正向 case 和反向 case（`BE-` 编号、变更、方向、方法和路径）。`tests/be.py` 必须在脚本内写「使用说明」（如何执行、地址参数、退出码），包含这些编号，用标准库或 requests 发起 HTTP 请求，并对返回参数做断言。这一阶段不执行脚本。

   写用例表、`tests/be.py` 或前端自动化脚本之前，先读完下面三份再落笔：
   - [poteto-mode](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/workspace/futty_golang/.agents/skills/poteto-mode/SKILL.md) 的 Verification：写测试适用 Test Behavior, Not Implementation；用例要能对真实接口或真实页面重跑，适用 Prove It Works。
   - [principle-test-behavior-not-implementation](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/workspace/futty_golang/.agents/skills/principle-test-behavior-not-implementation/SKILL.md)：断言调用方看得到的请求、返回、错误和外部副作用。预期来自需求。不断言内部调用顺序或中间结构。
   - [principle-prove-it-works](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/workspace/futty_golang/.agents/skills/principle-prove-it-works/SKILL.md)：每条 case 必须打真实 HTTP，前端 case 必须走真实页面操作。编译通过或自述通过不算用例。
   写完后：澄清未开启技术评审时进入执行方案；澄清写明开启时进入技术评审，不要接着写执行方案。
5. **技术评审**：默认关闭。`clarification.md` 没有写明开启时，本段直接通过，不写 `tech-review.json`。只有澄清写明开启时，主 Agent 才把 `tech-design.md` 交给人看。人可以提意见；有意见就回到技术文档按意见修改，改完再交人看。人没有明确说通过，就不能写 `tech-review.json` 的 `status=approved`，也不能进入执行方案。人工明确通过后，写入 `tech-review.json`，字段与需求评审相同，`sha256` 对应当前 `tech-design.md`。之后若改了技术文档，旧评审失效。Agent 不得代替人写 approved。
6. **执行方案**：写/改 `progress.md`，按每个 F 分组，组内有 `- [ ]` / `- [x]` 任务行（允许全未勾）。**不要在写文档阶段把 F 勾成完成。**
7. **代码**：先确认设计已覆盖本批修改点。写任何代码前先按详细设计里的组开分支。只有一组，或全部功能点在一条依赖链上：在代码所在仓库新建并切到 `feat-<短名>`，短名取 `RD<NNN>-<短名>`，例如 `RD006-device-auth` → `feat-device-auth`。有多组且组之间没有依赖：不要塞进同一分支。每一组从同一基线开 `feat-<短名>-<组名>`，各组同时实现，只改本组改动点。已有同名分支就切过去。禁止在默认分支上改代码。需求文档若在另一个仓库，用同一套分支名。全部分支名写入 `workflow-context.md` 的「开发分支」。然后按 [knowledge-aware](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/workspace/agents/skills/knowledge-aware/SKILL.md) 和 [project-layout](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/workspace/agents/skills/project-layout/SKILL.md) 读知识库正文，禁止凭记忆落盘。目录规范只读 `main`。架构设计和代码分包读 `base`。代码分包、代码规范、函数流程：当前子域有对应文件就按子域，没有则读 `base`。改接口或存储时再读 `base` 的接口协议、存储协议。层序以 `base/overview-futty.md` §3.1 / §3.2 为准。然后在 `workflow.env` 用 `code=` 写下路径并实现。每条路径都要能在刚读到的规范里指出对应小节，且文件名出现在技术文档里。对不上就停，不自造目录。禁止文档未改就开始写新功能代码。代码改完不要主动改知识库，除非用户明确要求同步。
8. **代码评审**：Invoke **project-code-review**。先把评审报告写到需求目录 `cr-report.md`。报告必须有三节，且每节有正文：`## 代码实现的功能`（这次代码实现的全部功能）、`## 对现有系统的影响`、`## 代码CR意见`（每条写严重程度：阻塞 / 重要 / 次要 / 判断）。意见里没有阻塞项时，该节写明「无阻塞性问题」，并自动写入 `cr.json`：`{"status":"approved","skill":"code-review","blocking":[]}`，然后立刻进入下一段。意见里有阻塞项时不要写 approved；导致失败的是代码，先改代码再重新评审。多组且组之间没有依赖时，每一组在自己的分支上单独评审，另写 `cr-<组名>.json`；汇总报告和汇总 `cr.json` 仍要有。新 RD 不要用 `cr_skip=1`（仅存量）。
9. **自动化测试**：先按 [local-deployer](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/workspace/agents/skills/local-deployer/SKILL.md) 重新编译前后端，并启动本地服务，再通过脚本测试。在 `workflow.env` 写 `deploy_local=`，直接复用 local-deployer 的 `futty_golang/scripts/start_all.sh`，不要为需求另写部署脚本。命令先停掉本需求的服务，再用 `start-* --rebuild` 重编后端并启动、等健康检查通过，然后编译前端（`npm --prefix <前端目录> run build`）。例：`deploy_local=bash futty_golang/scripts/start_all.sh stop-ch; bash futty_golang/scripts/start_all.sh start-ch --rebuild && npm --prefix futty_golang/front_end/drama_walker run build`。CLI 跑自测时先执行 `deploy_local=`，退出码非 0 就不跑测试脚本：编译报错的原因是代码，启动或脚本问题的原因是自动化测试。CLI 执行命令时已把 `127.0.0.1`、`localhost` 加进 `NO_PROXY`。测试脚本的地址要指向这次启动的端口。多组且组之间没有依赖时，每一组单独跑本组用例，把测试报告落盘为 `tests/report-<组名>.txt`，并在 `workflow.env` 用 `groups=` 列组名。写 `test_fe=` 与 `test_be=`。`test_be=` 指向技术文档阶段已经写好的 Python HTTP 脚本，脚本里要有全部 `BE-` 用例编号。前端脚本按设计里的浏览器操作流程跑，后端脚本打 HTTP API 并断言返回参数。补或改这两份脚本时，同样先读技术文档阶段列出的三份 poteto skill。后端脚本的标准输出必须是测试报告：开头是全部用例的总结（用例总数、通过数、未通过数，以及每条用例的名称、接口和是否通过），后面是每条用例的明细，包含名称、测试接口、测试场景、测试预期、请求内容、返回结果、是否通过。然后执行 `next`，让 CLI 自己跑这两条命令。失败时脚本输出必须能看出原因，报告仍要打出来。
10. **部署**：前面九段都通过后，把本地开发分支推到远端，再合入默认分支并推送。每个改过的仓库各做一遍（如 `futty_golang` 与 `workspace`）：
   1. 提交开发分支上的改动，`git push -u origin <开发分支>`。
   2. `git checkout master && git pull --ff-only`，`git merge <开发分支>`，`git push origin master`。远端默认分支是 `main` 的仓库用 `main`。
   3. 合并有冲突时停下来，导致失败的是代码，解决后重走代码评审与自动化测试。

   在 `workflow.env` 为每个仓库写一行 `deploy=<仓库路径> <开发分支>`（路径相对仓库根，`.` 表示需求文档所在仓库）。CLI 会 `git fetch`，然后检查三件事：远端有该开发分支，本地分支没有未推送的提交，远端默认分支已包含它。不要写公网生产发布。

**All Passed** 表示开发分支已推到远端并合入默认分支，不等于生产已发布。

十段都显示通过后：**再**按 rd-workflow 勾该需求 `progress.md` 的 F。

### 3.3 RD 与 Scratch Work

- **RD**（`doc/rd/`）是正式交付真源。
- **Scratch Work**（`.scratch/<feature>/`）只服务单次 Agent 构建（Matt `to-spec` / `to-tickets` / wayfinder）。
- Scratch 结论须**人确认后**并回 `doc/rd/`（requirement / tech-design / progress）。禁止 Agent 自动覆盖 RD；也不要把 Scratch 当门禁真源。

### 3.4 工作台

`/ai-coding` 只展示并触发门禁（例如 `POST .../gate/run` 调 CLI）。列表或静态评估不得当作 All Passed。

### 3.5 改本工作流本身

改 `workflow` 时，`test=` 必须跑 CLI `self-test` 且通过。样例需求：[RD002-ai-coding-workbench](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/rd/ai-workbench/RD002-ai-coding-workbench/requirement.md)。

命令：

```bash
npx --yes tsx workflow/src/cli.ts status doc/rd/ai-workbench/RD002-ai-coding-workbench
npx --yes tsx workflow/src/cli.ts next doc/rd/ai-workbench/RD002-ai-coding-workbench
npx --yes tsx workflow/src/cli.ts self-test
```

`workflow.env` 示例：

```
code=workflow/src/cli.ts
test_fe=npx --yes tsx workflow/src/cli.ts self-test
test_be=npx --yes tsx workflow/src/cli.ts self-test
deploy=. feat-delivery-workflow
```

同目录 `cr.json`：`{"status":"approved","skill":"code-review","blocking":[]}`。

人工决定重开阶段后：

```bash
npx --yes tsx workflow/src/cli.ts reset-retry <需求目录>
```

### 3.6 主 Agent 与子 Agent

术语：主 Agent 即 GLOSSARY 的 **Main Agent**，子 Agent 即 **Stage Agent**。

**主 Agent 做什么**：读 `workflow-context.md`，跑 `next`，按下表给 CLI 点名的阶段新建一个子 Agent（Cursor 里用 Task 工具新开，不复用旧子 Agent），等它返回，再跑 `next`，按返回和 CLI 结果决定下一步，最后更新 `workflow-context.md`。主 Agent 不自己写需求、设计、代码或测试脚本，也不把整段聊天记录转给子 Agent。需求评审由主 Agent 把文档交给人，不新建子 Agent 去写 approved。技术评审只在澄清写明开启时同样交给人。

**子 Agent 只拿这些**：

| 阶段 | 交给子 Agent 的上下文 | 子 Agent 产出 |
|------|----------------------|---------------|
| 需求澄清 | 用户需求原文；已有的 `clarification.md`；§3.2 第 1 条 | `clarification.md` |
| 需求文档 | 已通过的 `clarification.md`；已有的 `requirement.md`；§3.2 第 2 条；rd-workflow | `requirement.md` |
| 需求评审 | 不建子 Agent。主 Agent 把 `requirement.md` 交给人 | 人明确通过后，主 Agent 写 `requirement-review.json` |
| 技术文档 | 已通过需求评审的 `requirement.md`；已有的 `tech-design.md`、`test-cases.md`、`tests/be.py`；§3.2 第 4 条及其三份 poteto skill；knowledge-aware | `tech-design.md`、`test-cases.md`、`tests/be.py` |
| 技术评审 | 澄清未开启时不建子 Agent，本段直接通过。澄清写明开启时不建子 Agent，主 Agent 把 `tech-design.md` 交给人 | 开启且人明确通过后，主 Agent 写 `tech-review.json` |
| 执行方案 | `requirement.md` 的功能列表；`tech-design.md` 的分组与改动点；已有的 `progress.md`；§3.2 第 6 条 | `progress.md` |
| 代码 | 本组的改动点与实现顺序（只给本组）；本组分支名；`progress.md`；§3.2 第 7 条；knowledge-aware、project-layout | 本组代码；`workflow.env` 的 `code=` 行 |
| 代码评审 | 开发分支相对默认分支的 diff 范围；`requirement.md`；`tech-design.md`；§3.2 第 8 条；project-code-review | `cr-report.md`；无阻塞时 `cr.json` |
| 自动化测试 | `workflow.env`；`test-cases.md`；`tests/` 下脚本；§3.2 第 9 条；local-deployer | `deploy_local=`、`test_fe=`、`test_be=` 行；脚本修补 |
| 部署 | 改过的仓库路径、开发分支、默认分支；§3.2 第 10 条 | 推送与合入；`deploy=` 行 |

重做某一段时，再加上：CLI 的 `reason`、`test_report` 摘录，以及上一个子 Agent 返回的「问题」。代码评审交给新子 Agent，不交给写代码的那个。

**子 Agent 的约束**：只改本段产出里的文件；不跑 `next`（会累计重试次数），要自查只用 `status`；不做其他阶段；除部署段外不提交、不推送。

**子 Agent 必须按这个格式返回**：

```
阶段: <阶段名>
结果: 完成 / 受阻
改动文件: <路径列表>
自查: <对照本段通过条件逐条说明>
问题: 无 / <具体问题>
怀疑有问题的前序阶段: 无 / <阶段名 + 原因>
```

**主 Agent 怎么判断**：

```mermaid
flowchart TD
  A[子 Agent 返回] --> B[主 Agent 跑 next]
  B --> C{CLI 本段通过?}
  C -- 否 --> D{needs_human?}
  D -- 是 --> H[停下问人]
  D -- 否 --> E[按 cause_stage 新建子 Agent 重做该段]
  C -- 是 --> F{返回里有怀疑的前序阶段?}
  F -- 否 --> G[新建子 Agent 做下一段]
  F -- 是 --> I{该问题是否已重做过一次?}
  I -- 否 --> J[新建子 Agent 重做该前序阶段，带上问题]
  I -- 是 --> H
```

1. 是否通过只看 CLI。子 Agent 说「完成」但 CLI 没过，按 `cause_stage` 重做；子 Agent 说「受阻」，主 Agent 也先跑 `next` 再判断。CLI 点名需求评审且未通过时，主 Agent 停下问人，不新建子 Agent 代写 approved。技术评审仅在澄清写明开启且未通过时同样停下问人。人提了意见，就按 `cause_stage` 回到需求文档或技术文档修改，改完再交人看。
2. CLI 通过，但子 Agent 指出前序阶段有问题（例如设计漏了改动点、用例和需求对不上），主 Agent 先核对该问题，属实就从那一段新建子 Agent 重做，然后按顺序重走后续各段。
3. 同一个前序问题重做过一次仍被指出，或 CLI 给出 `needs_human=true`：停下来问人。
4. 子 Agent 返回格式不全：主 Agent 不猜，给同一段新建子 Agent 重做，并在任务里写明缺了哪一项。

## 4. 常见失败 → 处理映射

| 现象 | 可能原因 | 处理 |
|------|----------|------|
| 需求澄清缺项 | 提出人、修改背景、修改的项目、具体内容或边界没写清 | 停下来问人，补进 `clarification.md`，不要编 |
| 需求或技术文档还没人工确认 | 文档已写完，但人还没明确通过 | 停。把文档交给人。有意见就改文档；人明确通过后写入对应的 `*-review.json` |
| 人工评审后又改了文档 | `sha256` 对不上当前文档 | 旧评审失效。重新交人看，通过后再写评审文件 |
| 功能列表写了前端却没有图 | 只有页面说明，或原型图画成了流程图 | 按实际页面画示意图，标出每个前端模块及其功能；交互图另给 |
| 技术文档未覆盖某个 F 编号 | Tech 漏写 | 把该编号写进 `tech-design.md`，不要从需求里删掉来凑通过 |
| 技术文档未通过，原因是用例或 HTTP 脚本 | 新增/修改接口没有正向和反向 case，或 `tests/be.py` 不是带使用说明的 Python 脚本 | 先读 §3.2 的三份 poteto skill，再按接口补齐用例表，用 Python 重写脚本并在开头写使用说明 |
| 详细设计只有文件清单 | 没写影响面，没标现有流程或现有功能，或组之间仍有依赖 | 按改动点补影响面；有依赖的功能点放进同一组并写实现顺序；组与组之间必须独立；测试 Case 覆盖这些影响 |
| 执行方案未通过 | progress 未按 F 分组或无勾选行 | 按 F 分组并加 `- [ ]` / `- [x]` |
| CR 未通过且没有报告或 `cr.json` | 评审报告或证据还没写 | 导致失败的是代码评审。写出 `cr-report.md`。无阻塞意见则写入 `cr.json`，通过后自动进入自动化测试 |
| CR 意见有阻塞项 | 代码有必须先改的问题 | 不要写 approved。导致失败的是代码。先改代码，再重新评审 |
| 未配置 `deploy_local=` | 自测前没有重编和启动本地服务 | 按 local-deployer 配置 `futty_golang/scripts/start_all.sh` 命令，导致失败的是自动化测试 |
| 本地部署失败，测试未执行 | 前后端编译报错，或服务没起来 | 编译报错从代码重做；端口、代理、启动脚本问题从自动化测试重做。看 `log/*.log` |
| 测试返回体全空 | 服务没在测试地址上监听，或请求走了代理 | 先跑 `deploy_local=`，核对端口；不要据此改业务代码 |
| 自测退出非 0 | 行为不符合需求，或脚本本身有问题 | 报告里用例未通过：从代码重做。脚本缺用例、缺报告格式：从技术文档重做。通过后自动进入后续阶段 |
| 自动化测试未输出报告 | 后端脚本没有「总结在前、明细在后」的报告 | 从技术文档重做脚本：按用例补上名称、测试接口、测试场景、测试预期、请求内容、返回结果、是否通过 |
| 同一阶段以同一原因第二次仍失败 | 从导致失败的阶段重做过一次，原因没变 | 停下来问人从哪一段重开，然后 `reset-retry` |
| 代码写在默认分支上 | 代码阶段没有先建 `feat-<短名>` | 停。按 §3.2 代码段建好分支并切过去，再继续 |
| 多组无依赖功能点在同一分支 | 没有按组并行 | 每组开 `feat-<短名>-<组名>` 同时实现，并分别留下 `cr-<组名>.json` 和 `tests/report-<组名>.txt` |
| 代码路径对不上知识库 | 没读规范，或用了过期分层 | 停。按 project-layout 重读目录规范和分包规范（领域专页优先）后再落 |
| 代码未过但自测命令被执行了 | CLI 短路缺陷 | 先跑 `self-test` |
| 开发分支未推送到远端 | 部署段只在本地合并 | `git push -u origin <开发分支>` 后再合入默认分支 |
| 开发分支未合入默认分支 | 只推了分支，没合 master | 切到 master，`git pull --ff-only`，合入开发分支并 `git push origin master` |
| 合入默认分支有冲突 | 默认分支在开发期间前进了 | 停。导致失败的是代码：解决冲突后重走代码评审和自动化测试 |
| 部署命令想发布生产 | 把部署写成上线 | 不要写。部署段只到合入默认分支 |
| 把页面绿灯当 All Passed | 静态评估冒充 CLI | 必须再跑 Delivery CLI `next`/`status` |
| 用 Scratch 票代替 RD | 混淆施工层与正式真源 | 人确认后再并回 `doc/rd/` |
| 主 Agent 自己写了代码或文档 | 没把阶段交给子 Agent | 停。按 §3.6 新建子 Agent 做该段，主 Agent 只调度 |
| 子 Agent 改了别的阶段的文件，或跑了 `next` | 交给它的约束不全 | 主 Agent 跑 `next` 以 CLI 为准；重建子 Agent 时写明 §3.6 的约束 |
| 子 Agent 说完成但 CLI 没过 | 子 Agent 自述不算门禁 | 按 `cause_stage` 新建子 Agent 重做，带上 CLI 原因 |
| 新会话不知道做到哪一段 | 没有 `workflow-context.md`，或文件和 CLI 不一致 | 跑 `next`，按 §3.0 重写该文件，做 `next_action`；通过后自动做下一段 |

## 5. 对应代码 / 文档位置

- Delivery CLI：[cli.ts](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/workspace/workflow/src/cli.ts)
- 术语：[GLOSSARY.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/GLOSSARY.md)
- ADR：[0001-delivery-cli-is-sole-gate-truth.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/docs/adr/0001-delivery-cli-is-sole-gate-truth.md)
- Issue tracker 约定：[issue-tracker.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/docs/agents/issue-tracker.md)
- 开新 RD：[rd-workflow/SKILL.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/workspace/agents/skills/rd-workflow/SKILL.md)
