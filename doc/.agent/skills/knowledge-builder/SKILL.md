---
name: "knowledge-builder"
description: "构建/维护知识库三目录 main/domain/base；每目录仅一个「路径名-index」索引。Invoke when 创建/更新项目知识库、doc/knowledge 目录结构，或新增 domain/main/base 文档。"
---

# Knowledge Builder

构建和维护项目知识库（`doc/knowledge/`）的技能。知识库**只保留三个目录**：`main`、`domain`、`base`。

> **边界**
> - 与 `knowledge-aware`：本 Skill 管目录骨架与索引规范；读库/按需同步走 `knowledge-aware`。
> - 与 `rd-workflow`：需求四件套在 `doc/rd/`（与 knowledge 同级），不归入知识库三目录。
> - `doc/template/`、`doc/.agent/` 与 knowledge 同级，不占用 knowledge 三个名额。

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
- [ ] 目标目录若已有多个索引（如同时存在 `index.md` 与 `knowledge-*-index.md`）→ 合并为唯一路径索引
- [ ] 读现有 `knowledge-index.md` 与对应层索引，避免撞名

---

## 3. 目录结构（强制）

```
doc/
├── knowledge/                         # ★ 知识库（仅此三子目录）
│   ├── knowledge-index.md             # knowledge 层唯一索引
│   ├── main/                          # 项目总体
│   │   ├── knowledge-main-index.md    # main 唯一索引
│   │   └── *.md                       # 总体设计 / 模块架构 / 代码整体分层 / 基础规则等
│   ├── domain/                        # 与 doc/rd、<projects> 分类同名（+ common）
│   │   ├── knowledge-domain-index.md  # domain 唯一索引
│   │   └── <分类-slug|common>/
│   │       ├── knowledge-domain-<分类>-index.md  # 该分类唯一索引
│   │       └── *.md                   # overview + 可选子主题；总体设计/架构/规则/概念
│   └── base/                          # 接口 / 协议 / 存储等基础
│       ├── knowledge-base-index.md    # base 唯一索引
│       └── *.md
├── rd/                                # 需求（非 knowledge）
├── template/                          # 模板（非 knowledge）
└── .agent/                            # Agent（非 knowledge）
```

### 3.1 三目录职责

| 目录 | 写什么 | 不写什么 |
|------|--------|----------|
| **main** | 整个项目的总体设计、模块架构、代码**整体**分层规范、基础规则定义 | 单领域业务规则、具体 HTTP 接口表、单表 DDL 细节 |
| **domain** | 每个领域服务的总体设计、模块架构、代码分层规范、业务规则定义、业务概念定义 | 跨项目通用接口总表（归 base）、仓库顶级目录规范（归 main） |
| **base** | 接口、协议、存储等基础内容（如 http-api、db-schema、storage-protocol） | 领域业务流程、项目总体架构图 |

### 3.2 继承规则（硬约束）

**子领域没有明确规定的，以 `domain` 目录约定为准**；`domain` 仍未规定的，再上溯 `main` 的整体分层与基础规则。禁止在子领域重复发明与上级冲突的另一套分层。

### 3.3 索引规范（硬约束）

1. **每个目录只保留一个索引文件**。
2. 索引命名 = **路径名 + `-index`**：路径从 `knowledge` 起，用 `-` 连接各段。

| 目录 | 唯一索引文件名 |
|------|----------------|
| `doc/knowledge/` | `knowledge-index.md` |
| `doc/knowledge/main/` | `knowledge-main-index.md` |
| `doc/knowledge/domain/` | `knowledge-domain-index.md` |
| `doc/knowledge/base/` | `knowledge-base-index.md` |
| `doc/knowledge/domain/<分类-slug|common>/` | `knowledge-domain-<分类>-index.md` |

3. **禁止**再使用裸名 `index.md` 作为知识库索引（与路径索引并存视为违规，须合并后删除 `index.md`）。
4. 新增/删除正文文档后，必须更新**本目录**唯一索引，并视情况更新上级索引登记行。

### 3.4 领域子目录推荐正文（非索引）

新建 `domain/<分类>/` 时至少（分类 slug 与 `doc/rd/<分类>/` 对齐；跨分类用 `common`）：

| 文件 | 用途 |
|------|------|
| `overview.md` | 分类总体设计：功能、边界、核心流程 |
| `knowledge-domain-<分类>-index.md` | 本目录唯一索引（文档列表 + 关联代码） |

按需追加（文件名自定，须登记进唯一索引）：模块架构、分层说明、业务规则、业务概念等。未写明的条款继承 §3.2。

---

## 4. 执行流程

### 4.1 初始化知识库

1. 确保存在 `main/`、`domain/`、`base/` 三目录（仅此三个）。
2. 写入/校正四层索引：`knowledge-index.md`、`knowledge-main-index.md`、`knowledge-domain-index.md`、`knowledge-base-index.md`。
3. `knowledge-index.md` 子目录列表**只**含 main / domain / base。

### 4.2 新增分类领域

1. `mkdir doc/knowledge/domain/<分类-slug>`（须与 `doc/rd/<分类>/` / `projects/<分类>/` 一致，或 `common`）
2. 写 `overview.md`（总体设计）
3. 写唯一索引 `knowledge-domain-<分类>-index.md`（含 overview 与关联代码；**不要**再写 `index.md`）
4. 在 `knowledge-domain-index.md` 追加一行
5. 若用户要同步架构总览，再改 `main/architecture-modules.md`（须用户明确要求同步时，或本任务即改知识库）

### 4.3 新增 main / base 文档

1. 正文写入对应目录
2. 只更新该目录的 `knowledge-main-index.md` 或 `knowledge-base-index.md`

### 4.4 索引格式示例

```markdown
# knowledge-domain-<分类> 索引

<一句话分类说明>

## 文档

- overview.md - 总体设计

## 关联代码

- `back_end/projects/<分类>/...` - …
```

---

## 5. 常见失败 → 处理

| 现象 | 原因 | 处理 |
|------|------|------|
| 又建了 methodology/personal/candidate | 沿用旧八大类 | 删除或迁出 knowledge；只保留三目录 |
| 同目录有 `index.md` + `knowledge-*-index.md` | 旧三件套残留 | 合并进路径索引后删 `index.md` |
| 子领域自定分层与 main 冲突 | 未继承 | 删冲突段，注明遵循 main / domain 上级 |
| 把 RD 四件套写进 knowledge | 目录混淆 | RD 只放 `doc/rd/` |

---

## 6. 对应位置

- 本 Skill：[SKILL.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/.agent/skills/knowledge-builder/SKILL.md)
- 知识库根索引：[knowledge-index.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/knowledge/knowledge-index.md)
- 目录规范正文：[directory-structure-spec.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/knowledge/main/directory-structure-spec.md)
- 联动读取：[knowledge-aware/SKILL.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/futty_golang/doc/.agent/skills/knowledge-aware/SKILL.md)
