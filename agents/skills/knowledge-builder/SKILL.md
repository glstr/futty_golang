---
name: "knowledge-builder"
description: "构建/维护知识库：正文目录 main=项目整体规范与清单；base=技术规范与架构设计；domain=各子域技术规范与清单。知识库自身规则是 doc/knowledge/spec-knowledge.md。索引 index-xxx，规范 spec-xxx，清单 manifest-xxx，架构设计 overview-xxx。工作流入口是 doc/knowledge/main/spec-ai-delivery.md。Invoke when 创建/更新项目知识库、doc/knowledge 目录结构，或新增 domain/main/base 文档。"
---

# Knowledge Builder

构建和维护项目知识库（`doc/knowledge/`）。正文目录只有 `main`、`base`、`domain`。知识库自己的目录和文件规则只写在根目录的 `spec-knowledge.md`。

> **边界**
> - 与 `knowledge-aware`：本 Skill 管目录骨架与索引规范；读库/按需同步走 `knowledge-aware`。
> - 与 `rd-workflow`：需求四件套在 `doc/rd/`（与 knowledge 同级），不归入知识库正文目录。
> - `doc/template/`、`agents/` 与 knowledge 同级。

---

## 1. 作用与触发时机

| 场景 | 是否必须 Invoke |
|------|----------------|
| 创建/初始化知识库目录 | 是 |
| 新增 main / base / 子域文档骨架 | 是 |
| 调整知识库组织结构或索引命名 | 是 |
| 开 RD / 写 PRD | 否 → `rd-workflow` |
| 仅读知识库再改代码 | 否 → `knowledge-aware` |

---

## 2. 前置检查

- [ ] 已读 [spec-knowledge.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/workspace/doc/knowledge/spec-knowledge.md)
- [ ] 确认落盘在 `doc/knowledge/{main,base,domain}/`，禁止再建 methodology / personal / candidate
- [ ] 目标目录若已有多个索引，或仍是 `index.md` / `路径名-index` → 合并为唯一的 `index-<母目录路径>.md`
- [ ] 读现有 `index-knowledge.md` 与对应层索引，避免撞名

---

## 3. 目录结构（强制）

```
doc/
├── knowledge/
│   ├── index-knowledge.md
│   ├── spec-knowledge.md              # 知识库自身规范，放在根目录
│   ├── main/                          # 项目整体规范与清单
│   │   ├── index-main.md
│   │   ├── manifest-main.md
│   │   └── concepts.md / spec-directory-structure.md / spec-ai-delivery.md
│   ├── base/                          # 技术规范与架构设计
│   │   ├── index-base.md
│   │   ├── manifest-base.md
│   │   └── overview-futty.md / spec-architecture.md / spec-code-packaging.md / spec-http-api.md / …
│   └── domain/                        # 各子域
│       ├── index-domain.md
│       ├── manifest-domain.md
│       └── <项目>/<主题>/ …
├── rd/
└── template/
```

### 3.1 目录职责

| 目录 | 写什么 | 不写什么 |
|------|--------|----------|
| **main** | 项目整体规范与清单：目录规范、工作流、整体概念 | 代码、接口、错误码、数据、架构这类技术正文 |
| **base** | 代码规范、接口协议规范、错误码规范、数据规范、架构设计、Skill 规范 | 项目目录、交付流程这类整体规范 |
| **domain** | 每个子域自己的技术规范和清单 | 用子域文件覆盖 `main` 的项目整体规范 |

### 3.2 继承规则（硬约束）

读取顺序以 `index-knowledge.md` 的使用规则为准。代码分包规范、代码规范、函数流程规范：子域目录下有对应文件就按子域执行，没有则读 `base`。目录规范和项目工作流只读 `main`。架构设计、接口协议、数据规范、Skill 规范的项目级正文读 `base`。知识库目录和文件规则只读 `spec-knowledge.md`。

### 3.3 文件命名（硬约束）

命名以 [spec-knowledge.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/workspace/doc/knowledge/spec-knowledge.md) 为准。

| 类型 | 格式 | xxx |
|------|------|-----|
| 索引 | `index-xxx.md` | 所在目录相对 `doc/knowledge` 的路径，`/` 换成 `-`。根目录用 `knowledge` |
| 规范 | `spec-xxx.md` | 规范名 |
| 清单 | `manifest-xxx.md` | 这份清单的具体内容。禁止裸名 `manifest.md` |
| 架构设计 | `overview-xxx.md` | 项目名或子项目名。仓库级是 `futty` |

