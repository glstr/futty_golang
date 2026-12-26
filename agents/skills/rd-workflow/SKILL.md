---
name: "rd-workflow"
description: "按 RD005 写 PRD/Tech/progress/test-cases 四件套；新增功能必须先改需求与技术文档，代码完成后再勾 progress 与测试 Case。Invoke when 开新需求/立项/写 PRD/开 Tech Design/写测试 Case/给已有 RD 加功能/更新进度。"
---

# RD 需求落地工作流 / RD Workflow

> 这个 Skill 解决**谁**的**什么具体痛点**？
> 面向本项目**产品 Owner / 技术 Lead / 需求提出者**。痛点：每次开新需求，大家忘了 requirement-template 是 PRD、rd-template 是 Tech Design，经常把文档混写、缺进度或缺测试 Case，或 Tech Design 写了 IN SCOPE 外的内容，或 RD 编号撞车，或目录少建了 index.md 导致 rd-index 没登记。
>
> 和全局 builtin Skill / 本项目其他 Skill 的**边界是什么**？
> - 与 `knowledge-aware`：先 Invoke `knowledge-aware` 读 doc 知识库（含 RD 索引），**然后** Invoke 本 Skill 执行创建动作。`knowledge-aware` 只负责 "读+改后同步清单"，具体 RD 创建流程由本 Skill 主导。
> - 与 `knowledge-builder`：`knowledge-builder` 负责知识库正文目录（main/base/domain）和根目录 `spec-knowledge.md`，以及 `index-xxx`、`manifest-xxx` 文件名；RD 四件套内容与编号规则由本 Skill 负责。
> - 与 `skill-factory`：`skill-factory` 只用来创建 Skill 本身，不参与 RD 流程。
>
> 输出产物是什么？
> 1. 新建目录 `doc/rd/<分类>/<RD<XXX>-<名称>>/`（分类见 §0.4a）
> 2. 目录内写入 **5 个文件**（四件套 + 索引）：`requirement.md`（背景/场景/功能/交互 + §4.2 / §7）/ `tech-design.md`（架构/方案/功能拆解/接口协议）/ `progress.md`（任务拆分 + 勾选）/ `test-cases.md`（场景/步骤/预期/完成情况）/ `rd-RD<XXX>-<名称>-index.md`
> 3. 对话中输出「新增 RD 摘要 + 下一步动作建议 + 知识库同步清单（含 rd-index.md / `<分类>-index.md` 更新条目）」，等待用户确认后执行同步。
> 4. 已有 RD **新增功能**时，顺序固定：先改 `requirement.md` + `tech-design.md` + `test-cases.md` 骨架 → 再写代码 → **代码完成后再**更新 `progress.md` 与 `test-cases.md` 完成情况（见 §0.7 / §3.6）。
>
> ⚠️ 触发优先级：用户说开新需求 / 写 PRD / 给已有 RD 加功能 → **只走本 Skill**，不要让 knowledge-aware 或 knowledge-builder 独立输出 RD 相关文档。

---

## 0. 核心原则 / 不可违背的硬约束（8 条，一屏）

