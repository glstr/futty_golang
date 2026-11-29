# RD008 Skill 管理面板 - 产品需求文档（PRD）

> 文档类型：**产品需求文档 (PRD)** —— 本文件回答「做什么、给谁用、为什么做、什么时候算做完」。
> 配套技术设计：[tech-design.md](./tech-design.md)
> 关键词：**Skill 管理 · 展示 · 增删 · 评分 · 优化 · validate_skill**
> 状态标签：`草稿`

---

## 1. 需求卡片（TL;DR）

| 字段 | 内容 |
|------|------|
| RD 编号 | RD008 |
| 需求名称 | Skill 管理面板 |
| 一句话描述 | 在站内提供项目 Skill 的可视化管理：列表展示、添加、删除，以及对 Skill 做合规评分与优化建议 |
| 提出人 / 产品 | 待定 |
| 产品负责人 | 待定 |
| 创建日期 | 2026-09-26 |
| 版本号 | v0.2（草稿） |
| 目标用户 | 本项目研发 / Agent Skill 维护者（需登录） |
| 优先级 | P1 |
| 预计上线 MVP | 待评审后排期 |
| 预计上线正式 | MVP 验收通过后即正式 |
| 当前状态 | `草稿` |
| **核心价值主张** | 不用翻目录、不用记脚本参数，在面板里一眼看到项目有哪些 Skill、质量几分、怎么改才能达标 |

⚠️ 提出人、产品负责人、技术负责人仍是「待定」，评审前需要补上姓名。

---

## 2. 背景与目标（WHY）

### 2.1 需求背景

| # | 痛点 / 机会 | 现状 | 不做的后果 |
|---|-----------|------|-----------|
| 1 | Skill 分散在文件系统，难一眼看全 | Skill 源在 `doc/.agent/skills/`，靠读 `agent-skills-index.md` 或列目录 | 新成员不知道有哪些能力；重复建同名 Skill |
| 2 | 新增/删除靠命令行与手工改索引 | 走 `skill-factory` 对话流程或手工 mkdir + 改索引 | 漏更新索引、目录与 soft link 不一致、删了残留 |
| 3 | 质量靠记规范 + 跑脚本，反馈不直观 | 规范在 `skill-build-and-validate.md`，脚本是 `./scripts/validate_skill.sh` | 低质量 Skill 进库；description 写坏导致永远不触发 |
| 4 | 优化建议散落在规范文档里，对号入座成本高 | 失败项要对照规范 §5 再改正文 | 改完仍 FAIL，反复对话轮次多 |

### 2.2 业务目标

| 维度 | 目标 | 衡量方式 |
|------|------|---------|
| **可发现** | 登录用户 10 秒内看到全部项目 Skill 名称、一句话描述、最近评分等级 | AC-MVP-01 |
| **可增删** | 能按规范新增骨架 Skill，并能安全删除（含索引同步） | AC-MVP-02～04 |
| **可评分** | 一键跑 L0+L1 验证，面板展示分项结果与综合等级（A+/A/A-/B/C/D） | AC-MVP-05 |
| **可优化** | 对 FAIL/WARN 项给出可执行的优化建议（改哪一段、改成什么形态） | AC-MVP-06 |
| **不破坏源** | 所有写操作只落在 `doc/.agent/skills/`，禁止写 `.trae/skills/` 真实文件 | AC-MVP-07 |

### 2.3 范围边界

| 范围内（IN SCOPE） | 范围外（OUT OF SCOPE） |
|------------------|------------------------|
| ✅ 项目 Skill 列表展示（读自 `doc/.agent/skills/`） | ❌ 全局 / 用户级 Cursor builtin Skill 的管理 |
| ✅ 添加 Skill：表单引导生成 `SKILL.md` 骨架 + 更新 `agent-skills-index.md` | ❌ 在面板里完整替代 Agent 对话式 `skill-factory` 多轮细化正文（MVP 只生成可校验骨架） |
| ✅ 删除 Skill：二次确认后删目录 + 更新索引 | ❌ 回收站 / 版本历史回滚 |
| ✅ 评分：调用既有 `validate_skill.sh` 的 L0/L1 结果结构化展示 | ❌ 自动替真人 Agent 跑真实对话打分（仍靠维护者勾选实际命中） |
| ✅ 优化建议：基于 FAIL/WARN 映射到规范条目的改写提示 | ❌ 对任意 FAIL 项无脑强制改写（仅支持可安全修补的 check_id） |
| ✅ 一键应用优化建议（可安全项：补 When / 触发表 / 前置检查 / 流程 / file 链接 / 删 README） | ❌ 自动 git commit |
| ✅ L2 评估集：维护 ≥10 TP + ≥10 TN，人工勾选「会触发」，算命中率与发布门槛 | ❌ 接入外部 LLM API 自动判定命中 |
| ✅ 入口挂在站内（Navbar 或 Profile 工具区），需登录 | ❌ 对匿名访客开放写接口 |
| ✅ 与现有 soft link `.trae/skills → doc/.agent/skills` 兼容校验 | ❌ 改造 TRAE / Cursor 运行时本身 |

