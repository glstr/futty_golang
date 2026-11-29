# RD026 AI Coding 全流程工作台 — 技术设计

> 前置：同目录 [requirement.md](./requirement.md)。范围不超出 PRD §2.3。  
> **相对飞书 TD 的硬覆盖**：门禁真相源为 **TypeScript CLI**（`scripts/delivery_workflow/`），不再使用 `delivery_workflow.sh`。页面服务仍为 Go。

---

## 1. 技术卡片

| 字段 | 内容 |
|------|------|
| 对应 RD | RD026 |
| 设计文档名称 | AI Coding 全流程工作台 |
| 技术负责人 | 自用 |
| 创建日期 | 2026-11-14 |
| 版本号 | v0.1 |
| 当前状态 | `草稿` |
| 涉及端 | ☑️ 后端 Go / ☑️ 前端 React+TS / ☑️ TypeScript CLI |
| 涉及存储 | ☐ MySQL（MVP 不进库）/ 真源 `doc/rd` + git |
| 预估工期 | 对齐 PRD §8 M0～M5 |

---

## 2. 需求映射（WHAT → HOW）

| PRD F | 功能名称 | 方案章节 | 前后端落点 |
|-------|----------|----------|------------|
| F01 | 七段顺序门禁 | §4 §5 | `scripts/delivery_workflow/src/` |
| F02 | 需求文档门禁 | §5.1 | 同上 evaluate |
| F03 | 技术文档门禁 | §5.1 | 同上 |
| F04 | 执行方案门禁 | §5.1 | progress 分组检查 |
| F05 | 代码门禁 | §5.1 §5.2 | `workflow.env` code= |
| F06 | 代码评审门禁 | §5.2 | `cr.json` / `cr=` / `cr_skip` |
| F07 | 自动化测试门禁 | §5.2 | `test=` |
| F08 | 部署就绪门禁 | §5.2 | `release=`；文案「就绪检查」 |
| F09 | 交互工作台 | §6.1 | `front_end/.../AICodingWorkflow/` |
| F10 | 项目管理页 | §6.2 | `front_end/.../AICodingProjects/` |
| F11 | 查询与门禁 API | §3 §4 | `back_end/projects/ai-workbench/` |
| F12 | 流程 CLI 与 Skill | §5 §7 | `scripts/delivery_workflow/` + `doc/.agent/skills/delivery-workflow/` |

---

## 3. 整体架构

```mermaid
flowchart LR
  FE1["/ai-coding"] --> API[aicoding handler]
  FE2["/ai-coding/projects"] --> API
  API --> Svc[delivery Go service]
  Svc --> RD[doc/rd]
  Svc --> TS["scripts/delivery_workflow TS CLI"]
  TS --> RD
  Skills[delivery-workflow Skill] -.-> TS
```

| 路径 | 职责 |
|------|------|
| `doc/rd/RD*/` | 文档真源 + `workflow.env` + 可选 `cr.json` |
| `scripts/delivery_workflow/` | 七段判定 / next / status / self-test（JSON 输出） |
| `back_end/projects/ai-workbench/` | list/detail/stats/gate API；exec 调 CLI |
| `front_end/.../AICodingWorkflow` + `AICodingProjects` | 交互台 + 项目管理 |
| `rd-workflow` / `delivery-workflow` | Agent 写文档与跑门禁 |

分层：handler 转协议 → service 编排 → 读仓 / 调 CLI。遵守 `backend-layering`。

---

## 4. 接口

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/snow/delivery/list` | `workflow[]` + 列表摘要（七段） |
| GET | `/snow/delivery/detail?id=` | 详情；可选兼容 `run=1`，推荐改用 POST |
| GET | `/snow/delivery/projects/stats` | 各阶段卡住计数 |
| POST | `/snow/delivery/gate/run` | body `{ "id": "RDxxx-name" }`；跑 CLI status |

列表/静态详情：不执行 test/release/cr 命令。  
`POST gate/run`：调用 TS CLI，解析 JSON 回填 stages / next_action / gate_raw。

响应扩展：`cr_status`、`cr_detail`、部署文案字段；`workflow` 固定七段名来自 CLI 常量（Go 与 CLI 共用同一名单字符串，以 CLI `--print-stages` 或 JSON 内 `workflow` 字段为准）。

---

## 5. TypeScript 流程 CLI

### 5.1 落点与命令

```
scripts/delivery_workflow/
  package.json
  tsconfig.json
  src/cli.ts
  src/evaluate.ts
  src/self_test.ts
  src/types.ts