1. **四件套不可缺省**：所有 RD 默认同时产出 `requirement.md` + `tech-design.md` + `progress.md` + `test-cases.md`（另加本 RD 索引）。除非用户明确说明「这是小需求（≤1 人日、不涉及 DB/API、纯前端样式）」，且技术负责人确认，才可跳过 Tech Design **全量章节**；此时 PRD §1 必须标注 `Tech Design: 无需`，并保留 Tech Design 文件占位。**progress / test-cases 不可豁免。**
2. **PRD 先于 Tech Design，不得倒序**：Tech Design §2 需求映射表的每一行，必须能在 PRD §4.2 Feature List 的 F 编号中找到对应；绝不允许 Tech Design 先写了一堆接口，再回头倒逼 PRD 补 F 编号。
3. **RD 编号按分类独立递增**：只在目标 `doc/rd/<分类>/` 内扫描 `RD*`，取该分类最大 NNN + 1；**跨分类允许同号**。禁止在同一分类内跳号、复用已删编号、或同号不同名。
4. **目录命名强制 `RD<NNN>-<kebab-case中文名转拼音或短名>`**：如 `drama_walker/RD001-product-paywall`，禁止空格、中文、下划线、大写字母（NNN 是 3 位零填充数字）。
4a. **必须落在分类目录下**：`doc/rd/<分类-slug>/RD<NNN>-<kebab>/`。分类 slug 白名单：`baby-journal`、`drama_walker`、`drama_operations`、`drama_maker`、`drama_seller`、`ai-workbench`、`data-display`、`frontier-intel`、`wechat-minigame`。开新需求时向用户确认分类；未指定则必须先问清分类，禁止臆造。每分类有 `<slug>-index.md`。后端代码落点对齐 `futty_golang/back_end/projects/<同一分类-slug>/`。从 `futty_golang/` 内部写路径时仍用 `back_end/projects/<同一分类-slug>/`。
5. **知识库同步清单必须等待用户明确确认后才写入 `doc/rd/rd-index.md` 与对应 `<分类>-index.md`**：禁止在用户未确认前修改索引；未登记 rd-index 的 RD 视为「草稿，不算正式立项」。
6. **四件套内容硬约束**（章节样板：PRD/Tech/progress 对照 `baby-journal/RD002-baby-growth-journal`；test-cases 对照 `doc/template/test-cases-template.md`）：
   - **需求文档**必须写清：**需求背景、业务场景、业务功能、交互流程**；并有 §4.2 功能列表 + §7 验收标准（每个进入本版的 F 至少一条 AC）。功能列表涉及前端时，为这些功能补原型图和交互图。原型图按实际页面画示意图，标出各前端模块及其功能，禁止用流程图。复杂规则写在 §5。
   - **技术文档**必须写清：**系统架构设计、技术方案说明、功能拆解、接口协议说明**；§2 每个 F 一行映射，§11 任务能对上 progress。范围不超过 PRD §2.3。每个新增和修改的 HTTP 接口都要列出正向和反向 case，并用 Python 把 HTTP 测试写到需求目录 `tests/be.py`，脚本内写使用说明。详细设计列出全部改动点，每个写影响面；影响现有流程或现有功能的要标明，没有则写「无」。功能点多、且不是一条总依赖链时，按依赖关系聚成多组。有依赖的功能点必须在同一组，组内写清依赖关系和实现顺序。组与组之间不互相依赖。写这些自动化 case 之前，先读完 [poteto-mode](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/workspace/futty_golang/.agents/skills/poteto-mode/SKILL.md) 的 Verification、[principle-test-behavior-not-implementation](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/workspace/futty_golang/.agents/skills/principle-test-behavior-not-implementation/SKILL.md) 和 [principle-prove-it-works](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/workspace/futty_golang/.agents/skills/principle-prove-it-works/SKILL.md)：断言调用方看得到的请求、返回和外部副作用，预期来自需求，并且每条 case 能对真实 HTTP 或真实页面重跑。
   - **进度文档**必须**拆分具体任务**，按 F 分组用 `[x]` / `[ ]` **跟踪完成状态**，并有总览计数。禁止用一段「已完成 / 进行中」代替逐条勾选。
   - **测试 Case 文档**必须罗列 Case；每个 Case 写清 **场景、操作步骤、预期结果、测试完成情况**。本版每个 F 至少一条 TC；禁止只写「自测通过」。详细设计标明影响了现有流程或现有功能的改动点，至少一条 Case 的场景要点名该流程或功能。
7. **已有 RD 新增功能：需求 → 技术 → 测试 Case 骨架 → 代码 → progress / 测试完成情况（不可颠倒）**：
   1. 先更新 `requirement.md`（§4.2 增 F、§7 增 AC，必要时改背景/场景/交互）；
   2. 再更新 `tech-design.md`（§2 增映射、§11 增任务，必要时补架构/接口）；
   3. 同步在 `test-cases.md` 为新 F 补 TC 骨架（完成情况先 `[ ]`）；
   4. 文档齐了再写代码；**禁止**先写代码再补文档；
   5. **代码落地并自测后**，再更新 `progress.md` 勾选，并在 `test-cases.md` 填写实际结果与完成情况。
8. **缺任一四件套文件 → 文档不齐全，不能进入开发门禁**（与 `spec-directory-structure.md` §7.1 / `knowledge-builder` 一致）。

---

## 1. 作用与触发时机

| 场景关键词 / 用户可能会说的原话 | 是否必须 Invoke | 备注 / 边界说明 |
|-------------------------------|----------------|----------------|
| 「开一个新需求」「立项」「启动 RD」「做一个新的 RD」 | ✅ 是 | 标准完整流程：分配编号 → 建目录 → 写两份文档 → 输出同步清单 |
| 「写 PRD」「开 PRD」「生成 PRD 模板」 | ✅ 是 | 若用户只提 PRD，也默认建 Tech Design 占位；若用户强说"只写 PRD 不要 Tech"→ 触发 §0.1 豁免流程，先追问技术负责人确认 |
| 「写技术设计文档」「开 Tech Design」「生成技术方案」 | ✅ 是 | 执行前必须先检查对应目录有没有 requirement.md（PRD）；没有 → 先问「PRD 写了吗？请先建 PRD 再建 Tech Design」，有则按 §3.3 分支 B 走 |
| 「创建 RD006 目录」「建 doc/rd/RD<xxx>」「新建 RD 目录」 | ✅ 是 | 走 3.1 主流程 |
| 「我要给这个需求写个文档」「整理一下这个需求的说明」 | ✅ 是 | 先 AskUserQuestion 问清是 PRD 还是 Tech Design，再走对应分支 |
| 「改一下现有的 PRD/Tech Design 内容」「补充 RD003 的功能表」 | ✅ 是（走 §3.6，只改文档） | 给已有 RD 增改 F/AC：先改 requirement，再改 tech-design；本回合不写代码、不勾完成 |
| 「给 RD00X 加功能」「新增 Fxx」「实现某某能力」 | ✅ 是 | 走 §3.6：先文档 → 再代码 → 最后 progress |
| 「更新 RD 进度」「写一下进度」「这个需求做到哪了」 | ✅ 是（只更新进度） | 仅当对应代码已落地，或用户只要查看现状。按 §3.5。没有该文件则补建后再更新 |
| 「写测试 Case」「补 test-cases」「更新测试完成情况」 | ✅ 是 | 按 §3.1 步骤 5b / §3.5b；无文件则先按模板补建 |
| 「改代码 / 修 bug」且属于已立项 RD 的新功能 | ✅ 是 | 先检查 PRD/Tech/test-cases 是否已有该 F；没有则先走 §3.6，再写代码，最后勾 progress 与测试 |
| 「修无关 bug / 纯文案 / 明确说不写文档」 | ❌ 否 | 走 knowledge-aware 改代码；与已立项 RD 功能无关时可不碰 progress |
| 「生成 skill / 建知识库目录 / 启动服务」 | ❌ 否 | 对应 skill-factory / knowledge-builder / local-deployer |

