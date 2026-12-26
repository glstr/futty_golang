---
name: "skill-factory"
description: "在本项目中创建新的 TRAE Skill，强制写入 agents/skills/ 目录，并更新 agent-skills-index.md 索引。Invoke when user asks to create/add/build a new skill, set up skill template, or customize skills for this project."
---

# Skill Factory（本项目 Skill 创建器）

**项目级 Skill 工厂**：用于在本项目中创建新的自定义 Skill。
强制遵守本项目 Skill 存储与链接规范：**后续新建 Skill 一律先落到仓库根 `agents/skills/`**，禁止写入 `doc/`、已废弃的 `doc/.agent/`、`.trae/skills/` 真实目录或用户全局 skills。

> ⚠️ **触发优先级**：当用户的请求涉及「新增 Skill / 自建 Skill / 给这个项目加一个 Skill / Skill 模板」等字眼时，本 Skill 与全局 builtin `skill-creator` 都适用，但项目内优先走本 `skill-factory`，因为它强制走仓库根 `agents/skills/`。

---

## 0. 项目 Skill 存储与链接机制（执行任何操作前先确认）

```
仓库根（唯一真实源）              运行时软链（只读）
────────────────────────────────────────────────────────
agents/
  ├── agent-index.md
  ├── command/                 # 操作命令（非 Skill）
  └── skills/           →    .cursor/skills 、 .trae/skills
        ├── <skill-name>/
        │   └── SKILL.md
        └── agent-skills-index.md
```

**硬约束**：
1. 新建 Skill **必须**写到 `agents/skills/<skill-name>/SKILL.md`（仓库根下）。
2. **禁止**再创建或写入 `doc/.agent/`（该目录已废弃并移除）。
3. `.cursor/skills` / `.trae/skills` 仅为指向 `agents/skills/` 的软链，禁止在软链目标外另写一份。

---

## 1. 创建 Skill 的标准步骤（按顺序执行）

### 步骤 1：向用户确认 4 个关键要素（若用户未明确给出）

| 要素 | 说明 | 示例 |
|------|------|------|
| **Skill 标识名（skill-name）** | 小写 + 连字符，全局唯一，同时是目录名 | `code-reviewer`、`short-drama-insight` |
| **用途 / 做什么（What）** | 一句话描述功能 | "审查代码质量与最佳实践" |
| **触发条件（When）** | 什么场景必须 Invoke（必须写清楚，供 LLM 判断路由） | "用户要求 Code Review 或合并 PR 前" |
| **使用语言** | SKILL.md 正文语言（默认中文，若面向跨团队可英文） | 默认中文 |

### 步骤 2：生成 SKILL.md 的 frontmatter

> **严格规定**：`description` 必须同时包含 (1)做什么 + (2)何时 Invoke，
> 且尽量 < 200 字符（否则展示会被截断）。

模板：
```markdown
---
name: "<skill-name>"
description: "Does X. Invoke when user asks for Y, or scenario Z occurs."
---
```
说明语言默认跟随本项目（中文）。

### 步骤 3：撰写 SKILL.md 正文（必须包含的章节骨架）

```markdown
# <Skill 中文名 / 英文名>

## 1. 作用与触发时机
| 场景 | 是否必须 Invoke |
|------|----------------|
| ...  | 是/否           |

## 2. 前置检查（执行前必须做的 1~3 项）
- [ ] 读取对应知识库 doc/knowledge/... 章节
- [ ] 确认代码/配置文件位置 ...

## 3. 执行流程（按顺序编号步骤，细化到操作级）
### 3.1 xxx
### 3.2 xxx
...

## 4. 常见失败 → 处理映射（可选但推荐）
| 现象 / 错误信息 | 可能原因 | 处理方式 |

## 5. 对应代码 / 文档位置（链接）
- 入口文件：[main.go](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/back_end/main.go)
- 关联知识库：[spec-architecture.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/workspace/doc/knowledge/base/spec-architecture.md)
```

### 步骤 4：写入文件（真实路径 = agents/skills/）

```bash
mkdir -p agents/skills/<skill-name>
# 写入 agents/skills/<skill-name>/SKILL.md（用 Write 工具）
```

### 步骤 5：更新 Skill 索引文件（**强制，不可跳过**）

修改 `agents/skills/agent-skills-index.md`：
- 在「Skill 目录结构」树形中追加一行
- 在「Skill 详细清单」表格末尾追加一行（#号 + 1）：
  - Skill 名（加粗）、触发场景一句话、入口链接（用 `file:///` 绝对路径 + `SKILL.md`）

### 步骤 6：验证（必须执行的 3 项检查）

| # | 检查命令 | 预期结果 |
|---|---------|---------|
| 1 | `ls -la agents/skills/<skill-name>/SKILL.md` | 文件存在 |
| 2 | `head -n 5 .trae/skills/<skill-name>/SKILL.md` | 可通过软链接穿透读取（frontmatter 第一行是 `---`） |
| 3 | `find -L .trae/skills -maxdepth 3 -type f \| sort` | 列表中出现 `<skill-name>/SKILL.md` |

