---
name: "knowledge-aware"
description: "代码/架构改动前先读 index-knowledge：目录、分包、架构、文件命名读 main；代码规范、接口协议、存储协议、函数流程、Skill 读 base。代码分包、代码规范、函数流程若领域有专页则按领域。工作流读 doc/knowledge/spec-ai-delivery.md。文件名见 spec-file-naming。用户明确要求同步时才更新知识库。Invoke 用于新增/修改代码、阅读代码、或影响架构/接口/协议/领域逻辑时。"
---

# Knowledge Aware（知识库联动）

改代码或读架构前，先读 [index-knowledge.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/workspace/doc/knowledge/index-knowledge.md) 的使用规则，再读对应正文。文件名遵守 [spec-file-naming.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/workspace/doc/knowledge/spec-file-naming.md)。  
当前知识库落点：`../workspace/doc/knowledge/`（与 `futty_golang` 同级的 workspace 仓）；`domain` 下按项目分 `snow_world` / `drama` / `minigame`。项目工作流入口是同目录的 `spec-ai-delivery.md`。  
代码改完**不要**主动输出同步清单；**仅当用户明确要求同步**时才写知识库。

目录与索引规范以 `knowledge-builder` 为准。

---

## 1. 作用与触发时机

| 场景 | 是否必须读知识库 | 是否主动输出同步清单 | 何时写知识库 |
|------|------------------|----------------------|--------------|
| 新增/修改/删除代码 | 是（对应 domain + main） | **否** | 用户明确说同步时 |
| 阅读代码需整体背景 | 是 | 否 | 不写 |
| 改 HTTP 路由/中间件 | 是（base/http-api + domain） | **否** | 用户要求同步时 |
| 改配置/协议/存储/DB | 是（base） | **否** | 用户要求同步时 |
| 新需求开发 | 是（rd/ + 对应 domain） | **否** | 用户要求同步时 |
| 启动/部署/环境 | 是（main） | **否** | 用户要求同步时 |
| 重构目录/分层 | 是（main + base + domain） | **否** | 用户要求同步时 |
| 纯格式/拼写 | 否 | 否 | — |

---

## 2. 前置检查

- [ ] 从 `index-knowledge.md` 的使用规则进入；子目录仍只有 `main` / `domain` / `base`
- [ ] 每层只用一个索引：`index-<母目录路径>.md`（无 `index.md`，无 `路径名-index`）
- [ ] 代码分包、代码规范、函数流程：领域下有对应文件就按领域，没有则按项目级。目录规范与架构规范只读 `main`。接口协议、存储协议、Skill 规范只读 `base`。工作流只读 `doc/knowledge/spec-ai-delivery.md`

---

## 3. 执行流程

### 3.1 加载知识库

**第一步：读索引定位**

1. `workspace/doc/doc-index.md`
2. `workspace/doc/knowledge/index-knowledge.md`
3. `workspace/doc/knowledge/main/index-main.md`
4. `workspace/doc/knowledge/domain/index-domain.md`（再进 snow_world / drama / minigame）
5. `workspace/doc/knowledge/base/index-base.md`
6. 若涉需求：`doc/rd/rd-index.md`
7. 若涉模板：`doc/template/template-index.md`

**第二步：按关键词读正文**

| 关键词/操作 | 位置 |
|-------------|------|
| 作品墙 / snow_world 门户 | `domain/snow_world/`（门户见 `portal/`） |
| 宝宝手账 / baby / 棉花糖 | `domain/snow_world/baby-journal/`（棉花糖见 `cotton-candy.md`；iOS 见同项目下 cotton_candy/snow_baby/fetal_movement） |
| AI 工作台 / Skill / 第二大脑 / 门禁 | `domain/snow_world/ai-workbench/` |
| 数据展示 / material / 素材 / es / kibana / A/B | `domain/snow_world/data-display/` |
| 前沿 / 雷达 / 情报 | `domain/snow_world/frontier-intel/` |
| chat / gemini / llm / router / video / file / cmd / debug | `domain/snow_world/common/` |
| 分发 / 变现 / drama_walker | `domain/drama/drama_walker/`（`front_end/` + `back_end/{user,content,monetize,growth}/`） |
| 配置后台 / 商品模板 / 广告 / 画像 | `domain/drama/drama_operations/` |
| 内容制作 / 短剧台 / 互动小说 / 地图 | `domain/drama/drama_maker/` |
| 分销 | `domain/drama/drama_seller/` |
| gldrama iOS | `domain/drama/gldrama/` |
| 微信小游戏 / 超休闲 / minigame | `domain/minigame/` |
| API / 接口 / /snow/ | `base/spec-http-api.md` |
| MySQL / 表 / DDL | `base/spec-db-schema.md` |
| 配置 / 协议 / 存储 / ES / MQ / 日志 | `base/spec-storage-protocol.md` |
| 整体概念 / 产品线 / 总分层用语 | `main/concepts.md` |
| 架构 / 模块 / 启动 | `main/spec-architecture.md` |
| 项目总览 / 总体设计 | `main/overview-futty.md` |
| 代码分包 / 分层细则 | 领域有 `spec-code-packaging.md` 则按领域；否则 `main/spec-code-packaging.md` |
| 目录落盘规范 | `main/spec-directory-structure.md` |
| 交付门禁 / Delivery CLI / All Passed / Scratch | `doc/knowledge/spec-ai-delivery.md`（领域工作台见 `domain/snow_world/ai-workbench/`） |
| 代码规范 / 函数流程规范 | 先找当前领域目录下的对应文件；没有则读 `base/` 索引里登记的项目级正文 |
| 需求 RDxxx | `doc/rd/<分类>/RDxxx/`（见 `doc/rd/rd-index.md`） |

