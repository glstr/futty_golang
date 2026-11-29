---
name: "illustrated-doc"
description: "生成准确简练的图文文档：有流程画流程图，有架构画架构图，有对象关系画关系图，有功能/数据对比画表，新名词附名词解释。Invoke when 生成/撰写/起草文档，或要求配流程图、架构图、对象关系图、对照表、名词解释。"
---

# 图文文档生成（illustrated-doc）

从需求或素材**生成/起草**准确简练的 Markdown 文档：内容类型强制映射到图或表，首次出现的新名词必须有名词解释。

> **边界**
> - 与 `visual-research-doc`：后者侧重调研/技术方案的**整理重写**、适量图、飞书附录与「图题不进目录」；本 Skill 侧重**通用文档生成**与「四类可视化 + 名词解释」硬规则。飞书重写调研/方案 → 优先 `visual-research-doc`；从零成文或明确要名词解释 → 本 Skill。
> - 与 `rd-workflow`：立项 PRD/Tech/progress 走 RD 工作流，不走本 Skill。
> - 与 `feishu-cli`：本 Skill 负责成文结构与图表；写入飞书时再 Invoke feishu-cli。
> - 不改业务代码；不替代 knowledge-builder 建目录骨架。

图类型与名词解释格式见 [visual-mapping.md](references/visual-mapping.md)。

---

## 0. 硬约束（不可违背）

1. **内容 → 呈现映射（有则必画/必表）**

| 内容类型 | 必须呈现 | 默认形式 |
|----------|----------|----------|
| 流程、步骤、门禁、分支决策 | **流程图** | Mermaid `flowchart` |
| 系统/模块边界、分层、依赖 | **架构图** | Mermaid `flowchart`（C4 风格框） |
| 对象/实体/表之间的关系 | **对象关系图** | Mermaid `erDiagram` 或 classDiagram |
| 功能对比、数据对比、多方案/多指标 | **表格** | GFM 表；禁止用同义流程图凑数 |
| 纯说明、结论、约束、清单 | 简洁正文或列表 | 禁止为装饰画图 |

2. **文字准确简练**：一句一事；删空话与重复；表/图已表达的内容，正文只写读图/读表要点与例外，不整段复述。
3. **新名词必须有名词解释**：
   - 文中首次出现的专业缩写、领域术语、自造概念 → 必须解释；
   - 默认在文首或文末设「名词解释」节（表：名词 | 英文/缩写 | 一句话定义）；
   - 全文仅 1～2 个新词时可在首次出现处用括号释义，仍须能检索到定义；
   - 禁止只抛名词不定义。
4. **图题/表题**：用 `**图 N：…**` / `**表 N：…**` 加粗段落，**禁止**写成 `##`/`###` 标题（避免进 TOC/飞书目录）。
5. **落盘**：本地文档写入 `doc/` 约定路径；禁止写到仓库根。路径未定时先问用户。

---

## 1. 作用与触发时机

| 场景 | 是否必须 Invoke |
|------|----------------|
| 「生成/撰写/起草一份文档」「写说明文档/设计说明/机制说明」 | 是 |
| 明确要求流程图、架构图、对象关系图、对照表、名词解释 | 是 |
| 用户给大纲/要点，要求成文并配图配表 | 是 |
| 调研/技术方案「重新整理」到飞书且强调附录与适量图 | 否 → `visual-research-doc` |
| 开 RD / 写 PRD / Tech Design | 否 → `rd-workflow` |
| 仅建知识库目录骨架 | 否 → `knowledge-builder` |

---

## 2. 前置检查

- [ ] 读 [visual-mapping.md](references/visual-mapping.md)，确认四类图与名词解释表格式
- [ ] 确认输出目标：本地 `doc/...` 路径 / 对话直接输出 / 飞书 URL
- [ ] 向用户确认（缺则问）：文档标题、读者对象、一句话目的、是否已有素材原文
- [ ] 若涉及本项目架构/领域：先按 `knowledge-aware` 读相关 `doc/knowledge/` 再成文

