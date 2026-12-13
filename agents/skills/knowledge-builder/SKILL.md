---
name: "knowledge-builder"
description: "构建/维护知识库三目录：main=架构/目录/分包/文件命名；base=代码/接口协议/存储协议/函数流程/Skill；domain=领域设计，并可覆盖分包、代码规范、函数流程。索引 index-xxx，规范 spec-xxx，总体设计 overview-xxx。工作流入口是 doc/knowledge/spec-ai-delivery.md。Invoke when 创建/更新项目知识库、doc/knowledge 目录结构，或新增 domain/main/base 文档。"
---

# Knowledge Builder

构建和维护项目知识库（`doc/knowledge/`）的技能。知识库**只保留三个目录**：`main`、`domain`、`base`。

> **边界**
> - 与 `knowledge-aware`：本 Skill 管目录骨架与索引规范；读库/按需同步走 `knowledge-aware`。
> - 与 `rd-workflow`：需求四件套在 `doc/rd/`（与 knowledge 同级），不归入知识库三目录。
> - `doc/template/`、`agents/` 与 knowledge 同级，不占用 knowledge 三个名额。

---

## 1. 作用与触发时机

| 场景 | 是否必须 Invoke |
|------|----------------|
| 创建/初始化知识库目录 | 是 |
| 新增 main / domain 子领域 / base 文档骨架 | 是 |
| 调整知识库组织结构或索引命名 | 是 |
| 开 RD / 写 PRD | 否 → `rd-workflow` |
| 仅读知识库再改代码 | 否 → `knowledge-aware` |

---

## 2. 前置检查

- [ ] 确认落盘在 `doc/knowledge/{main,domain,base}/`，禁止再建 methodology / personal / candidate
- [ ] 目标目录若已有多个索引，或仍是 `index.md` / `路径名-index` → 合并为唯一的 `index-<母目录路径>.md`
- [ ] 读现有 `index-knowledge.md` 与对应层索引，避免撞名

---

## 3. 目录结构（强制）

```
doc/
├── knowledge/                         # ★ 知识库（仅此三子目录）
│   ├── index-knowledge.md             # 唯一索引 + 使用规则导航
│   ├── spec-file-naming.md            # 文件命名入口（与 main/spec-file-naming.md 同一套规则）
│   ├── spec-ai-delivery.md            # 项目工作流规范入口（不进三目录）
│   ├── main/                          # 架构 / 目录规范 / 代码分包规范 / 文件命名
│   │   ├── index-main.md
│   │   └── concepts.md / overview-futty.md / spec-architecture.md / spec-directory-structure.md / spec-code-packaging.md / spec-file-naming.md
│   ├── domain/                        # 领域设计；可另有分包 / 代码规范 / 函数流程
│   │   ├── index-domain.md
│   │   ├── snow_world/<主题>/ …
│   │   ├── drama/<主题>/ …
│   │   └── minigame/<主题>/ …
│   └── base/                          # 代码规范 / 接口协议 / 存储协议 / 函数流程 / Skill / schema
│       ├── index-base.md
│       └── spec-http-api.md / spec-storage-protocol.md / spec-skill.md / spec-db-schema.md …
├── rd/                                # 需求（非 knowledge）
├── template/                          # 模板（非 knowledge）
└── .agent/                            # Agent（非 knowledge）
```

### 3.1 三目录职责

| 目录 | 写什么 | 不写什么 |
|------|--------|----------|
| **main** | **架构规范**、**目录规范**、**项目级代码分包规范**、**文件命名规范**、整体概念与总体设计 | 代码规范、接口协议、存储协议、函数流程、Skill 规范（归 base）；项目工作流（归 `spec-ai-delivery.md`） |
| **base** | **代码规范**、**接口协议规范**、**存储协议规范**、**函数流程规范**、**Skill 规范**、数据规范与 schema | 目录规范、架构规范、项目级分包（归 main）；项目工作流（归 `spec-ai-delivery.md`） |
| **domain** | 领域概念、详细设计、服务架构、服务分层；以及该领域的**代码分包规范**、**代码规范**、**函数流程规范** | 用领域文件覆盖目录规范、架构规范、接口协议、存储协议或 Skill 规范 |

### 3.2 继承规则（硬约束）

读取顺序以 `index-knowledge.md` 的使用规则为准。代码分包规范、代码规范、函数流程规范：领域目录下有对应文件就按领域执行，没有则按项目级。项目级分包在 `main`，项目级代码规范与函数流程规范在 `base`。目录规范与架构规范只读 `main`。接口协议、存储协议、Skill 规范只读 `base`。项目工作流只读 `doc/knowledge/spec-ai-delivery.md`。

