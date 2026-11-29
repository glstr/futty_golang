---
name: "your-skill-name-here"
description: "Does X specific thing clearly. Invoke when user asks for Y specific scenario, Z type of files, or says these exact 3~5 trigger keywords."
---

# <Skill 中文名称（2~8 字）/ English Name>

> 【2~3 句 elevator pitch，必须同时回答 3 问】
> ① 这个 Skill 解决**谁**的**什么具体痛点**？
> ② 和全局 builtin Skill / 本项目其他 Skill 的**边界是什么**？（避免路由冲突）
> ③ 输出产物是什么？（一份文档 / 启动了服务 / 生成了 PDF / 执行了脚本……）
>
> ⚠️ 触发优先级：（若和全局 builtin 或本项目其他 Skill 边界相邻，必须写清楚）
> 例：本 Skill「skill-factory」与全局 builtin `skill-creator` 都可创建 Skill，**本项目内优先走 skill-factory**
> （因为它强制写入 doc/.agent/skills/ 并更新索引 + 验证链路已打通）

---

## 0. 核心原则 / 不可违背的硬约束（1~5 条，≤ 1 屏）

> 这里放的是「不管什么边界 case，必须遵守」的规则，Agent 会优先读这里并记住。
> 尽量写 1~5 条，写多了 Agent 记不住等于没写。