---

## 3. 执行流程

### 3.1 抽内容清单

从用户输入或素材中标出四类元素（无则跳过对应呈现）：

1. **流程**：步骤序列、决策点、失败/回退分支  
2. **架构**：系统、模块、层、外部依赖  
3. **对象关系**：实体/对象及关联（1:1 / 1:N / N:M）  
4. **对比**：功能点对照、数据字段/指标对照、方案优劣  

同时列出**候选新名词**（缩写、领域词、产品内专名）。

### 3.2 定目录骨架（主题节，不含图题）

```markdown
# 标题
> 目的一句话；读者；日期（可选）

## 1. 概述
## 2…N 分主题（按内容，不按「图1/图2」建节）
## 名词解释
## 附录（可选：来源链接）
```

### 3.3 按映射落图落表

1. 有流程 → 画流程图（起止清晰；决策菱形写出条件；失败分支不省略）。
2. 有架构 → 画架构图（边界内模块 + 依赖方向；外部系统虚线/旁注）。
3. 有对象关系 → 画 ER/类图（关系两端命名稳定；字段只列理解关系所需）。
4. 有功能/数据对比 → 表格（列名稳定；空单元格写「—」或「不适用」）。
5. 每张图下写 ≤2 句读图说明；每张表上方或下方有 `**表 N：…**`。

本地 Mermaid 用 fenced `mermaid` 代码块；飞书写入时改用 `<whiteboard type="mermaid">`（见 visual-research-doc / feishu-cli）。

### 3.4 写正文与名词解释

1. 正文：准确、简练；数字/接口名/状态值与事实一致，不确定处标「待确认」。
2. 收集全文新名词 → 填「名词解释」表；定义用一句话，避免循环定义。
3. 自检后写入目标路径或输出到对话。

### 3.5 交付自检清单

- [ ] 凡识别出的流程/架构/对象关系/对比均已用对应图或表呈现
- [ ] 无「为画而画」的装饰图；对比未用流程图冒充
- [ ] 正文无大段复述图表内容
- [ ] 所有新名词有名词解释（或首次括号释义）
- [ ] 图题/表题为加粗段落，未进目录标题
- [ ] 落盘路径在 `doc/` 下（若写文件）

---

## 4. 常见失败 → 处理映射

| 现象 | 可能原因 | 处理 |
|------|---------|------|
| 长流程写成纯文字 | 未做内容清单 | 抽出步骤补 flowchart |
| 模块关系只靠散文 | 把架构当说明写了 | 补架构图，正文只写边界与约束 |
| 对比写成两段并列散文 | 未识别「对比」 | 改成对照表 |
| 满篇缩写无解释 | 漏名词清单 | 补「名词解释」表 |
| 图题进了 TOC | 用了 `### 图1` | 改为 `**图 1：**` |
| 与 visual-research-doc 抢触发 | 用户说「整理飞书调研」 | 改走 visual-research-doc |
| 写成了 RD 双文档 | 用户其实要立项 | 改走 rd-workflow |

---

## 5. 对应位置

- 本 Skill：[SKILL.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/.agent/skills/illustrated-doc/SKILL.md)
- 可视化映射：[visual-mapping.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/.agent/skills/illustrated-doc/references/visual-mapping.md)
- 调研整理（边界）：[visual-research-doc](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/.agent/skills/visual-research-doc/SKILL.md)
- Skill 索引：[agent-skills-index.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/.agent/skills/agent-skills-index.md)

---

## 6. 最小示例

- 输入：「写一份支付回调处理说明，包含步骤、模块关系、和同步接口的字段对比，并解释 Webhook、Idempotency Key」
- 行为：概述 → 流程图（回调处理）→ 架构图（入口/校验/落库）→ 对照表（回调字段 vs 同步查询字段）→ 名词解释（Webhook、Idempotency Key）→ 写入用户指定的 `doc/` 路径