---

## 2. 前置检查清单（执行任何步骤前先做这 3 件，避免 80% 低级错误）

- [ ] **读取 RD 索引 + 模板索引**（通过 Invoke `knowledge-aware` → 或直接 Read 两个文件）：
  1. `doc/rd/rd-index.md` — 列出现有所有 RD，拿到最新 NNN 编号，确认不撞号；
  2. `doc/template/template-index.md` — 确认 PRD/Tech 两模板的最新定位描述与 12 章节速览卡；
  3. **格式样板必读**（四件套对照写，不另起更短结构）：
     - `doc/rd/baby-journal/RD002-baby-growth-journal/requirement.md`（背景/场景/功能/交互；§4.2 / §5 / §7）
     - `doc/rd/baby-journal/RD002-baby-growth-journal/tech-design.md`（架构/方案/§2 映射/接口/§11 任务）
     - `doc/rd/baby-journal/RD002-baby-growth-journal/progress.md`（按 F 分组勾选）
     - `doc/template/test-cases-template.md`（场景/步骤/预期/完成情况）
- [ ] **确认目录规范**：Read `doc/knowledge/main/spec-directory-structure.md` §7 / §7.1，确认 rd 四件套硬约束。
- [ ] **向用户确认 3 个必要参数（缺一不可）**（若用户原话里已给出可跳过对应提问）：
  1. **RD 名称**（2~10 个中文词或英文短名，用于生成 kebab-case 目录后缀，例：「宝宝成长日记」→ `baby-growth-journal`）
  2. **一句话核心价值**（填到 PRD §1 卡片 + Tech Design §1 卡片，例：「为棉花糖 App 新增 0~5 岁宝宝生长曲线+身高体重记录」）
  3. **提出人 / 产品 Owner 姓名 + 技术 Lead 姓名**（填到两份文档 §1）；若后续有变更，用户可自行修改。
  4. **业务分类**（§0.4a 八选一；决定 `doc/rd/<分类-slug>/` 落点）

---

## 3. 执行流程

### 3.1 主流程（用户 80% 情况：开一个全新 RD，默认双文档都要）

1. **步骤 1：确认分类 + 分配该分类内 RD 编号**
   - **先确认分类 slug**（§0.4a）；用户未指定 → 先问清分类再落盘；
   - 仅遍历 `doc/rd/{category}/RD*`，正则 `^RD(\d{3})-` 提取该分类 NNN；
   - `newNNN = max(existing in category, or 0) + 1`，格式化为 3 位零填充（例：该类 max=5 → 006）；
   - 如果该分类尚无 RD → newNNN = 001；
   - **若用户主动指定了编号**且大于 max+1 → 警告跳号；默认拒绝，除非用户二次确认。

2. **步骤 2：生成目录名 + 创建目录**
   - 目录名：`RD{newNNN}-{kebab-case-of-name}`；
     - 中文名称转 kebab-case 规则：取 3~8 个核心词拼音，用连字符；若用户给了英文名直接用；
     - 例：「宝宝成长日记」→ `baby-growth-journal`；「素材展示页优化」→ `material-display-v2`；
   - 用 `RunCommand` 执行 `mkdir -p doc/rd/{category}/RD{newNNN}-{kebab}`；
   - 若分类目录尚无 `<category>-index.md`，按现有分类索引格式补建；
   - 校验返回码 0，若错误 → 映射 §4 失败处理表。