**第三步：** 读相关代码；知识库与代码冲突时**以代码为准**，写入时再标 ⚠️ 差异。

### 3.2 改代码

基于知识库 + 代码修改。禁止只改知识库不改代码。

### 3.3 改完之后

```
❌ 不要输出「知识库同步清单（待确认）」
❌ 不要主动问「是否同步」
✅ 正常交付代码说明
👉 仅当用户说「同步 / 更新知识库 / 把知识落 doc」时才写入
```

---

## 4. 同步映射（仅用户要求同步时）

### 4.1 接口

| 改动 | 写入 |
|------|------|
| 路由 / handler | `base/spec-http-api.md` + 对应 `domain/<项目>/<主题>/overview-<项目名>.md`；架构章节有变再改 `main/spec-architecture.md` |
| 请求/响应结构 | `base/spec-http-api.md` + 领域数据模型说明 |

### 4.2 领域

| 改动 | 写入 |
|------|------|
| `service` / `projects/<领域>` 等 | `domain/<项目>/<主题>/` 下正文 + **唯一** `index-domain-<项目>-<主题>.md` |
| 领域代码分包 / 领域代码规范 / 领域函数流程 | 写在该领域目录，并登记该领域唯一索引。没有领域文件时不在领域里复制项目级正文 |
| 新增领域 | 先选 `snow_world|drama|minigame`，再建 `<主题>/overview-<主题>.md` + `index-domain-<项目>-<主题>.md`；更新对应项目索引与 `index-domain.md`；**禁止**再写 `index.md` |

### 4.3 base

| 改动 | 写入 |
|------|------|
| conf / 外部依赖 / 日志协议 | `base/spec-storage-protocol.md` |
| MySQL / repo/db | `base/spec-db-schema.md` |
| 项目级代码规范 / 函数流程规范 | `base/` 下新建对应正文，并登记 `index-base.md` |

### 4.4 main

| 改动 | 写入 |
|------|------|
| 整体概念 / 总体设计 / 架构（模块、分层、端口、前端路由） | `main/concepts.md`、`main/spec-architecture.md`、`main/overview-futty.md`，并更新 `index-main.md`。目录落盘不写进 spec-architecture |
| 目录规范 | `main/spec-directory-structure.md`，并更新 `index-main.md` |
| 项目级代码分包 | `main/spec-code-packaging.md`，并更新 `index-main.md` |
| 项目工作流 | `doc/knowledge/spec-ai-delivery.md`，并更新 `index-knowledge.md` |

### 4.5 需求（非 knowledge，同级 rd）

| 动作 | 写入 |
|------|------|
| 新需求 / 改功能 | `doc/rd/` 四件套（走 `rd-workflow`） |

### 4.6 前端

| 动作 | 写入 |
|------|------|
| 新路由 / 页面 | `main/spec-architecture.md` 前端路由 + 对应 domain overview；关联代码写入该领域**唯一路径索引** |

---

## 5. 写入规范

遵守 `knowledge-builder`：

- 知识库**只有** `main` / `domain` / `base`
- 每目录**一个**索引：`index-<母目录路径>.md`（例：`index-domain-snow_world-data-display.md`）
- 禁止知识库内使用裸 `index.md` 作索引
- 子领域未规定 → 以 domain 为准 → 再上溯 main

写入时若发现过时描述，文档顶标注：

```markdown
> ⚠️ 差异标注：最后同步 YYYY-MM-DD：此处 vs 代码
```

---

## 6. 常见失败 → 处理

| 现象 | 处理 |
|------|------|
| 去读 methodology/personal/candidate | 停止；知识库无此三目录，改读 main/domain/base |
| 同步时又创建 `index.md` | 只写 `index-domain-<项目>-<主题>.md` |
| 主动弹同步清单 | 删除该段输出，只交代码说明 |
| 领域规则与 main 模块架构冲突 | 以 main 概念与模块架构为准，改领域文档；细则规范以 base 为准 |

---

## 7. 对应位置

- 本 Skill：[SKILL.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/workspace/agents/skills/knowledge-aware/SKILL.md)
- 构建规范：[knowledge-builder/SKILL.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/workspace/agents/skills/knowledge-builder/SKILL.md)
- 知识库根索引：[index-knowledge.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/workspace/doc/knowledge/index-knowledge.md)
- Skill 构建验证（base）：[spec-skill.md](file:///Users/sweetie/pengbaojiang/code/gosrc/gopath/src/github.com/glstr/workspace/doc/knowledge/base/spec-skill.md)

---

## 8. 最小示例

**「新增 POST /snow/material_post」**

1. 读 `domain/data-display/`（含 `material.md`）、`base/spec-http-api.md`、`main/spec-architecture.md`
2. 改 handler / service / router
3. 只交付代码说明；用户再说「同步」时才更新 `spec-http-api.md`、material 总体设计与 `index-domain-snow_world-data-display.md`