本版约定（评审时可改，改了要同步技术文档）：

1. Skill 唯一真相源是文件系统 `doc/.agent/skills/<name>/SKILL.md`，不以 MySQL 为主存储。
2. 评分算法与等级口径对齐 `doc/knowledge/base/skill-build-and-validate.md` §5，不另起一套规则。
3. 新增 Skill 的命名必须 kebab-case，且与现有清单及全局 builtin 不重名。
4. 删除为物理删除目录（不可恢复），必须二次确认并展示将删除的路径。

---

## 3. 用户 & 场景

### 3.1 目标用户

| 角色 | 典型画像 | 这个 RD 满足的诉求 |
|------|---------|-------------------|
| **Skill 维护者** | 本项目开发者，熟悉 doc 知识库，偶尔写 Skill | 列表扫一眼质量；低分 Skill 知道怎么改 |
| **新加入研发** | 刚接触项目 Agent 体系 | 不用翻文档就知道项目有哪些 Skill、干什么用 |

### 3.2 使用场景

#### 场景 1：扫一眼项目 Skill 健康度

- 触发：要开新需求前，想确认有没有现成 Skill 可复用。
- 期望：打开管理面板 → 列表展示名称、描述摘要、最近综合等级、L0/L1 分数。
- 最低要求：列表在 2 秒内出齐；无 Skill 时有空态引导「去添加」。

#### 场景 2：新增一个 Skill 骨架

- 触发：要做一个「导出报表」Skill。
- 期望：点「添加」→ 填 name / 一句话 What / When 触发短语 → 保存后目录与索引出现；可立刻点「评分」。
- 最低要求：name 非法或重名时拦截并中文提示；禁止写成 camelCase。

#### 场景 3：删除废弃 Skill

- 触发：实验 Skill 不再使用。
- 期望：点删除 → 确认弹窗写明路径与索引行会被移除 → 确认后列表消失。
- 最低要求：不能删 `agent-skills-index.md` 本身；不能通过 `../` 跳出 skills 根目录。

#### 场景 4：评分并按建议优化

- 触发：某 Skill description 缺 When，L0 FAIL。
- 期望：点「评分」→ 看到 FAIL 项 → 「优化建议」指出应补 `Invoke when …` → 复制或跳到详情改正文（MVP 人工改文件或在详情只读+外链；P1 可内嵌编辑）。
- 最低要求：建议必须对应具体校验项 ID（如 L0-7 description 双要素）。

---

## 4. 用户故事 & 功能列表

### 4.1 用户故事

#### MVP（P0）

| 编号 | 用户故事 | 对应功能 |
|-----|---------|---------|
| US-MVP-01 | 作为 **维护者**，我希望 **在站内打开 Skill 管理面板**，以便 **集中管理项目 Skill** | F01 |
| US-MVP-02 | 作为 **维护者**，我希望 **看到全部项目 Skill 的列表与摘要**，以便 **快速了解能力清单与质量** | F02 |
| US-MVP-03 | 作为 **维护者**，我希望 **查看单个 Skill 详情（正文预览 + 最近评分）**，以便 **判断要不要改** | F03 |
| US-MVP-04 | 作为 **维护者**，我希望 **按规范添加 Skill 骨架并自动更新索引**，以便 **少手工操作** | F04 |
| US-MVP-05 | 作为 **维护者**，我希望 **删除 Skill 并同步索引**，以便 **清理废弃能力** | F05 |
| US-MVP-06 | 作为 **维护者**，我希望 **一键对单个或全部 Skill 评分**，以便 **对齐 L0/L1 规范** | F06 |
| US-MVP-07 | 作为 **维护者**，我希望 **看到针对 FAIL/WARN 的优化建议**，以便 **知道改哪、怎么改** | F07 |

#### 本迭代已纳入（原 P1 → 现交付）