3. **步骤 3：按 RD005 写 requirement.md（背景 / 场景 / 功能 / 交互必写）**
   - **章节**：与 `doc/rd/baby-journal/RD002-baby-growth-journal/requirement.md` 对齐，保留 §1～§12 与变更记录。字段名、表头不要改成另一套。
   - **§1 卡片**填用户已给的事实：RD 编号、中文名称、一句话价值、提出人、产品负责人、`{Today} / v0.1（草稿）`、状态 `Draft`。没给的姓名写 `待定`。
   - **必写内容**：
     - **需求背景**：§2.1（痛点/机会/现状/不做的后果）；
     - **业务场景**：§3（用户画像 + 使用场景）；
     - **业务功能**：§4.1 用户故事 + §4.2 功能列表（一个 F = 一个可单独验收的功能）；
     - **交互流程**：§5 按有争议或复杂的 F 展开字段/流程/边界；一句话能说清的可留在 §4.2。
   - **验收标准（必有）**：§7 用表，列「AC 编号、验收项、操作步骤/输入、预期结果、通过标记」。本版每个 F 至少一条 AC。另写 §7.3 全局回归。
   - 用户原话里已经有功能：按原话拆 F 和 AC，**不增加**用户没提的功能。用户还没说清功能：§4.2 与 §7 保留表头，表体一行写「待补充」，并在文首注明「功能拆解未定稿，不能开发」。
   - **写入**：Write `doc/rd/{category}/RD{newNNN}-{kebab}/requirement.md`。

4. **步骤 4：按 RD005 写 tech-design.md（架构 / 方案 / 功能拆解 / 接口协议必写）**
   - **章节**：与 `doc/rd/baby-journal/RD002-baby-growth-journal/tech-design.md` 对齐（§1 技术卡片至 §12 参考链接，含变更记录）。
   - §1 填对应 RD、文档名、技术负责人、`{Today}`、版本。PRD §4.2 仍是「待补充」时，状态写 `Placeholder（待功能拆解定稿）`；已有 F 列表时写 `草稿`。
   - **必写内容**：
     - **系统架构设计**：§3（架构图 + 选型）；
     - **技术方案说明**：贯穿 §3～§7 的关键路径、落点与风险；
     - **功能拆解**：§2 需求映射——PRD 每个 F 恰好一行（落点不确定写「待设计」，禁止漏/多 F）；
     - **接口协议说明**：§4（路径、请求/响应、错误码约定）；无新接口时写明「本 RD 无新增 HTTP 接口」并说明原因。
   - **§11 任务拆解**：每个子任务一条，交付物能对应 progress 勾选项。PRD 未拆功能时，§11 只留表头并写「待 §4.2 定稿后拆」。
   - **写入**：Write `doc/rd/{category}/RD{newNNN}-{kebab}/tech-design.md`。

5. **步骤 5：按功能拆解写 progress.md**
   - **写入**：`doc/rd/{category}/RD{newNNN}-{kebab}/progress.md`
   - 格式对照 `doc/rd/baby-journal/RD002-baby-growth-journal/progress.md`：文首说明对照哪份 PRD/TD、统计日、完成只认已落地代码或已写完文档；然后是总览表、`[x]`/`[ ]`、按 F 分组、已完成明细、建议的下一步。
   - **PRD §4.2 已有 F 时（默认）**：每个 F 一组，标题写成 `## N. {功能名} {F编号}（已完成数/本组总数）`。组内每条是该 F 拆出的小需求（来自 §7 的 AC，或 §5/技术文档 §11 里可单独验收的表、接口、页面），编号稳定（A1、B1…），一句话写验收物。创建当天这些条目标 `[ ]`，已完成明细先空着或只记文档骨架。总览数字等于全部勾选项，不能只按 F 的个数计。
   - **PRD §4.2 仍是「待补充」时**：只用下面的文档骨架，并在「建议的下一步」写明先补功能拆解和验收标准。F 列表一定稿，同一回合改成按 F 分组，删掉「待拆」占位。
   - 骨架（仅功能未拆开时使用）：
     ```
     # RD{newNNN} {中文名称} — 进度

     对照 requirement.md / tech-design.md 拆成可单独验收的小需求。
     统计日：{Today}。完成标记只认仓库里已经落地的代码或已写完的文档，计划写了但没落地的不算完成。

     ## 总览

     | 项 | 数量 |
     |----|------|
     | 小需求合计 | **3** |
     | 已完成 | **1** |
     | 未完成 | **2** |
     | 完成率 | **33%**（1/3） |

     标记：`[x]` 已完成，`[ ]` 未完成。

     ## 1. 文档骨架（1/4）

     - [x] D1 创建 requirement.md、tech-design.md、progress.md、test-cases.md、index
     - [ ] D2 按 RD005 写 requirement.md：背景/场景/功能/交互 + §4.2 + §7
     - [ ] D3 把每个 F 同步进 tech-design.md §2 / 接口协议，并拆 progress 分组
     - [ ] D4 按 test-cases-template 为每个 F 写 TC（场景/步骤/预期，完成情况先 [ ]）

     ## 已完成明细

     | 编号 | 完成依据 |
     |------|----------|
     | D1 | `doc/rd/{category}/RD{newNNN}-{kebab}/` 四件套 + 索引已存在 |

     ## 建议的下一步

     先写 requirement.md 的背景/场景/功能/交互与 §7。定稿后按每个 F 重写 progress 分组与 test-cases，并重算总览。
     ```

