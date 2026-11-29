# template 索引

文档样式模板目录索引。template 与 knowledge、rd 为同级目录。

存放不同文档类型的样式模板文件。

> ✅ **推荐创建新 RD 的方式：Invoke `rd-workflow` Skill，不要手工复制粘贴模板**
> `rd-workflow` 会自动分配唯一 RD 编号 → 选业务分类 → 建 `doc/rd/<分类>/RD<NNN>-<名称>/` 目录 → 产出 **四件套**（需求 / 技术 / 进度 / 测试 Case）+ 索引 → 输出知识库同步清单，避免编号撞车、目录命名违规、Tech 写在 PRD 前等 80% 常见错误。
>
> 触发词：「开新需求 / 立项 / RD<XXX> / 写 PRD / 开 Tech Design / 写测试 Case」
> Skill 入口：[rd-workflow/SKILL.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/.agent/skills/rd-workflow/SKILL.md)

---

## 一、需求落地标准四件套（✅ 推荐流程：PRD → Tech → 测试 Case 骨架 → 开发 → 勾进度 / 勾测试）

本项目所有新需求默认产出 **四份业务文档 + 一份索引**，放在同一 `doc/rd/<分类>/RD<XXX>-<名称>/` 目录下（见 `directory-structure-spec.md` §7.1）：

| 文档 | 模板 / 样板 | 谁写 | 必须写清 | 产出时间 |
|-----|------------|-----|----------|---------|
| **产品需求文档 (PRD)** `requirement.md` | ✅ **[requirement-template.md](./requirement-template.md)** | 产品 Owner / 提出人 | **需求背景、业务场景、业务功能、交互流程**（另含范围与 §7 验收） | **先写** |
| **技术设计文档 (Tech Design)** `tech-design.md` | ✅ **[rd-template.md](./rd-template.md)** | 开发 Lead | **系统架构、技术方案、功能拆解、接口协议** | PRD 定稿后 |
| **进度跟进** `progress.md` | 对照 RD005 `progress.md`（由 rd-workflow 生成） | 开发 | **拆分具体任务**，用勾选 **跟踪完成状态** | 与 Tech 同步建骨架；**代码完成后再勾** |
| **测试 Case** `test-cases.md` | ✅ **[test-cases-template.md](./test-cases-template.md)** | 开发 / 测试 | 每个 Case：**场景、操作步骤、预期结果、测试完成情况** | 功能拆解定稿后建骨架；**自测/联测后勾** |

> 小需求（1 人日以内上线、不涉及 DB/API 变更、纯前端样式调整）可跳过 Tech Design **全量章节**，但必须保留 `tech-design.md` 占位并在 PRD §1 标注 `Tech Design: 无需`（技术负责人确认）。**progress.md / test-cases.md 不可豁免。**

### requirement-template.md（PRD）必写要点 + 12 章节速览

- **必写**：§2 需求背景、§3 业务场景、§4 业务功能、§5 交互流程（复杂规则按 F 展开）。
- 速览：§1 需求卡片 → §2 背景目标 + 范围 → §3 用户画像 & 场景 → §4 用户故事 & F 列表 → §5 交互细节 → §6 非功能 → §7 验收 AC + 回归 → §8 里程碑 → §9 风险 → §10 发布运营 → §11 竞品（可选）→ §12 链接 + 变更。

### rd-template.md（Tech Design）必写要点 + 12 章节速览

- **必写**：§3 系统架构、§2/§11 功能拆解与任务、§4 接口协议、整体技术方案说明。
- 速览：§1 技术卡片 → §2 需求映射 → §3 架构选型 → §4 接口 → §5 数据模型 → §6 落点 → §7 硬约束/风险 → §8 测试方案（技术视角）→ §9 部署 → §10 监控 → §11 任务拆解 → §12 链接 + 变更。

### test-cases-template.md（测试 Case）必写要点

- 每个进入本版的 F **至少一条 TC**；TC 可指回 PRD §7 的 AC。
- 每条 TC 表格字段固定：**场景 / 操作步骤 / 预期结果 / 实际结果 / 完成情况**。
- 文首卡片统计合计、已通过、通过率；失败保持未勾选并写实际结果。

---

## 二、领域 / 索引 / 调研类文档模板

- [overview 模板](./overview-template.md) - 领域 overview 文档模板（`knowledge/domain/<领域>/overview.md`）
- [index 模板](./index-template.md) - 索引文档模板（各目录 `<路径>-index.md` 的统一骨架，命名遵循 knowledge-builder 规范）
- [调研模板 1](./research-template-1.md) / [2](./research-template-2.md) / [3](./research-template-3.md) / [4](./research-template-4.md) - 四种调研报告风格模板

---

## 三、AI Skill 构建模板

- [Skill SKILL.md 模板](./skill-template.md) - 新建 TRAE Agent Skill 时直接复制修改的正文模板（7 章节骨架 + L2 评估集）
- [Skill 构建与验证速查](./skill-build-quickref.md) - 精简版速查卡（5 黄金数字 / 黄金公式 / 7 骨架 / L0~L2 三级清单 / 7 步流程 / A+~D 评分表），完整版见 `doc/knowledge/base/skill-build-and-validate.md`