| 编号 | 用户故事 | 对应功能 |
|-----|---------|---------|
| US-OPT-01 | 作为 **维护者**，我希望 **一键应用某条优化建议到 SKILL.md**，以便 **减少手改并立刻重评** | F10 |
| US-EVAL-01 | 作为 **维护者**，我希望 **维护 TP/TN 评估集并勾选 L2 结果**，以便 **完成发布前命中率评估** | F09 |

#### P1（仍待）

| 编号 | 用户故事 | 对应功能 |
|-----|---------|---------|
| US-P1-01 | 作为 **维护者**，我希望 **在面板内自由编辑整份 SKILL.md 并保存**，以便 **不用切编辑器** | F08 |

### 4.2 功能列表（Feature List）

| F 编号 | 功能名称 | 优先级 | 对应用户故事 | 一句话说明 |
|--------|---------|--------|------------|-----------|
| F01 | 管理面板入口 | P0 | US-MVP-01 | Navbar 或 Profile 工具区增加「Skill 管理」入口，路由 `/skills`，需登录 |
| F02 | Skill 列表 | P0 | US-MVP-02 | 展示 name、description 摘要、目录是否完整、最近等级、最近评分时间；支持按名称搜索 |
| F03 | Skill 详情 | P0 | US-MVP-03 | 只读预览 `SKILL.md`（Markdown 渲染）；展示最近一次 L0/L1 分项 |
| F04 | 添加 Skill | P0 | US-MVP-04 | 表单：name、中文标题、description（What+When）、可选初始章节勾选；写目录+骨架+更新索引 |
| F05 | 删除 Skill | P0 | US-MVP-05 | 二次确认后删除目录；从 `agent-skills-index.md` 移除对应行/树节点 |
| F06 | Skill 评分 | P0 | US-MVP-06 | 单 Skill / 全部；跑 `validate_skill.sh`；结构化返回 PASS/FAIL/WARN；综合等级 |
| F07 | 优化建议 | P0 | US-MVP-07 | 将 FAIL/WARN 映射为建议卡片（问题、规范依据、推荐改法示例） |
| F08 | 在线编辑保存 | P1 | US-P1-01 | 详情页可自由编辑整份 SKILL.md，保存前做基础 frontmatter 校验 |
| F09 | L2 评估集 | P0（本迭代） | US-EVAL-01 | 每 Skill 维护 TP/TN；人工勾选「会触发」；算 TP/TN/综合命中率；≥80% 标可发布 |
| F10 | 应用优化建议 | P0（本迭代） | US-OPT-01 | 对 L0-6/7/9、L1-1~4 等可安全项一键写入 SKILL.md 并提示重评 |

---

## 5. 功能详细说明

### 5.1 F02 列表字段

| 字段 | 来源 | 说明 |
|------|------|------|
| name | 目录名 | kebab-case |
| title | SKILL.md 一级标题或索引表 | 可空则回退 name |
| description | frontmatter | 超长截断，hover 全文 |
| grade | 最近一次评分 | A+ / A / A- / B / C / D / `-`（未评） |
| l0_score | 最近评分 | 如 `12/12` |
| l1_score | 最近评分 | 如 `7/8` |
| has_skill_md | 文件系统 | 缺文件标红 |
| updated_at | 目录 mtime 或评分时间 | ISO 本地展示 |

列表排序默认：综合等级升序（差的在前）+ name 升序。可切换为 name 字典序。

### 5.2 F04 添加规则

1. `name`：1~64，仅 `[a-z0-9-]`，无首尾 `-`、无 `--`、无下划线。
2. 与 `doc/.agent/skills/` 已有目录重名 → 409。
3. 与索引中已登记名重名 → 409。
4. description 必须能匹配 When 触发词之一：`Invoke when` / `Use when` / `Triggers on` / `何时` / `场景`（与校验脚本一致）；否则前端警告仍可强制提交，但评分会 FAIL（产品默认：**阻止提交**，除非勾选「我知道会 FAIL，仍创建骨架」）。
5. 骨架正文按 `doc/template/skill-template.md` 填入 name/description/标题。
6. 成功后必须更新 `agent-skills-index.md` 的目录树 + 详细清单表。

### 5.3 F05 删除规则

1. 禁止删除名称为空或含 `/`、`..` 的输入。
2. 确认文案必须包含绝对相对路径：`doc/.agent/skills/<name>/`。
3. 删除后索引中对应条目消失；若索引解析失败，接口返回错误且**不删目录**（先保证可恢复一致性；实现上采用「先改索引草稿校验 → 再删目录 → 写回索引」或等价事务策略，见 Tech Design）。