5b. **步骤 5b：按功能拆解写 test-cases.md**
   - **写入**：`doc/rd/{category}/RD{newNNN}-{kebab}/test-cases.md`
   - **模板**：对照 `doc/template/test-cases-template.md`。
   - **PRD §4.2 已有 F 时**：每个 F 至少一条 TC；每条必须含 **场景、操作步骤、预期结果、完成情况**（创建当天完成情况全为 `[ ]`，实际结果写「—」）。可从 §7 AC 衍生，编号如 `TC-F01-01`。
   - **PRD 仍待补充时**：只写测试卡片 + 空分组表头，文首注明「功能未定稿，Case 待补；不能提测」。
   - 禁止用一段「自测通过」代替 Case 清单。

6. **步骤 6：生成 index.md**
   - 文件名：`rd-RD{newNNN}-{kebab}-index.md`（严格遵循 knowledge-builder「路径-文件名」命名规则）
   - 正文骨架（3 节）：
     1. **标题**：`# RD{newNNN} 需求文档索引 — {中文名称}`
     2. **§1 文档清单**：5 行链接表格（requirement.md / tech-design.md / progress.md / test-cases.md / 本 index.md）+ 可选「设计稿/raw 快照等外部资料：（评审后补充）」
     3. **§2 变更记录**：表头「日期 | 版本 | 修改人 | 变更说明」，第一行填 `{Today} | v0.1 | {提出人} | 初始创建：四件套（PRD+Tech+进度+测试Case）骨架`
   - **写入**：Write 到同一目录下。
   - **§1 文档清单**在四件套和本索引之外，再加一行 `workflow-context.md`，注明「续跑入口，不是四件套」。

6b. **步骤 6b：写 workflow-context.md**
   - **写入**：同一需求目录 `workflow-context.md`。
   - 按 [delivery-workflow](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/workspace/agents/skills/delivery-workflow/SKILL.md) §3.0 的模板。创建时七段状态都写「未开始」，下一步写「写 requirement.md 的背景、场景、功能、交互和验收」，上下文文件列出本目录已创建的 requirement.md、tech-design.md、progress.md、test-cases.md 和本索引。
   - 之后每推进一段，由 delivery-workflow 用 Delivery CLI 的结果覆盖更新。新会话从这份文件续跑，不从聊天记录恢复阶段。

7. **步骤 7：输出创建结果摘要 + 知识库同步清单**
   - 摘要格式（Markdown）：
     ```
     ✅ RD{newNNN}「{中文名称}」文档骨架创建成功。
     📁 目录：doc/rd/{category}/RD{newNNN}-{kebab}/
     📄 五份文件已创建（四件套 + 索引）：
        1. requirement.md（背景/场景/功能/交互；§4.2 + §7 或待补充）
        2. tech-design.md（架构/方案/功能拆解/接口协议；§2 每 F 一行）
        3. progress.md（任务拆分 + 勾选跟踪）
        4. test-cases.md（场景/步骤/预期/完成情况）
        5. rd-RD{newNNN}-{kebab}-index.md（本 RD 索引）
        6. workflow-context.md（当前进展和上下文文件，后续从这里续跑）
     ▶️ 下一步建议：
        1. 核对需求四要素与 §7；核对 Tech §2 / 接口与 progress、test-cases 与 F 一一对应；
        2. 评审通过后再写代码；
        3. **代码完成后再**勾 progress，并填写 test-cases 完成情况（见 §0.7 / §3.5）。
     ```
   - 知识库同步清单（严格按 knowledge-aware 格式，**待用户确认后执行**）：
     ```
     ⚠️ 知识库同步清单（待确认后执行写入）：
     1. doc/rd/rd-index.md
        - 追加一行含：[索引] / [PRD] / [Tech] / [进度] / [测试Case]
        - （如有汇总统计）「累计 RD 数量」字段 +1
     请确认是否执行以上同步写入；或需要补充/删除的条目？
     ```
   - 输出完 → 停下等用户确认，不要自动写入 rd-index。

### 3.2 分支 A：用户说「这是小需求，不需要 Tech Design」

- **If 用户原话含「小需求」「纯前端样式」「< 1 人日」且明确说「跳过 Tech Design」**：
  1. 追问 1 句：「请确认 Tech Design 豁免条件：① ≤ 1 人日 ② 不涉及 DB 结构/新 API 变更 ③ 纯前端样式调整或纯文案修改。技术负责人（需写出姓名）是否已确认？」
  2. 用户回复「是，{XXX} 已确认」→ 创建 tech-design.md 时，内容只写一行：
     ```
     > 本 RD 已按「小需求豁免流程」豁免 Tech Design 全量章节。
     > 豁免条件：① ≤ 1 人日 ② 不涉及 DB/API 新增 ③ 纯前端样式/文案。
     > 技术负责人确认：{XXX}（{Today}）
     > 对应 PRD：（写在目标 RD 目录内）
     ```
  3. 其余主流程不变（**progress / test-cases 仍必须创建**）；同步清单备注「Tech Design 豁免」。
- **Else If 用户没得到技术负责人确认**：提示「请先拿到技术负责人书面确认后再走豁免，否则默认仍需创建 Tech Design」→ 回退主流程 3.1。

