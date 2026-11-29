# Skill 构建与验证（精简速查版）

> 对应完整版：[doc/knowledge/base/skill-build-and-validate.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/knowledge/base/skill-build-and-validate.md)
> 配套模板：[doc/template/skill-template.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/template/skill-template.md)
> 验证脚本：[scripts/validate_skill.sh](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/scripts/validate_skill.sh)

---

## 0. 5 个黄金数字（记住就及格）

| # | 数字 | 说明 |
|---|------|------|
| 1 | **≤ 64 字符** | frontmatter `name` 长度硬上限，kebab-case |
| 2 | **≤ 1024 字符** | frontmatter `description` 长度硬上限，必须同时含 What + When |
| 3 | **≤ 500 行** | SKILL.md 正文推荐上限，超了拆 references/ / scripts/ |
| 4 | **10 + 10** | L2 命中率评估：至少 10 条 TP（应当命中）+ 10 条 TN（不应当命中）|
| 5 | **≥ 80%** | TP 命中率达标线，低于的话改 description（加关键词 + When 短语）不要改正文 |

---

## 1. Frontmatter 黄金公式（直接套用）

```yaml
---
name: "your-skill-name-here"
description: "<What: 第三人称动宾，一句话说清能力 + 关键约束>. Invoke when <When: 用户原话/场景/文件类型关键词 3~5 个>"
---
```

### 反例 90% 的人都死在 When 不写

```yaml
# ❌ 坏：只有 What，没有 When → 永远触发不了
description: "Helps with code review"

# ✅ 好：What + When 双要素
description: "Reviews code quality and best practices with structured report. Invoke when user asks for code review, before merge, or wants refactor feedback."
```

---

## 2. SKILL.md 正文 7 骨架（直接照抄 skill-template.md 再改）

1. **# 标题 + Elevator pitch 2~3 句**（①痛点 ②边界 ③产物）
2. **§0 核心硬约束 1~5 条**（≤1 屏，Agent 必记）
3. **§1 触发时机表**（表格：场景 / 是否 Invoke / 备注）
4. **§2 前置检查清单 - [ ] 1~3 项**（避免 80% 低级错误）
5. **§3 编号执行流程**（3.1 主 + 3.2/3.3 分支，禁止菜单）
6. **§4 常见失败 → 处理表**（Top 3~5 错因 + 处理）
7. **§5 关联链接**（file:/// 绝对路径，§6 示例 + §7 评估集可选）

---

## 3. 目录结构标准

```
<skill-name>/                    # kebab-case，必须 = frontmatter.name
├── SKILL.md                     # ⭐ 唯一必填，大写
├── scripts/*.sh|py              # 可选：确定性流程自动化，别写在正文里
├── references/*.md|json         # 可选：深度参考 / API / 大表 / 数据集
├── templates/*.md|tsx|sql       # 可选：可复用模板
└── assets/*                     # 可选：图片/字体等静态资源
```

🚫 **禁止**：目录下放 README.md / CHANGELOG.md / 硬编码 API Key / Node_modules。

---

## 4. 3 级验证清单（发布前必跑）

### L0 静态（自动化 12/12 全绿 = $ ./scripts/validate_skill.sh <name> 不报错）
- [ ] 目录名 kebab-case ≤64 字
- [ ] SKILL.md 存在，frontmatter `---` 合法
- [ ] `name` = 目录名
- [ ] `name` 字符合规（无 _ / 大写 / 连续 --）
- [ ] `description` 1~1024 字符，无 `< >`
- [ ] `description` **同时含 What + When**（含触发词 Invoke when / 用于 / 当...时）
- [ ] 正文 ≤ 500 行（>1500 直接 FAIL）
- [ ] 无 README 等禁止文件
- [ ] 无硬编码密钥模式（sk- / password= / AKIA...）
- [ ] 本项目：真实文件在 doc/.agent/skills/（不是散建在 .trae 下）
- [ ] 本项目：.trae/skills 软链接穿透读取 OK
- [ ] 穿透读取的 frontmatter.name 和目录名一致