### 5.4 F06 评分与等级

对齐 `skill-build-and-validate.md`：

| 综合等级 | 规则（MVP） |
|---------|------------|
| A+ | L0 全过且 L1 ≥ 7/8 |
| A | L0 全过且 L1 ≥ 6/8 |
| A- | L0 全过且 L1 ≥ 5/8 |
| B | L0 全过但 L1 < 5 |
| C | L0 有 FAIL 但 ≤ 2 项 |
| D | L0 FAIL > 2 或无法解析 |

「全部评分」串行或有限并发（≤ 2），面板展示进度。

### 5.5 F07 优化建议映射（MVP 最小集）

| 校验项 | 建议要点 |
|--------|---------|
| description 缺 When | 在 description 末尾补 `Invoke when user asks for …` |
| description 含 `<>` | 去掉 XML 尖括号，改用中文括号或引号 |
| 正文无触发表格 | 增加「作用与触发时机」表格模板 |
| 正文无前置检查 | 增加「前置检查清单」至少 1 条 |
| 正文无编号流程 | 增加「执行流程」≥ 2 步 |
| 无 file:/// 链接 | 补一条关联代码或知识库绝对路径链接 |
| 超过 500 行 | 建议拆 `references/` / `scripts/` |
| 存在 README.md | 建议删除或迁到 references |

每条建议卡片含：`check_id`、`severity`、`suggestion`、`example`、`doc_anchor`（指向规范章节名）。

### 5.6 F10 一键应用（本迭代）

| check_id | 自动改动 |
|----------|---------|
| L0-7 | description 末尾补 `Invoke when user asks for …` |
| L0-6 | 将 `<>` 替换为中文括号 |
| L0-9 | 删除目录下 README.md / CHANGELOG.md |
| L1-1 | 追加「作用与触发时机」表 |
| L1-2 | 追加前置检查清单 |
| L1-3 | 追加编号执行流程 |
| L1-4 | 追加 file:/// 硬链接 |

应用前二次确认；成功后自动重新评分。已满足项再次应用返回中文提示「跳过」。

### 5.7 F09 L2 评测（本迭代）

1. 数据旁路文件：`doc/.agent/skills/<name>/.eval.json`（gitignore）。
2. 字段：`tp[]` / `tn[]`，每项 `{ query, actual_hit }`；`actual_hit`：true=会 Invoke，false=不会，null=未勾选。
3. 正确性：TP 正确 ⟺ `actual_hit==true`；TN 正确 ⟺ `actual_hit==false`。
4. `ready`：TP≥10 且 TN≥10；`publish_ready`：ready 且两边各至少勾选 10 条且综合命中率 ≥ 0.8。
5. 面板提供「生成 10+10 样例」骨架，维护者改成真实用户原话后再勾选。

---

## 6. 非功能要求

| 维度 | 标准 |
|------|------|
| 性能 | 列表 ≤ 20 个 Skill 时首屏 ≤ 2s；单次评分（脚本）超时上限 30s，超时有明确错误 |
| 安全 | 写接口必须登录；路径规范化防穿越；不在响应中回显服务器绝对家目录以外的无关路径（可回显项目相对路径） |
| 兼容 | 不破坏现有 soft link；不要求用户改 TRAE 配置 |
| 可运维 | 评分依赖 bash 脚本；脚本不存在时接口返回可理解错误，不 500 空栈 |
| 文案 | 错误信息简体中文，可直接 toast |

---

## 7. 验收清单（AC）

### 7.1 MVP AC

| 编号 | 步骤 | 预期 |
|------|------|------|
| AC-MVP-01 | 登录后从入口进入 `/skills` | 看到当前全部项目 Skill 列表，字段含 name、描述摘要、等级 |
| AC-MVP-02 | 添加合法新 Skill（未重名） | `doc/.agent/skills/<name>/SKILL.md` 出现；索引表多一行；列表可见 |
| AC-MVP-03 | 添加非法 name（如 `My_Skill`） | 保存失败，中文提示命名规则，磁盘无新目录 |
| AC-MVP-04 | 删除某测试 Skill 并确认 | 目录消失；索引无该行；列表刷新后不存在 |
| AC-MVP-05 | 对 `local-deployer` 点评分 | 返回 L0/L1 分项与综合等级；与命令行跑脚本结论一致（允许展示格式不同） |
| AC-MVP-06 | 对故意缺 When 的测试 Skill 评分 | 出现对应 FAIL；优化建议区有「补 Invoke when」类卡片 |
| AC-MVP-07 | 检查写操作目标 | 仅 `doc/.agent/skills/` 有变更；`.trae/skills` 仍为软链且无额外实体文件 |
| AC-MVP-08 | 未登录访问写接口 | 401；未登录访问面板写按钮不可用或跳转登录 |
| AC-OPT-01 | 对缺 When 的 Skill 评分后点「应用建议」L0-7 | description 出现 Invoke when；重评后该 FAIL 消失或降级 |
| AC-EVAL-01 | 打开评测 → 生成 10+10 → 勾选并保存 | `.eval.json` 落盘；列表可见 L2 综合率；勾满且 ≥80% 显示可发布 |