1. **必须先读知识库再改代码**：任何触及 <xxx> 的动作，先 Read 对应的知识库文档（knowledge-aware 规范）。
2. **禁止直接写 `.trae/skills/` 真实文件**：本项目 Skill 真实路径一律在 `doc/.agent/skills/<name>/`，靠软链接穿透。
3. **同步清单必须等用户明确确认后再写入 doc/**：输出清单后禁止偷偷执行写入。
4. （你的 Skill 独有硬约束，例如）「启动后端/前端一律通过 `scripts/start_all.sh start`，禁止手动 go run 或 npm run dev 散建进程。」

---

## 1. 作用与触发时机（必须用表格，Agent 才会快速扫到）

| 场景关键词 / 用户可能会说的原话 | 是否必须 Invoke | 备注 / 边界说明 |
|-------------------------------|----------------|----------------|
| 「关键词 1」「关键词 2」 | ✅ 是 | |
| 「关键词 3」具体场景描述 | ✅ 是 | |
| 「容易混淆的词」但不是本 Skill 范围 | ❌ 否 | 应走 <另一个 Skill 名>，例："改代码" 应该走 knowledge-aware，不走 skill-factory |
| 「完全无关」 | ❌ 否 | |

---

## 2. 前置检查清单（执行任何步骤前先做这 1~3 件，避免 80% 低级错误）

- [ ] 检查 <文件/目录/端口> 是否存在：`ls /path/to/file`
- [ ] 若需读知识库：读取 `doc/knowledge/domain/<对应领域>/overview.md` + `doc/knowledge/domain/<对应领域>/knowledge-domain-<对应领域>-index.md`
- [ ] 检查环境变量或依赖：例如 `which lark-cli` / `command -v node || echo "node 未安装"`

---

## 3. 执行流程（编号步骤，细化到 Agent 可以逐字照做的操作级）

### 3.1 主流程（用户 80% 情况下走的路径）

1. **步骤 1（动词开头）**：用 `<Read / RunCommand / Grep...> 工具` 做什么事情，输入什么，期望得到什么。
   - 若失败（例如文件不存在）→ 跳到 §3.2 分支 A 处理。
   - 若成功 → 继续。
2. **步骤 2**：执行什么，产生什么中间产物。
3. **步骤 3**：输出什么**具体格式**的结果（例如：表格 / markdown 知识库同步清单 / 一段 summary 后等待用户确认）。

### 3.2 分支 A：当 <条件 1 发生>

- 例：用户提供的路径不存在时，做什么；用户未授权时，做什么。

### 3.3 分支 B：当 <条件 2 发生>

- 例：用户要求强制覆盖时，先二次确认，再执行什么。

> ⚠️ 禁止出现「请选择下列 5 个选项」这种菜单。
> 写成 If / Then / Else 结构。例：
> - **If** 用户说 "all" → 执行 3.1 主流程；
> - **Else if** 用户说 "指定某个 skill" → 单 Skill 验证路径；
> - **Else** → 默认 3.1。

---

## 4. 常见失败 → 处理映射（可选但强烈推荐，省 50% 对话轮）

> Agent 遇到报错时先查表，不用再来问你。

| 现象 / 错误信息原文 | 可能原因（Top 3） | 处理方式（操作级） |
|-------------------|------------------|------------------|
| `bind: address already in use :8882` | 上一次 snow 进程没退出 | `lsof -ti :8882 \| xargs kill -9`，3 秒后重试 |
| `permission denied: ./scripts/xxx.sh` | 忘记 chmod +x | `chmod +x scripts/xxx.sh` 再执行 |
| 前端 Vite `Could not resolve "./xxx"` | 路径大小写不一致或文件被移动 | Grep 项目根全局搜 import + 对应路径修正 |
| （你这个 Skill 最常出现的 3~5 个错误） | | |

---

## 5. 代码 / 文档 / 关联资源位置（全部写 file:/// 绝对路径，可点击跳转）

> Agent 在执行时可以快速 Read 这些文件而不用问路径。

| 类型 | 说明 | 链接 |
|------|------|------|
| ⚙️ 执行脚本 | 本 Skill 依赖的核心脚本（如果有）| [your-script.sh](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/scripts/your-script.sh) |
| 📘 知识库总入口 | 本项目 doc 索引 | [doc-index.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/doc-index.md) |
| 📘 Skill 构建验证规范 | 写 Skill 之前的依据 & 验证通过标准 | [skill-build-and-validate.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/knowledge/base/skill-build-and-validate.md) |
| 🛠️ 自动化验证脚本 | 创建 Skill 后一键合规检查 | [validate_skill.sh](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/scripts/validate_skill.sh) |
| 📚 关联 domain 知识 | （可选：对应业务领域 overview）| [overview.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/knowledge/domain/<领域>/overview.md) |
| 🧾 关联 RD | （可选：对应需求文档）| [requirement.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/rd/<分类>/RD<xxx>/requirement.md) |
| 📁 references/ | （可选）深度参考文件链接 | `references/<your>.md` |
| 📁 templates/ | （可选）可复用模板链接 | `templates/<your>.md` |

---

## 6. 最小完整示例（E2E 金标准，强烈推荐写 1 个）

> 给 Agent 一个「端到端成功」的标准答案，处理模糊 case 时会模仿这个输出格式。

### 输入：用户原话
```
帮我创建一个 Skill，名字叫 material-importer，负责导入图片素材
```

### 期望 Agent 的输出（格式 & 内容）
1. 先调用 §2 的前置检查（读取 skill-build-and-validate.md + 查重索引）
2. 走 §3.1 主流程 1-2-3：
   - 确认 4 要素（skill-name / What / When / 语言）
   - 生成 frontmatter + 正文骨架，写入 `doc/.agent/skills/material-importer/SKILL.md`
   - 更新 agent-skills-index.md 树形 + 表格增加一行
3. 调用 `./scripts/validate_skill.sh material-importer`，输出评分卡
4. 最后输出知识库同步清单，等待用户确认

### 不期望的输出
- 直接在对话里给一份 markdown 让用户手工保存（Agent 要自己 Write 文件）
- 跳过验证、跳过查重（必须按 §0 硬约束）

---

## 7. L2 评估集模板（发布前跑的 10 TP + 10 TN 查询清单）

### ✅ TP：应当触发本 Skill（正样本 ≥ 10 条）
1. 把用户可能说的典型原话写在这里
2. ...
3. ...

### ❌ TN：应当不触发本 Skill（负样本 ≥ 10 条）
1. 写容易混淆的 query → 应当触发另一个 Skill
2. ...
3. ...

> 评估通过标准：TP 命中率 ≥ 80%（≥ 8/10 命中），TN 误触发率 ≤ 20%（≤ 2/10 错触发）。
> 命中率低时，**优先改 frontmatter 的 description**（加关键词 + 补 When），不要改 L2 正文（正文不参与发现层打分 = 改了白改）。

---
> 📌 使用说明：把本文件复制到 `doc/.agent/skills/<skill-name>/SKILL.md`，
> 把 3 处 `<占位符>`（name / description 首行 / 中文名称）替换为你的真实内容，
> 然后删去所有带 `> ` 开头的**提示注释行**（保持正文紧凑 ≤ 500 行）。
> 最后执行 `./scripts/validate_skill.sh <skill-name>` 确认评分 ≥ A- 即可发布。