1. **每个目录只保留一个索引文件**。
2. 禁止 `index.md`、`路径名-index`。
3. `main`、`base`、`domain` 及其子域目录各有清单：`manifest-main.md`、`manifest-base.md`、`manifest-<主题>.md`。
4. 新增/删除正文后，更新本目录唯一索引和清单，并视情况更新上级索引。

### 3.4 子域目录推荐正文（非索引）

新建子域时先选产品项目，再选主题：

| 项目 | 路径 | 涵盖 |
|------|------|------|
| snow_world | `domain/snow_world/<主题>/` | 作品墙门户、手账、AI、数据、情报、common、相关 iOS |
| drama | `domain/drama/<主题>/` | walker / operations / maker / seller、相关客户端 |
| minigame | `domain/minigame/<主题>/` | 小游戏与 wechat-minigame |

每个主题目录至少：

| 文件 | 用途 |
|------|------|
| `overview-<主题>.md` | 总体设计：功能、边界、核心流程。`<主题>` 是项目名 |
| `manifest-<主题>.md` | 本方向清单与引用目录 |
| `index-domain-<项目>-<主题>.md` | 本目录唯一索引 |

按需追加（须登记进唯一索引和清单），优先覆盖子域技术规范：

| 建议文件 | 用途 |
|----------|------|
| `concepts.md` | 本子域概念定义 |
| `spec-code-packaging.md` | 本子域代码分包规范 |
| `design.md` | 详细设计（流程、规则、边界） |

未写明的条款继承 §3.2。

---

## 4. 执行流程

### 4.1 初始化知识库

1. 确保存在 `spec-knowledge.md`、`main/`、`base/`、`domain/`。不要为 `spec-knowledge` 新建文件夹。
2. 写入/校正索引：`index-knowledge.md`、`index-main.md`、`index-base.md`、`index-domain.md`。
3. 为 `main/`、`base/`、`domain/` 写入 `manifest-main.md`、`manifest-base.md`、`manifest-domain.md`。

### 4.2 新增主题子域

1. 选定产品项目：`snow_world` / `drama` / `minigame`
2. `mkdir doc/knowledge/domain/<项目>/<主题>`
3. 写 `overview-<主题>.md`
4. 写 `manifest-<主题>.md`
5. 写唯一索引 `index-domain-<项目>-<主题>.md`
6. 在对应项目索引和清单追加一行；项目索引若新建则同步 `index-domain.md`
7. 若用户要同步架构总览，再改 `base/spec-architecture.md`（须用户明确要求同步时，或本任务即改知识库）

### 4.3 新增 main / base 文档

1. 正文写入对应目录
2. 更新该目录的索引和 `manifest-main.md` 或 `manifest-base.md`

### 4.4 索引格式示例

```markdown
# index-domain-<项目>

<一句话分类说明>

本方向清单见 [manifest-<主题>.md](./manifest-<主题>.md)。

## 文档

- overview-<项目名>.md - 总体设计
```

---

## 5. 常见失败 → 处理

| 现象 | 原因 | 处理 |
|------|------|------|
| 又建了 methodology/personal/candidate | 沿用旧八大类 | 删除或迁出 knowledge |
| 同目录有 `index.md` 或 `路径名-index` | 旧命名残留 | 合并进 `index-<母目录路径>.md` 后删旧文件 |
| 写成 `manifest.md` 或新建 `spec-knowledge/` | 未按文件名和落点 | 改成 `manifest-xxx.md`；规范留在知识库根目录 |
| 把架构设计或代码分包写进 main | 未按 main / base 分工 | 挪到 `base/` |
| 把 RD 四件套写进 knowledge | 目录混淆 | RD 只放 `doc/rd/` |

---

## 6. 对应位置

- 本 Skill：[SKILL.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/workspace/agents/skills/knowledge-builder/SKILL.md)
- 知识库根索引：[index-knowledge.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/workspace/doc/knowledge/index-knowledge.md)
- 知识库目录与文件规范：[spec-knowledge.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/workspace/doc/knowledge/spec-knowledge.md)
- 目录规范正文：[spec-directory-structure.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/workspace/doc/knowledge/main/spec-directory-structure.md)
- 分包规范正文：[spec-code-packaging.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/workspace/doc/knowledge/base/spec-code-packaging.md)
- 联动读取：[knowledge-aware/SKILL.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/workspace/agents/skills/knowledge-aware/SKILL.md)
