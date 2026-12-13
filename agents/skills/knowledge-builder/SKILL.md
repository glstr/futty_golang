---
name: "knowledge-builder"
description: "构建/维护知识库三目录：main=整体概念/总体设计/模块架构/目录与分包；base=接口·数据规范/协议/DB schema；domain=领域概念/详细设计/服务架构/服务分层；每目录仅一个「路径名-index」。Invoke when 创建/更新项目知识库、doc/knowledge 目录结构，或新增 domain/main/base 文档。"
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
- [ ] 目标目录若已有多个索引（如同时存在 `index.md` 与 `knowledge-*-index.md`）→ 合并为唯一路径索引
- [ ] 读现有 `knowledge-index.md` 与对应层索引，避免撞名

---

## 3. 目录结构（强制）

```
doc/
├── knowledge/                         # ★ 知识库（仅此三子目录）
│   ├── knowledge-index.md             # knowledge 层唯一索引
│   ├── main/                          # 整体概念 / 总体设计 / 模块架构 / 目录与分包
│   │   ├── knowledge-main-index.md
│   │   └── concepts.md / project-overview.md / architecture-modules.md / directory-structure-spec.md / code-packaging-spec.md
│   ├── domain/                        # 领域概念 / 详细设计 / 服务架构 / 服务分层
│   │   ├── knowledge-domain-index.md
│   │   ├── snow_world/<主题>/ …
│   │   ├── drama/<主题>/ …
│   │   └── minigame/<主题>/ …
│   └── base/                          # 接口规范 / 数据规范 / 协议 / DB schema / 交付门禁
│       ├── knowledge-base-index.md
│       └── http-api.md / db-schema.md / ai-delivery.md …
├── rd/                                # 需求（非 knowledge）
├── template/                          # 模板（非 knowledge）
└── .agent/                            # Agent（非 knowledge）
```

### 3.1 三目录职责

| 目录 | 写什么 | 不写什么 |
|------|--------|----------|
| **main** | **整体概念定义**、**项目总体设计**、**模块架构**、**目录规范**、**代码分包规范** | 接口/数据规范细则（归 base）；单领域详细设计（归 domain） |
| **base** | **接口规范**、**数据规范**、**协议**、**DB schema**、**交付门禁** | 目录规范与代码分包规范（归 main）；产品总体架构图（归 main）；领域业务流程（归 domain） |
| **domain** | 各领域的**概念定义**、**详细设计**、**服务架构**、**服务分层** | 跨项目通用接口总表与全局规范（归 base）；仓库级总览图（归 main） |

### 3.2 继承规则（硬约束）

**子领域没有明确规定的，以 `domain` 目录约定为准**；`domain` 仍未规定的，再上溯 `main`。目录落盘与代码分包以 `main/directory-structure-spec.md`、`main/code-packaging-spec.md` 和 `main/project-overview.md` 为准。接口、数据、协议查 `base`。禁止在子领域改写 project-overview 的层序和 `projects/<业务>/{handler,service,repo}` 目录形态。

### 3.3 索引规范（硬约束）

1. **每个目录只保留一个索引文件**。
2. 索引命名 = **路径名 + `-index`**：路径从 `knowledge` 起，用 `-` 连接各段。

| 目录 | 唯一索引文件名 |
|------|----------------|
| `doc/knowledge/` | `knowledge-index.md` |
| `doc/knowledge/main/` | `knowledge-main-index.md` |
| `doc/knowledge/domain/` | `knowledge-domain-index.md` |
| `doc/knowledge/base/` | `knowledge-base-index.md` |
| `doc/knowledge/domain/snow_world|drama|minigame/` | `knowledge-domain-snow_world-index.md` 等 |
| `doc/knowledge/domain/<项目>/<主题>/` | `knowledge-domain-<项目>-<主题>-index.md` |

3. **禁止**再使用裸名 `index.md` 作为知识库索引（与路径索引并存视为违规，须合并后删除 `index.md`）。
4. 新增/删除正文文档后，必须更新**本目录**唯一索引，并视情况更新上级索引登记行。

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
| `overview.md` | 详细设计入口：功能、边界、核心流程 |
| `knowledge-domain-<项目>-<主题>-index.md` | 本目录唯一索引（文档列表 + 关联代码） |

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
2. 写入/校正四层索引：`knowledge-index.md`、`knowledge-main-index.md`、`knowledge-domain-index.md`、`knowledge-base-index.md`。
3. `knowledge-index.md` 子目录列表**只**含 main / domain / base。

### 4.2 新增主题领域

1. 选定产品项目：`snow_world` / `drama` / `minigame`
2. `mkdir doc/knowledge/domain/<项目>/<主题>`
3. 写 `overview.md`（总体设计）
4. 写唯一索引 `knowledge-domain-<项目>-<主题>-index.md`（含 overview 与关联代码；**不要**再写 `index.md`）
5. 在对应 `knowledge-domain-<项目>-index.md` 追加一行；项目索引若新建则同步 `knowledge-domain-index.md`
6. 若用户要同步架构总览，再改 `main/architecture-modules.md`（须用户明确要求同步时，或本任务即改知识库）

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

- 本 Skill：[SKILL.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/workspace/agents/skills/knowledge-builder/SKILL.md)
- 知识库根索引：[knowledge-index.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/workspace/doc/knowledge/knowledge-index.md)
- 目录规范正文：[directory-structure-spec.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/workspace/doc/knowledge/main/directory-structure-spec.md)
- 分包规范正文：[code-packaging-spec.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/workspace/doc/knowledge/main/code-packaging-spec.md)
- 联动读取：[knowledge-aware/SKILL.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/workspace/agents/skills/knowledge-aware/SKILL.md)