### 7.2 全局回归

| 编号 | 检查 |
|------|------|
| AC-REG-01 | 现有 Skill 仍可通过 `.trae/skills/<name>/SKILL.md` 读取 |
| AC-REG-02 | `./scripts/validate_skill.sh all` 在面板操作前后对未改 Skill 结果不变 |
| AC-REG-03 | Navbar 其他入口与棉花糖相关页面无白屏 |

---

## 8. 里程碑

| 阶段 | 交付 | 预估 |
|------|------|------|
| M1 | PRD + Tech Design 评审通过 | 本文档 |
| M2 | 后端 list/detail/create/delete/validate API + 前端列表/详情/增删 | 约 4 人日 |
| M3 | 评分结构化 + 优化建议卡片 + AC 全过 | 约 2 人日 |
| M4 | 应用建议 + L2 评估集面板（本迭代） | 约 2 人日 |
| M5（P1） | 在线整篇编辑保存 | 另开迭代 |

---

## 9. 产品风险与依赖

| 风险 | 影响 | 应对 |
|------|------|------|
| 索引 Markdown 结构不统一导致解析失败 | 增删后索引损坏 | Tech：保守解析 + 写回前校验；失败则整单回滚 |
| `validate_skill.sh` 输出格式变更 | 面板解析失败 | 约定稳定「机器可读」附加输出（见 Tech Design JSON 模式） |
| 误删重要 Skill | 能力丢失 | 强确认文案；后续 P2 可加 git 提示「请自行 commit」 |
| 与对话式 `skill-factory` 职责重叠 | 用户困惑 | 面板定位「可视化 CRUD + 评分」；复杂正文仍推荐 Agent + skill-factory |

依赖：

- 已有规范：`doc/knowledge/base/skill-build-and-validate.md`
- 已有脚本：`scripts/validate_skill.sh`
- 已有工厂流程：`doc/.agent/skills/skill-factory/SKILL.md`
- 已有模板：`doc/template/skill-template.md`

---

## 10. 发布与运营

- 灰度：仅登录用户可见入口；可先用 feature flag 或仅本地开启。
- 埋点（可选）：打开面板、添加成功、删除成功、评分次数。
- FAQ：
  - Q：会改我电脑上的 Cursor 全局 Skill 吗？A：不会，只管本仓库 `doc/.agent/skills/`。
  - Q：评分等于线上 Agent 真会触发吗？A：MVP 只覆盖 L0/L1；L2 命中率在 P1。

---

## 11. 差异化（可选）

相对纯文档 + 命令行：本面板把「清单 + 校验 + 建议」收成一个工作台，降低 Skill 治理成本。相对 IDE 内 Skill UI：本面板与本项目索引、校验脚本、软链约定强绑定，属于项目内治理工具。

---

## 12. 链接索引 + 变更记录

| 类型 | 链接 |
|------|------|
| Tech Design | [tech-design.md](./tech-design.md) |
| 本索引 | [rd-RD001-skill-management-panel-index.md](./rd-RD001-skill-management-panel-index.md) |
| Skill 规范 | [skill-build-and-validate.md](../../knowledge/base/skill-build-and-validate.md) |
| 校验脚本 | [validate_skill.sh](../../../scripts/validate_skill.sh) |
| Skill 索引 | [agent-skills-index.md](../../.agent/skills/agent-skills-index.md) |
| Skill 模板 | [skill-template.md](../../template/skill-template.md) |

| 日期 | 版本 | 修改人 | 变更说明 |
|------|------|--------|----------|
| 2026-09-26 | v0.1 | 待定 | 初始完整 PRD：展示 / 增删 / 评分 / 优化 |
| 2026-10-18 | v0.2 | Agent | 纳入 F10 一键应用优化建议 + F09 L2 评测集（勾选命中率） |