```

入口（仓库根）：

```bash
npx --yes tsx scripts/delivery_workflow/src/cli.ts status <需求目录>
npx --yes tsx scripts/delivery_workflow/src/cli.ts next <需求目录>
npx --yes tsx scripts/delivery_workflow/src/cli.ts self-test
```

也可：`node --import tsx` 或先 `npm run build` 后 `node dist/cli.js`。

全部通过退出 0，否则退出 2。stdout 主输出为 JSON：

```json
{
  "workflow": ["需求文档","技术文档","执行方案","代码","代码评审","自动化测试","部署"],
  "dir": "doc/rd/...",
  "stages": [{"name":"...","state":"通过|未通过|未开始","reason":"..."}],
  "next_action": "...",
  "all_passed": false
}
```

人类可读摘要可打到 stderr；Go 解析 stdout JSON。

### 5.2 判定规则

1. **需求文档**：存在 requirement.md；含「验收」；至少一处 `F\d{2,}`  
2. **技术文档**：tech-design.md 覆盖 requirement 全部 F  
3. **执行方案**：progress.md 存在；对每个 F，正文出现该 F，且存在至少一条 `- [ ]` 或 `- [x]` 任务行（分组标题含 F 亦可）  
4. **代码**：workflow.env 全部 `code=` 路径相对仓库根存在  
5. **代码评审**：`cr_skip=1` → 通过（已跳过）；否则 `cr.json` 的 `status==="approved"`，或执行 `cr=` 退出 0；皆无则未通过  
6. **自动化测试**：执行 `test=`（仓库根 shell）；静态模式标「已配置（未执行）」  
7. **部署**：执行 `release=`；输出/reason 标明「就绪检查」；静态同理  

前段 blocked 时后续一律「未开始」。

### 5.3 workflow.env 示例（本 RD）

见同目录 `workflow.env`。

`cr.json` 示例：`{"status":"approved","pr_url":"","note":"manual"}`。

### 5.4 self-test

临时目录构造：缺需求、缺验收、缺 F、缺 Tech、漏 F、缺 progress 分组、缺代码、CR 未批、test 失败、全部通过；断言退出码与阶段状态。不读取 RD026 自己的 env，避免自调用。

### 5.5 移除 bash

删除 `scripts/delivery_workflow.sh`；全仓引用改为 TS CLI。

---

## 6. 前端

### 6.1 `/ai-coding`（F09）

- 七段流程条；`?id=` 深链  
- 下一动作 +「跑门禁」→ `POST /snow/delivery/gate/run`  
- 文档只读；证据区：CR / gate_raw / 部署说明  
- 无「一键生产」按钮  

### 6.2 `/ai-coding/projects`（F10）

- 列表：编号、标题、阶段、进度比  
- 看板：七列；拖拽仅前端筛选/列视图，不写回服务器状态  
- 统计：调用 stats；数字与 list 一致  
- 下钻：`/ai-coding?id=`  

### 6.3 客户端

`api.ts` / `api.config.ts`：stats、gateRun；detail 保留兼容。

---

## 7. Skills

| Skill | 变更 |
|-------|------|
| `delivery-workflow` | 五段→七段；命令改 TS CLI；样例改 RD026 |
| `rd-workflow` | 无强制改；新需求仍走其开目录流程 |

---

## 8. 存量兼容

- 其他 RD 无 `cr=` / `cr.json`：完整门禁在 CR 段失败。允许在其 `workflow.env` 加 `cr_skip=1` 过渡。  
- 本 RD（RD026）不得使用 `cr_skip`；须提供 `cr.json` 或 `cr=`。

---

## 9. 风险

| 风险 | 对策 |
|------|------|
| Node/tsx 不在 PATH | Go 优先 `npx tsx`；文档要求 Node ≥ 18 |
| JSON 解析失败 | 回退展示 gate_raw 原文 |
| progress 格式乱 | 放宽：F 出现 + 任意勾选行 |

### 9.1 历史 RD 全量门禁复盘（2026-11-17）

对 `doc/rd/RD*` 跑完整七段后发现并处理的流程问题：

| # | 问题 | 影响 | 处理 |
|---|------|------|------|
| W1 | `workflow.env` 仍写旧路径 `back_end/service|repo|application/httpserver/...` | 代码段失败 | 映射到 `back_end/projects/...` 与 `application/snow_world`；脚本 `repair_legacy_rds.ts` |
| W2 | `test=` 写成 `go test ./projects/<pkg>/`（父目录无 `.go`） | 自动化测试段失败 | 必须指向叶子包（如 `./projects/drama_maker/service/novel/`） |
| W3 | `test -f <目录>` | 目录存在仍失败 | 改为 `test -e` |
| W4 | progress 未按 F 建 `##` 分组标题 | 执行方案段失败 | 历史补齐分组；标题须含 `Fxx` |
| W5 | 早期 RD 缺「验收」/ F 编号 | 需求文档段失败 | 补验收节与最小 F 列表 |

存量 CR：统一 `cr_skip=1`（本 RD026 除外，仍用 `cr.json`）。

---

## 10. 测试计划

- CLI `self-test`  
- Go：`go test ./back_end/projects/ai-workbench/...`（断言含 RD026，不含 RD013/016）  
- 手工：工作台跑门禁、projects 拖拽不过关  

---

## 11. 任务拆解

| 任务 | 交付物 | 对应 progress |
|------|--------|----------------|
| T1 | RD026 文档 + 删旧 RD + rd-index | D1～D3 |
| T2 | TS CLI 七段 + self-test | C1～C3 |
| T3 | Go 七段静态 + exec CLI + stats + gate/run | B1～B4 |
| T4 | 工作台 UI | F9 |
| T5 | projects 页 | F10 |
| T6 | Skill 更新 | S1 |
| T7 | cr.json + 部署文案 | F6 / F8 |

---

## 12. 参考

- 飞书 TD：https://m17ztitv4v8.feishu.cn/wiki/BSXYwqu8KieXRhkWhmkc8Yinncg  

---

## 变更记录

| 日期 | 版本 | 修改人 | 变更说明 |
|------|------|--------|----------|
| 2026-11-14 | v0.1 | 自用 | 初始；门禁 bash→TypeScript；承接飞书七段 |