### L1 语义（脚本启发式 + 人工 1 分钟扫）
- [ ] 有「触发时机表/列表」关键词
- [ ] 有「前置检查」checklist
- [ ] 有「编号执行流程」（1. / 2. 或 ## 3. / ### 3.1）
- [ ] 有 `file:///` 绝对路径硬链接
- [ ] # 标题后 2+ 行 Elevator pitch
- [ ] 没有「请选择下列选项」菜单（改成 If/Then）
- 💡 建议补：常见失败映射表（省 50% 对话轮）

### L2 命中率（人工评估 20 条 query）
- [ ] 10 条 TP 命中率 ≥ 80%（≥ 8/10）
- [ ] 10 条 TN 误触发率 ≤ 20%（≤ 2/10）
- [ ] 与全局 builtin 或同项目其他 Skill 的边界 5 条 query 路由正确

---

## 5. 从 0 → 发布 7 步走

1. **定职责边界**：一句话 + 查重（agent-skills-index.md + TRAE Settings 的 builtin 列表）
2. **先写 20 条评估集**（TP 10 + TN 10）—— 不要等写完 SKILL 再补
3. **先写 frontmatter**：套用黄金公式，反复改到对 TP 语义匹配
4. **搭目录写正文**：复制 `doc/template/skill-template.md` → 改 `<占位符>` → 删提示注释
5. **推深度内容**：把超过 10 行的步骤写成 scripts/，大背景写到 references/
6. **跑自动化脚本**：`./scripts/validate_skill.sh <name>` → 清到 L0=12/12，L1≥5/6
7. **跑 L2 命中率评估**：不够 → 改 description（不要改正文！）；够了 → 索引文件加一行即发布

---

## 6. 一键验证 & 综合评分对照

```bash
./scripts/validate_skill.sh <skill-name>   # 单个
./scripts/validate_skill.sh all             # 全项目
```

| 综合评分 | 条件 | 能不能发布 |
|---------|------|----------|
| **A+** | L0=12/12 且 L1≤1 WARN 且 L2≥90% | ✅ 可立即发布 |
| **A**  | L0=12/12 且 L1≤2 WARN 且 L2≥80% | ✅ 可发布（补 WARN 项更佳）|
| **B**  | L0 ≤ 1 FAIL，其他尚可 | ⚠️ 改完 L0 再发布 |
| **C**  | L0 ≤ 3 FAIL | ❌ 先改基础规范再谈 |
| **D**  | L0 ≥ 4 FAIL | ❌ 完全不达标，重写 frontmatter + 结构 |

---

## 7. 本项目已有 5 个 Skill 可作参考范例

| Skill | 学习点（抄它的什么部分）| 位置 |
|-------|------------------------|------|
| **local-deployer** | §3 详细编号步骤 + 失败映射表做得非常好（典型「复杂脚本型 Skill」范本）| [doc/.agent/skills/local-deployer/SKILL.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/.agent/skills/local-deployer/SKILL.md) |
| **knowledge-aware** | §0 硬约束 6 条 + 知识库映射表（典型「强制流程型 Skill」范本）| [doc/.agent/skills/knowledge-aware/SKILL.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/.agent/skills/knowledge-aware/SKILL.md) |
| **skill-factory** | 最新版本，完全遵循本规范全部 7 章节骨架（可直接对照抄）| [doc/.agent/skills/skill-factory/SKILL.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/.agent/skills/skill-factory/SKILL.md) |
| **feishu-cli** | description 英文写法标准（What + Invoke when + 3~5 业务域关键词）| [doc/.agent/skills/feishu-cli/SKILL.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/.agent/skills/feishu-cli/SKILL.md) |
| **knowledge-builder** | 典型「批量文件创建型 Skill」，路径- 命名规则讲得清楚 | [doc/.agent/skills/knowledge-builder/SKILL.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/.agent/skills/knowledge-builder/SKILL.md) |

---

## 8. 索引同步（创建 Skill 后不要漏）

1. Skill 目录：`doc/.agent/skills/<skill-name>/SKILL.md` ✅ （真实源，必须写这里）
2. 软链接：`.trae/skills/ → doc/.agent/skills/`（**一次性建好就别再动**）
3. Skill 索引：**更新 `doc/.agent/skills/agent-skills-index.md`** → 树形 + 详细清单表格各加 1 行（必做，不做 = Skill 找不到）
4. （可选）对应领域知识库索引：如果 Skill 绑定某个业务领域，补一行到 knowledge-domain-<name>-index.md
