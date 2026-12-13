---
name: "project-layout"
description: "新建、移动或选择路径时先读知识库目录规范；写 back_end 的 Go 时再读分包规范。规范正文不在本 Skill。Invoke when creating, moving, or choosing a path, or adding Go under back_end."
---

# 落盘（目录与分包）

新建、移动、选择路径时，目录怎么放、Go 怎么分包，都以知识库正文为准。本 Skill 只规定先读哪一份、按什么顺序落文件。禁止凭本 Skill 或记忆复述目录表、分层表后再落盘。

建表、改表仍走 `mysql-schema-applier`，SQL 落在 `sql/`。

## 1. 作用与触发时机

| 场景 | 是否必须 Invoke |
|------|----------------|
| 新建源码、配置、脚本、SQL、文档、数据文件 | 是 |
| 选路径、建目录、搬家、脚手架 | 是 |
| 新建或修改 Skill、command | 是 |
| 在 `back_end/` 新增、改写、移动 Go 文件，或给 HTTP API 加字段、加接口、改业务流程 | 是 |
| 只改已有文件内容，且不新增路径、不改依赖方向 | 否 |
| 只改 `infra` 里无业务含义的实现，且不新增包、不改依赖方向 | 否 |

## 2. 前置检查

- [ ] 已 Read 目录规范全文（见 §3.1）
- [ ] 本次若改 `back_end/` 的 Go：已 Read 全局分包规范全文，且该 project 若有领域专页也已 Read
- [ ] 落点能在刚读到的规范里指出对应小节；对不上就停，不自造目录
- [ ] 表结构变更同时走 `sql/` 与 `mysql-schema-applier`

## 3. 执行流程

### 3.1 任何新路径：先读目录规范

1. Read [knowledge-main-index.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/workspace/doc/knowledge/main/knowledge-main-index.md)，打开「项目目录结构规范」链接的那一篇。当前是 [directory-structure-spec.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/workspace/doc/knowledge/main/directory-structure-spec.md)。索引若改了入口，以索引为准。
2. Read 该文全文。按它的顶级目录、写入边界和 §9 决策流程选路径。
3. 规范里没有对应项：先问人。不要在仓库根发明新的业务顶级目录。

### 3.2 写 back_end 的 Go：再读分包规范

1. 仍从知识库 main 索引打开「项目代码分包规范」。当前是 [code-packaging-spec.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/workspace/doc/knowledge/main/code-packaging-spec.md)。Read 全文。层序和 `projects/<业务>/{handler,service,repo}` 以 [project-overview.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/workspace/doc/knowledge/main/project-overview.md) §3.1 / §3.2 为准，分包规范只展开落点。
2. 按本次要改的 project，在 `doc/knowledge/domain/` 查找 `code-packaging-spec.md`。有则 Read 全文。专页只补充领域名、命名和对象，不得改写 project-overview 的层序和目录形态。已知专页：[drama_walker 代码分包规范](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/workspace/doc/knowledge/domain/drama/drama_walker/back_end/code-packaging-spec.md)。
3. 按全局分包规范的「新增代码决策」选目录，然后写代码。
4. 写完后用规范里的依赖方向核对本次新增 import。违反则改落点，不放宽规范。

handler、service、repo、infra 各自允许做什么，以规范原文句子为准。

规范没点名、代码里却有的旧路径：新文件仍按规范写。搬迁存量须人明确要求。不要自行把差异写回知识库，除非用户明确要求同步。

## 4. 常见失败 → 处理

| 现象 | 可能原因 | 处理 |
|------|----------|------|
| 落点在目录规范里对不上 | 没读知识库，或用了过期记忆 | 停。重读 §3.1 全文后再落 |
| 新 Go 包路径分包规范里没有 | 没读分包规范，或只记得旧分层 | 停。重读 §3.2 全文后再落 |
| 专页把领域目录放到 handler/service/repo 外面 | 沿用了旧的领域优先目录 | 按 project-overview 的 `projects/<业务>/{handler,service,repo}/<领域>` 落 |
| 只改了 Go 里的 SQL 字符串 | 表结构没进 `sql/` | 同时走 `mysql-schema-applier` |

## 5. 对应位置

- 规范索引：[knowledge-main-index.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/workspace/doc/knowledge/main/knowledge-main-index.md)
- 总体设计：[project-overview.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/workspace/doc/knowledge/main/project-overview.md)
- 目录规范：[directory-structure-spec.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/workspace/doc/knowledge/main/directory-structure-spec.md)
- 分包规范：[code-packaging-spec.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/workspace/doc/knowledge/main/code-packaging-spec.md)
- drama_walker 专页：[code-packaging-spec.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/workspace/doc/knowledge/domain/drama/drama_walker/back_end/code-packaging-spec.md)
- 建表：[mysql-schema-applier/SKILL.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/workspace/agents/skills/mysql-schema-applier/SKILL.md)

## 6. 最小示例

- 输入：「在 baby-journal 加一个成长记录接口」
- 行为：Read 目录规范全文，确认文件落在 `back_end/` → Read 全局分包规范全文 → 确认 `domain/` 下没有 baby-journal 专页 → 按规范的新增代码决策，把 handler / service / repo 写进 `projects/baby-journal/` 的对应层 → 用规范里的依赖方向核对 import。