### 3.3 分支 B：用户只说「给 RD00X 写 Tech Design」但 PRD 已存在

- **先检查**：Read `doc/rd/<分类>/RD00X-*/requirement.md` 是否存在；
  - **不存在**：提示「先建 PRD 再写 Tech Design，请 Invoke 本 Skill 创建完整 RD」→ 停；
  - **存在但 PRD §4.2 没有 F、或 §7 没有 AC**：先补功能拆解和验收标准，再写 Tech Design。用户仍要求先出技术文档时，按步骤 4 写齐 RD005 章节，§2 / §11 标「待补充」，progress / test-cases 保持骨架。
  - **§4.2 与 §7 已有内容**：按步骤 4、5、5b 把每个 F 写入 §2、progress 分组与 test-cases。index 已存在则补链接（含 test-cases.md），不覆盖正文。

### 3.4 分支 C：用户主动指定了已存在的 RD 编号

- **现象**：分配编号时发现 `RD{newNNN}-*/` 目录已存在（或用户指定的编号冲突）；
- 处理：
  1. 输出警告：「RD{指定编号} 已存在，现有目录是 `doc/rd/<分类>/RD{指定编号}-{原名}/`，你要的是：① 在已有 RD 上修改（走 knowledge-aware Edit 即可，不需要本 Skill），② 强制新建重名目录（覆盖有风险），还是③ 换一个新编号？」
  2. **默认不覆盖**：除非用户明确选 ② 并二次确认「我确认要覆盖，后果自负」，否则拒绝写入，提示用户重新 Invoke 时换编号。

### 3.5 进度文档更新（**仅在代码完成之后**）

触发：某条小需求的**代码已落地**（或用户明确只要刷新/查看进度）。  
**不触发**：只改了 requirement / tech-design、代码还没写——此时不要把新功能勾成 `[x]`；新增功能的文档阶段走 §3.6，progress 留到代码后再动。

样板：`doc/rd/baby-journal/RD002-baby-growth-journal/progress.md`。

1. 定位 `doc/rd/RD<NNN>-*/progress.md`。不存在则按步骤 5 补建，并在 index 补上链接。若仍是「已完成 / 进行中」散文，或只有文档骨架但 PRD §4.2 已有 F，先改成按 F 分组再勾选。
2. 跟进规则（每个拆解功能都要有进度）：
   - 打开 requirement.md §4.2。每一个 F 在 progress 里恰好一组，标题如 `## 2. 宝宝档案 F01（4/4）`。若文档里已有 F 而 progress 还没有分组，在本步补上（条目初始可为 `[ ]`，仅对已落地代码的条目标 `[x]`）。
   - 组内条目来自该 F 的验收拆解：§7 里指向它的 AC，加上技术文档 §11 或 §5 里可单独交付的表 / 接口 / 页面。一条一事，编号稳定（A1、B1…）。禁止一组里只写「F01 完成」概括句。
   - **只有仓库里已落地的代码**才标 `[x]`，并在「已完成明细」写路径。计划写了或文档写了但没代码的，保持 `[ ]`。
   - 重算每一组的 `(已完成/本组总数)` 和文首总览（合计、已完成、未完成、完成率），刷新统计日。总览按勾选项计，不按 F 的个数计。
3. 进度文档不改写 PRD 范围，也不把技术方案抄进去。范围变化走 §3.6 改 requirement / tech-design；progress 只反映实现结果。
4. 本回合若已写完代码却未按本节约 progress，或把未落地的条目标成 `[x]`，视为本 Skill 未完成。
5. **同一回合建议接着做 §3.5b**：对已自测的 Case 更新 `test-cases.md` 完成情况。

### 3.5b 测试 Case 完成情况更新（**自测 / 联测之后**）

触发：用户说更新测试 Case、或代码自测已跑完。

1. 定位 `test-cases.md`；不存在则按步骤 5b / `test-cases-template.md` 补建，并在 index 补链接。
2. 每个本版 F 至少一条 TC；每条必须有场景、操作步骤、预期结果。
3. 已执行且通过的标 `[x]`，写实际结果与测试人/日期；失败保持 `[ ]` 并写清失败现象。
4. 重算文首合计 / 已通过 / 通过率与统计日。
5. 禁止未执行就把 Case 标成通过；禁止用「全部自测通过」一句代替逐条勾选。

### 3.6 已有 RD 新增功能（强制顺序）

触发：用户说「给 RD00X 加…」「新增功能」「补 F」「实现某某」且目标是已有 `doc/rd/RD*-*/`。

顺序（少一步都不算做完）：

1. **更新需求文档** `requirement.md`  
   - 需要时补背景/场景；§4.2 增改 F；§5 补交互；§7 为该 F 至少补一条 AC；变更记录加一行。  
2. **更新技术文档** `tech-design.md`  
   - §2 补映射；需要时补架构/方案/接口协议；§11 补任务；变更记录加一行。  