### 3.3 文件命名（硬约束）

命名以 [spec-file-naming.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/workspace/doc/knowledge/spec-file-naming.md) 为准。三类前缀：

| 类型 | 格式 | xxx |
|------|------|-----|
| 索引 | `index-xxx.md` | 所在目录相对 `doc/knowledge` 的路径，`/` 换成 `-`。根目录用 `knowledge` |
| 规范 | `spec-xxx.md` | 规范名 |
| 总体设计 | `overview-xxx.md` | 项目名。仓库级是 `futty`。`front_end` / `back_end` / 领域分层用最近的主题或产品项目名 |

1. **每个目录只保留一个索引文件**。
2. 禁止 `index.md`、`路径名-index`、`knowledge-*-index.md`。
3. 新增/删除正文后，更新本目录唯一索引，并视情况更新上级索引。

### 3.4 领域子目录推荐正文（非索引）

新建领域时先选产品项目，再选主题：

| 项目 | 路径 | 涵盖 |
|------|------|------|
| snow_world | `domain/snow_world/<主题>/` | 作品墙门户、手账、AI、数据、情报、common、相关 iOS |
| drama | `domain/drama/<主题>/` | walker / operations / maker / seller、相关客户端 |
| minigame | `domain/minigame/<主题>/` | 小游戏与 wechat-minigame |

每个主题目录至少：

| 文件 | 用途 |
|------|------|
| `overview-<主题>.md` | 总体设计：功能、边界、核心流程。`<主题>` 是项目名 |
| `index-domain-<项目>-<主题>.md` | 本目录唯一索引（文档列表 + 关联代码） |

按需追加（须登记进唯一索引），优先覆盖 domain 四类内容：

| 建议文件 | 用途 |
|----------|------|
| `concepts.md` | 本领域概念定义 |
| `design.md` | 详细设计（流程、规则、边界） |
| `architecture.md` | 服务架构 |
| `layering.md` | 服务分层（handler/service/repo 等落点） |

未写明的条款继承 §3.2。

---

## 4. 执行流程

### 4.1 初始化知识库

1. 确保存在 `main/`、`domain/`、`base/` 三目录（仅此三个）。
2. 写入/校正四层索引：`index-knowledge.md`、`index-main.md`、`index-domain.md`、`index-base.md`。
3. `index-knowledge.md` 子目录列表**只**含 main / domain / base。

### 4.2 新增主题领域

1. 选定产品项目：`snow_world` / `drama` / `minigame`
2. `mkdir doc/knowledge/domain/<项目>/<主题>`
3. 写 `overview-<主题>.md`（总体设计）
4. 写唯一索引 `index-domain-<项目>-<主题>.md`（含总体设计与关联代码；**不要**再写 `index.md`）
5. 在对应 `index-domain-<项目>.md` 追加一行；项目索引若新建则同步 `index-domain.md`
6. 若用户要同步架构总览，再改 `main/spec-architecture.md`（须用户明确要求同步时，或本任务即改知识库）

### 4.3 新增 main / base 文档

1. 正文写入对应目录
2. 只更新该目录的 `index-main.md` 或 `index-base.md`

### 4.4 索引格式示例

```markdown
# index-domain-<项目>

<一句话分类说明>

## 文档

- overview-<项目名>.md - 总体设计

## 关联代码

- `back_end/projects/<分类>/...` - …
```

---

## 5. 常见失败 → 处理

| 现象 | 原因 | 处理 |
|------|------|------|
| 又建了 methodology/personal/candidate | 沿用旧八大类 | 删除或迁出 knowledge；只保留三目录 |
| 同目录有 `index.md` 或 `路径名-index` | 旧命名残留 | 合并进 `index-<母目录路径>.md` 后删旧文件 |
| 子领域自定分层与 main 冲突 | 未继承 | 删冲突段，注明遵循 main / domain 上级 |
| 把 RD 四件套写进 knowledge | 目录混淆 | RD 只放 `doc/rd/` |

---

## 6. 对应位置

- 本 Skill：[SKILL.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/workspace/agents/skills/knowledge-builder/SKILL.md)
- 知识库根索引：[index-knowledge.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/workspace/doc/knowledge/index-knowledge.md)
- 文件命名：[spec-file-naming.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/workspace/doc/knowledge/spec-file-naming.md)
- 目录规范正文：[spec-directory-structure.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/workspace/doc/knowledge/main/spec-directory-structure.md)
- 分包规范正文：[spec-code-packaging.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/workspace/doc/knowledge/main/spec-code-packaging.md)
- 联动读取：[knowledge-aware/SKILL.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/workspace/agents/skills/knowledge-aware/SKILL.md)