验证通过 → Skill 立即可被 TRAE 识别和 Invoke。

---

## 2. 新增 Skill 完成后的知识库同步清单（强制）

完成 Skill 创建后，**必须**向用户输出以下知识库同步清单（knowledge-aware 规范），并等待用户明确确认后再执行 doc 更新：

```
⚠️ 本次涉及知识库同步清单（待确认）：

1. agents/skills/agent-skills-index.md
   - 新增一行 Skill 清单条目 <skill-name>
   - 树形目录追加 <skill-name>/
2. agents/agent-index.md
   - Skill 快速入口表补充 <skill-name>（如场景适用；否则跳过）
3. （可选）若 Skill 关联到某个业务领域，补充对应领域的 overview/index 索引
   例：short-drama-insight → 若绑定业务领域，补 doc/knowledge/domain/<领域>/ 路径索引

请确认是否同步，或需要补充的同步条目。
```

---

## 3. 命名与风格约束

- **目录名 / name 字段**：`kebab-case` 小写连字符，禁止大写字母、下划线、中文。
  - ✅ `short-drama-insight`、`material-asset-importer`
  - ❌ `ShortDramaInsight` / `material_asset_importer` / `素材导入`
- **SKILL.md frontmatter 的 name** 必须与目录名完全一致（TRAE 以此匹配调用）。
- **description 长度**：尽量 < 200 字符，且必须包含「做什么 + 何时 Invoke」两部分。
- **正文语言**：项目内所有 Skill 正文统一使用简体中文（便于团队维护）；description 字段可用英文（面向 IDE UI 展示）。

---

## 4. 本项目已有的 Skill 清单（创建前先查重，禁止重名）

| # | Skill name | 目录 | 说明 |
|---|------------|------|------|
| 1 | feishu-cli | agents/skills/feishu-cli/ | 飞书 CLI（lark-cli）集成。调用场景：创建云文档/消息/表格/日历等。 |
| 2 | knowledge-aware | agents/skills/knowledge-aware/ | 知识库联动（强制读 doc + 改后确认同步）。 |
| 3 | knowledge-builder | agents/skills/knowledge-builder/ | 知识库正文目录 main/base/domain；自身规范是根目录 spec-knowledge.md；索引 index-xxx，规范 spec-xxx，清单 manifest-xxx，架构设计 overview-xxx。 |
| 4 | local-deployer | agents/skills/local-deployer/ | 本地部署启动脚本，封装 start_all.sh 启动/停止/重启/status/logs。 |
| 5 | mysql-schema-applier | agents/skills/mysql-schema-applier/ | MySQL schema 双轨建表与校验。 |
| 6 | rd-workflow | agents/skills/rd-workflow/ | RD 对照 RD005；新增功能：需求→技术→代码→再勾 progress。 |
| 7 | skill-factory | agents/skills/skill-factory/ | 本项目 Skill 工厂（就是本文件）。 |
| 8 | stripe-cli | agents/skills/stripe-cli/ | Stripe CLI：安装登录、沙箱、Webhook listen/trigger、资源 API。 |
| 9 | project-layout | agents/skills/project-layout/ | 落盘前读知识库目录规范；写 back_end Go 时再读分包规范。正文不在本 Skill。 |

禁止与上表重名；若用户要求的名字与全局 builtin（如 `skill-creator`、`local-deployer`、`knowledge-aware`、`code-review`、`debugger`、`generate-mini-app`、`feishu-cli`）冲突 → 优先改名（例：`project-code-review`、`short-drama-skill-creator`）。

---

## 5. 最小示例：创建一个「素材导入助手」Skill

### 步骤 1 确认结果
- skill-name：**`material-importer`**
- 做什么：按规范扫描目录 → 入库 local_picture_metadata，附带去重 & 日志报告
- 触发条件：用户说「导入图片/素材扫描」「把我某个目录导入素材库」
- 语言：中文

### 步骤 2 frontmatter
```markdown
---
name: "material-importer"
description: "按规范扫描图片目录导入 local_picture_metadata 并去重产出报告。Invoke when user asks to import pictures or scan directory into material library."
---
```

### 步骤 3 写入
`agents/skills/material-importer/SKILL.md`（骨架按 §1.3 章节）

### 步骤 4 更新索引
在 agent-skills-index.md 的表格增加第 6 行。

### 步骤 5 验证
```bash
head -n 5 .trae/skills/material-importer/SKILL.md
# 期望输出：---
```

---

## 6. 相关文件入口

| 文件 | 路径 |
|------|------|
| Skill 存储根目录（新建必须落此） | [agents/skills/](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/workspace/agents/skills/) |
| Skill 索引（新增 Skill 必须更新）| [agent-skills-index.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/workspace/agents/skills/agent-skills-index.md) |
| Agent 总索引（可选更新快速入口） | [agent-index.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/workspace/agents/agent-index.md) |
| command 目录 | [agents/command/](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/workspace/agents/command/) |
| 软链接（仅供读取，禁止直接写） | `.cursor/skills` / `.trae/skills` → `agents/skills/` |