3. **更新测试 Case** `test-cases.md`  
   - 为新/改 F 补 TC 骨架（场景/步骤/预期），完成情况先 `[ ]`。  
4. **停一下核对**：PRD 的 F 在 Tech §2、progress 分组、test-cases 都有对应。用户只要文档时，写完 1～3 就停，**不要写代码、不要勾完成**。  
5. **写代码**：仅当 1～3 已完成。实现范围不得超出刚更新的文档。  
6. **最后更新 progress（§3.5）与 test-cases 完成情况（§3.5b）**。

禁止：

- 先写代码再补 requirement / tech-design / test-cases；  
- 文档没改就开始实现新功能；  
- 代码未完成就把 progress 标成完成，或未测就把 Case 标通过；  
- 只更新 progress、不改需求与技术文档（新增功能场景）。

---

## 4. 常见失败 → 处理映射

| 现象 / 错误信息原文 | 可能原因（Top 3） | 处理方式（操作级） |
|-------------------|------------------|------------------|
| `mkdir: cannot create directory 'doc/rd/<分类>/RD006-xxx': File exists` | 编号撞了 / 目录已存在 | 走 §3.4 分支 C，让用户三选一 |
| `Write 失败：permission denied` 或文件只读 | 用户手动改了 doc 权限 / git 状态锁定 | `RunCommand chmod -R u+w doc/rd/` 后重试；若仍是 lock → 让用户手动解锁 `chmod` 或清理 `.git/index.lock` |
| 「步骤 2.3 要向用户确认 3 参数」时用户回复含糊不清（只说「随便填」） | 用户没准备好 / 想让 Agent 代填 | 若用户说「随便填」→ **不**允许留白，使用占位符（提出人 = `待定`、产品 Owner = `待定`、技术 Lead = `待定`），并在输出摘要结尾加红字「⚠️ §1 有 {N} 项字段是占位符待定状态，请务必在评审前手动修改」 |
| 步骤 1 正则提取编号失败（rd-index 和实际目录对不上） | 有人手动把目录改名了但没更新 rd-index | 以 `ls doc/rd/` **实际目录**为准提取编号，rd-index 仅作参考；同步清单末尾加一条建议「建议后续补一次 rd-index.md 与实际目录的对齐检查」 |
| 步骤 3 复制模板时模板文件为空（0 字节） | requirement-template.md 或 rd-template.md 被误清空 | 立刻停下，不要输出空文档；先问用户「doc/template/requirement-template.md 为空，是否需要重新生成一份 PRD 模板？是→ Invoke knowledge-builder 按 12 章节速览卡生成，或用户提供内容；否→ 用户确认要继续用空文档才继续」 |
| 用户要「加功能」却直接改代码 / 先勾 progress | 未走 §0.7 / §3.6 | 立刻停代码与 progress 勾选；先补 requirement §4.2/§7 与 tech-design §2/§11，再实现，最后才 §3.5 |
| 文档刚加完 F 就把 progress 全标 `[x]` | 把「写进文档」当成「做完」 | 撤销错误勾选；代码落地前只能是 `[ ]` 或尚未建组 |

---

## 5. 代码 / 文档 / 关联资源位置

| 类型 | 说明 | 链接 |
|------|------|------|
| 📘 PRD 产品需求模板（源模板） | 主流程步骤 3 复制源 | [requirement-template.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/template/requirement-template.md) |
| 📘 Tech Design 技术设计模板（源模板） | 主流程步骤 4 复制源 | [rd-template.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/template/rd-template.md) |
| 📘 测试 Case 模板 | 主流程步骤 5b 复制源 | [test-cases-template.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/template/test-cases-template.md) |
| 📘 模板索引（四件套定位说明） | 用于回答「各模板区别是什么」 | [template-index.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/template/template-index.md) |
| 📘 RD 总索引（同步清单的目标文件） | 步骤 7 同步清单写入目标 | [rd-index.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/rd/rd-index.md) |
| 📘 目录结构规范 §7 / §7.1 | 检查 RD 四件套硬约束 | [spec-directory-structure.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/workspace/doc/knowledge/main/spec-directory-structure.md) |
| 📚 参考真实 RD001 小需求 | 1 周以内小需求写法参考 | [RD001 requirement.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/rd/data-display/RD001-material-display/requirement.md) |
| 📚 参考真实 RD003 中等需求 | MVP/P1 分层写法参考 | [RD003 requirement.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/rd/baby-journal/RD001-cotton-candy-home/requirement.md) |
| 📚 格式样板 RD005 需求 | 后续 requirement.md 照此写，必须有 §4.2 功能拆解与 §7 验收标准 | [RD005 requirement.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/rd/baby-journal/RD002-baby-growth-journal/requirement.md) |
| 📚 格式样板 RD005 技术设计 | 后续 tech-design.md 照此写，§2 每 F 一行，§11 任务拆解 | [RD005 tech-design.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/rd/baby-journal/RD002-baby-growth-journal/tech-design.md) |
| 📚 格式样板 RD005 进度 | 后续 progress.md 照此写，按每个 F 分组勾选 | [RD005 progress.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/rd/baby-journal/RD002-baby-growth-journal/progress.md) |
| 📚 测试 Case 模板 | 后续 test-cases.md 照此写 | [test-cases-template.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/template/test-cases-template.md) |
| 🛠️ 关联 Skill：knowledge-aware | 创建前必 Invoke 读知识库 | [knowledge-aware/SKILL.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/workspace/agents/skills/knowledge-aware/SKILL.md) |
| 🛠️ 关联 Skill：knowledge-builder | 如需额外生成 domain 目录（overview-<项目名> + index-domain-...）时 | [knowledge-builder/SKILL.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/workspace/agents/skills/knowledge-builder/SKILL.md) |

---

## 6. 最小完整示例（E2E 金标准）

### 输入：用户原话
```
帮我开一个新的 RD，就叫「宝宝成长日记」，核心是给棉花糖 App 加一个 0~5 岁的宝宝生长曲线和身高体重记录功能。
提出人是产品经理张三，产品 Owner 李四，技术 Lead 是王五。
```

### 期望 Agent 的输出（格式 & 内容）
1. **先 Invoke knowledge-aware 读 doc-index → rd-index → template-index → spec-directory-structure**（前置检查 §2.1）；
2. **执行主流程 3.1：**
   - 递归扫描 doc/rd/<分类>/RD*，发现当前最大是 RD005 → newNNN = 006；
   - 中文名「宝宝成长日记」→ kebab = `baby-growth-journal` → 目录 `doc/rd/baby-journal/RD006-baby-growth-journal/`；
   - 按 RD005 写 requirement.md：背景/场景/功能/交互 + §4.2 / §7；
   - 按 RD005 写 tech-design.md：架构/方案/§2 映射/接口协议/§11 任务；
   - 写 `progress.md`：每个 F 一组 `[ ]`；写 `test-cases.md`：每个 F 至少一条 TC（场景/步骤/预期，完成情况 `[ ]`）；
   - 生成 index（含 PRD / Tech / 进度 / 测试 Case / index）；
3. **输出创建摘要 + 知识库同步清单**（含 rd-index 追加一行 RD006），**停下等待用户确认同步**。

### 不期望的输出
- 直接去改了 rd-index.md 没等用户确认（违反 §0.5）；
- 缺四件套任一文件，或需求缺背景/场景/功能/交互，或技术缺架构/方案/拆解/接口，或测试 Case 缺场景/步骤/预期（违反 §0.6 / §0.8）；
- 编造用户没提到的功能填进 §4.2（违反 §3.1 步骤 3）；
- Tech Design §2 出现 PRD 里没有的 F，或漏了已有 F（违反 §0.2 / §0.6）；
- 目录写成 `RD6-宝宝成长日记`（编号缺 0、用中文，违反 §0.4）；
- progress / test-cases 只有散文或「自测通过」，或代码已做完却不更新（违反 §0.6 / §3.5 / §3.5b）；
- 给已有 RD 加功能时先写代码或先勾完成，需求/技术/测试 Case 还没改（违反 §0.7 / §3.6）。

---

## 7. L2 评估集（10 TP + 10 TN）

### ✅ TP：应当触发本 Skill（正样本 10 条）
1. 「帮我开一个新的 RD，做用户中心改版」
2. 「写 PRD，就是那个家庭邀请模块」
3. 「生成一个技术设计文档，对应已经写好的 RD004 requirement.md」
4. 「立项：好友排行榜功能，提出人赵六」
5. 「给我在 doc/rd/ 下建一个目录，放签到打卡功能的文档」
6. 「给 RD006 加一个 PayPal 正式结账功能」
7. 「RD005 再加一个地图逆地理，先改文档再实现」
8. 「更新一下 RD006 进度，结账那块代码已经合了」
9. 「给 RD006 补测试 Case，并更新测试完成情况」
10. 「开始做备份恢复功能的 PRD 和技术方案」

### ❌ TN：应当不触发本 Skill（负样本 10 条）
1. 「改一下 Navbar 上一个错别字」 → 应走 knowledge-aware → Edit（与 RD 功能无关）
2. 「生成一个 skill 叫 rd-workflow」 → 应走 skill-factory
3. 「创建 doc/knowledge/domain/baby-growth/」 → 应走 knowledge-builder
4. 「启动后端服务看日志，为什么 500 了」 → 应走 local-deployer
5. 「把我的设计稿放到飞书文档里」 → 应走 feishu-cli
6. 「review 一下这个 PR 有没有问题」 → 应走 project-code-review
7. 「这个接口报错 500，帮我 debug 一下」 → 应走全局 builtin TRAE-debugger
8. 「写一个 README 介绍本项目」 → 应走 knowledge-aware（写文档路径），不涉及 RD 双文档创建
9. 「只跑一下 go test，不要改文档」 → 应走测试/knowledge-aware，不主动改 RD
10. 「从需求做到上线，检查下一阶段」 → 应走 delivery-workflow（内部仍遵守本 Skill 的文档→代码→progress 顺序）
