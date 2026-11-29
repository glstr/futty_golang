# RD008 Skill 管理面板 - 技术设计文档（Tech Design）

> 文档类型：**技术设计文档 (Tech Design)** —— 本文件回答「怎么做、用什么做、有哪些技术风险、如何部署验收」。
> 前置阅读：[requirement.md](./requirement.md)。范围不超过 PRD §2.3。
> 关键词：**Go · React · 文件系统 · validate_skill.sh · Markdown 索引**
> 状态标签：`草稿`

---

## 1. 技术卡片（TL;DR）

| 字段 | 内容 |
|------|------|
| 对应 RD | RD008（PRD 同目录 `requirement.md`） |
| 设计文档名称 | Skill 管理面板技术设计 |
| 技术负责人 | 待定 |
| 创建日期 | 2026-09-26 |
| 版本号 | v0.1 |
| 当前状态 | `草稿` |
| **涉及端** | 后端 Go / 前端 React+TS |
| **涉及存储** | 文件系统（主）。MySQL 仅可选缓存「最近评分结果」（MVP 可用内存/文件旁路 JSON，见 §5） |
| **新增外部依赖** | 无必须新增 go mod / npm 包。前端 Markdown 预览优先复用项目已有方案；若无则用轻量 `react-markdown`（实现时再定，默认先纯 `<pre>` 安全预览） |
| **预估工期** | 后端 3 人日 + 前端 2.5 人日 + 联调测试 0.5 人日 = **合计 6 人日**（MVP，不含 P1） |
| 相关 PR | 开发完成后补 |

⚠️ 技术负责人仍是「待定」。

响应格式以本仓库为准：`error_code`、`error_msg`、`request_id`，业务字段与它们平级。见 `doc/knowledge/base/http-api.md`。

---

## 2. 需求映射（WHAT → HOW）

> 填写说明：与 PRD §4.2 Feature List 一一对应。

| PRD F 编号 | 功能名称 | 对应章节 | 落点 |
|-----------|---------|---------|------|
| F01 | 管理面板入口 | §6.2 | `Navbar.tsx` 或 `Profile.tsx` 入口；`App.tsx` 路由 `/skills` |
| F02 | Skill 列表 | §4.2 API-01、§6.1 | `GET /snow/skill/list`；`pages/SkillAdmin/SkillList.tsx` |
| F03 | Skill 详情 | §4.2 API-02 | `GET /snow/skill/detail`；`SkillDetail.tsx` |
| F04 | 添加 Skill | §4.2 API-03、§7.2 | `POST /snow/skill/create`；`service/skill.go` 写目录+模板+索引 |
| F05 | 删除 Skill | §4.2 API-04、§7.3 | `POST /snow/skill/delete`；删目录+改索引 |
| F06 | Skill 评分 | §4.2 API-05、§7.4 | `POST /snow/skill/validate`；exec `scripts/validate_skill.sh` + JSON 解析 |
| F07 | 优化建议 | §4.2 API-05 同响应 / API-06 | 服务端按 `check_id` 映射建议表；前端 `OptimizePanel.tsx` |
| F08 | 在线编辑（P1） | §4.2 API-07 | `POST /snow/skill/update` |
| F09 | L2 评估集（P1） | §5.2 | 旁路 `eval.json` 或表 `skill_eval_case` |
| F10 | 应用建议（P1） | API-08 | 服务端生成 patch，确认后写 `SKILL.md` |

---

## 3. 整体架构

### 3.1 系统分层

```
前端 snow_world
  /skills  SkillAdmin
    ├─ List / Detail / CreateForm / OptimizePanel
    └─ 调用 /snow/skill/*
              │
              ▼
HTTPServer Gin :8882
  middleware.RequireLogin（写 + 读均要登录，MVP 统一）
  handler/skill.go
              │
              ▼
service/skill.go
  ├─ 扫描 doc/.agent/skills/
  ├─ 读写 SKILL.md（frontmatter 解析）
  ├─ 更新 agent-skills-index.md
  ├─ 调用 scripts/validate_skill.sh
  └─ 建议映射表（代码内常量）
              │
              ▼
文件系统（项目根相对路径）
  doc/.agent/skills/<name>/SKILL.md
  doc/.agent/skills/agent-skills-index.md
  .trae/skills → 软链（只读校验，禁止写入实体文件）
  scripts/validate_skill.sh
```

### 3.2 选型

| # | 选型点 | 备选 | 采用 | 理由 |
|---|--------|------|------|------|
| 1 | Skill 主存储 | MySQL 镜像全量正文 | **文件系统为真相源** | 与 TRAE/Cursor 读取路径一致；避免双写漂移 |
| 2 | 评分实现 | 重写 Go 版校验 | **复用 `validate_skill.sh` + 增加 `--json` 输出** | 与规范单一实现；避免两套规则 |
| 3 | 索引更新 | 正则盲替换 | **行级解析清单表 + 树形区块追加/删除，失败则整单失败** | 降低损坏 `agent-skills-index.md` 风险 |
| 4 | 最近评分缓存 | 无缓存每次全跑 | **MVP：评分结果写旁路 `doc/.agent/skills/<name>/.score.json`（可选，gitignore）或进程内缓存；列表可「懒评分」** | 列表首屏不被脚本拖死 |
| 5 | Markdown 预览 | 引入重型编辑器 | **MVP：只读 `<pre>` + 基础转义；P1 再上编辑器** | 降依赖、防 XSS |
| 6 | 鉴权 | 匿名只读 | **MVP 全部接口 RequireLogin** | PRD：内部治理工具 |

### 3.3 路径与安全硬约束

1. 配置 `SkillRoot = filepath.Join(projectRoot, "doc/.agent/skills")`。
2. 所有 `name` 先过 kebab-case 正则，再 `filepath.Join(SkillRoot, name)`，再 `filepath.Abs` + 前缀检查必须仍在 SkillRoot 下。
3. 禁止对 `.trae/skills` 做 `Write`/`Mkdir`/`Remove`；仅 `Read`/`Lstat` 做穿透校验。
4. `create`/`delete`/`validate` 加互斥锁（进程内 `sync.Mutex` 按 name，全局索引写用一把 `indexMu`）。

---

## 4. 接口设计（HTTP API）

路径前缀 `/snow/skill/`。统一响应：

```json
{
  "error_code": 0,
  "error_msg": "success",
  "request_id": 123
}
```

| error_code | 何时 |
|------------|------|
| 0 | 成功 |
| 400 | 参数非法（name 格式、缺 description） |
| 401 | 未登录 |
| 404 | Skill 不存在 |
| 409 | 重名 / 索引冲突 |
| 500 | 脚本失败、磁盘 IO、索引解析失败 |
| 504 | 评分超时 |

### 4.1 接口总表

| 编号 | 方法 | 路径 | 登录 | 对应 F | 说明 |
|------|------|------|------|-------|------|
| API-01 | GET | `/snow/skill/list` | 要 | F02 | 列表；可选 `q` 搜索 |
| API-02 | GET | `/snow/skill/detail` | 要 | F03 | `?name=`；含正文与最近评分 |
| API-03 | POST | `/snow/skill/create` | 要 | F04 | 创建骨架 + 更新索引 |
| API-04 | POST | `/snow/skill/delete` | 要 | F05 | 删目录 + 更新索引 |
| API-05 | POST | `/snow/skill/validate` | 要 | F06/F07 | `name` 或 `all`；返回分项+建议 |
| API-06 | GET | `/snow/skill/optimize_hints` | 要 | F07 | 可选：仅取建议字典；MVP 可并进 API-05 |
| API-07 | POST | `/snow/skill/update` | 要 | F08 P1 | 更新整份 SKILL.md 正文 |
| API-08 | POST | `/snow/skill/apply_hint` | 要 | F10 | 应用单条可安全建议并写回 |
| API-09 | GET | `/snow/skill/eval` | 要 | F09 | `?name=` 读取 L2 评估集与命中率 |
| API-10 | POST | `/snow/skill/eval/save` | 要 | F09 | 保存 TP/TN 与勾选结果 |
| API-11 | POST | `/snow/skill/eval/seed` | 要 | F09 | 补齐 ≥10 TP + ≥10 TN 骨架样例 |

### 4.2 关键请求/响应

#### API-01 列表项

```json
{
  "error_code": 0,
  "error_msg": "success",
  "request_id": 1,
  "skills": [
    {
      "name": "local-deployer",
      "title": "本地部署与启动全栈服务",
      "description": "在本地部署和启动…",
      "has_skill_md": true,
      "symlink_ok": true,
      "grade": "A+",
      "l0_pass": 12,
      "l0_total": 12,
      "l1_pass": 8,
      "l1_total": 8,
      "scored_at": 1727337600000,
      "mtime_ms": 1727330000000
    }
  ]
}
```

未评分时 `grade` 为 `""`，分数字段为 0，`scored_at` 为 0。

#### API-03 创建

请求：

```json
{
  "name": "report-exporter",
  "title": "报表导出助手",
  "description": "按规范导出项目报表。Invoke when user asks to export report or generate CSV/PDF report.",
  "force_weak_description": false
}
```

成功返回 `skill` 摘要（同列表项）。`force_weak_description=true` 时允许缺 When（PRD 默认前端不勾选）。

#### API-04 删除

请求：`{ "name": "report-exporter", "confirm": true }`。`confirm` 必须为 true。

#### API-05 评分

请求：`{ "name": "local-deployer" }` 或 `{ "name": "all" }`。

成功：

```json
{
  "error_code": 0,
  "error_msg": "success",
  "request_id": 1,
  "results": [
    {
      "name": "local-deployer",
      "grade": "A+",
      "l0_pass": 12,
      "l0_total": 12,
      "l1_pass": 8,
      "l1_total": 8,
      "checks": [
        {
          "id": "L0-7",
          "level": "L0",
          "status": "pass",
          "message": "description 含双要素"
        }
      ],
      "hints": [
        {
          "check_id": "L1-6",
          "severity": "warn",
          "title": "建议补常见失败映射表",
          "suggestion": "在正文增加「现象 / 原因 / 处理」三列表，至少 3 行",
          "example": "| 端口占用 | 旧进程 | lsof -i :8882 → kill |",
          "doc_anchor": "skill-build-and-validate.md §5.0 L1"
        }
      ],
      "raw_exit_code": 0
    }
  ]
}
```

---

## 5. 数据模型

### 5.1 文件系统约定（主）

```
doc/.agent/skills/
├── agent-skills-index.md
├── <skill-name>/
│   ├── SKILL.md
│   ├── .score.json          # 可选，gitignore
│   ├── .eval.json           # L2 评估集，gitignore
│   ├── references/          # 可选
│   └── scripts/             # 可选
```

`.eval.json` 示例：

```json
{
  "tp": [{"query": "帮我启动本地服务", "actual_hit": true}],
  "tn": [{"query": "今天天气怎么样", "actual_hit": false}],
  "updated_at": 1727337600000
}
```

`.score.json` 示例：

```json
{
  "grade": "A",
  "l0_pass": 12,
  "l0_total": 12,
  "l1_pass": 7,
  "l1_total": 8,
  "scored_at": 1727337600000,
  "checks": []
}
```

### 5.2 P1 可选 MySQL（本 MVP 不建表）

若后续要做跨机器评分历史：

| 表 | 用途 |
|----|------|
| `skill_score_history` | name + 分数 + 原始 JSON + created_at |
| `skill_eval_case` | TP/TN query 文本与人工命中标记 |

MVP **不**引入这两张表。

### 5.3 Frontmatter 解析

用简单行解析即可（与脚本逻辑对齐）：

- 文件必须以 `---` 开头；
- 下一 `---` 前为 YAML 区；
- 取 `name`、`description` 键。

不引入完整 YAML 库也可；若已有依赖可复用。

---

## 6. 前后端落点

### 6.1 后端（新增/修改）

| 动作 | 路径 |
|------|------|
| 新增/演进 | `service/skill/`（含 `skill_optimize_eval.go`） |
| 新增/演进 | `handler/skill/` |
| 修改 | `httpserver/router.go`（注册 `/snow/skill/*`，含 apply_hint / eval） |
| 修改 | `httpserver/controller/views/errcode.go`（如需专用错误文案） |
| 修改 | `scripts/validate_skill.sh`（增加 `--json` 稳定输出，见 §7.4） |
| 可选 | `service/skill_test.go`、`service/skill_index.go`（索引读写拆分） |

### 6.2 前端（新增/修改）

| 动作 | 路径 |
|------|------|
| 新增目录 | `front_end/snow_world/src/pages/SkillAdmin/` |
| 新增 | `SkillList.tsx` / `SkillDetail.tsx` / `SkillCreateForm.tsx` / `OptimizePanel.tsx` / `SkillAdmin.css` |
| 修改 | `App.tsx` 增加 Route `/skills` |
| 修改 | `Navbar.tsx` 或 `Profile.tsx` 入口 |
| 修改 | `config/api.ts` / `api.config.ts` 增加 skill API helper |

视觉：沿用站内现有管理页风格（参考 `Pay/ProductAdmin`、Account 等），不做独立营销落地页。

---

## 7. 关键技术细节

### 7.1 Handler 模板

沿用项目惯例：`ctx := context.GetContext()` → `defer` 日志与 `PutContext` → `views.GetErrInfoFromErr`。

### 7.2 创建流程（F04）

1. 校验 name / description；
2. `indexMu.Lock()`；
3. 若目录存在 → 409；
4. `mkdir` + 写 `SKILL.md`（来自 `doc/template/skill-template.md` 替换占位）；
5. 解析并更新 `agent-skills-index.md`（树 + 表格追加一行，# 递增）；
6. `Lstat` 校验 `.trae/skills/<name>` 可通过软链看见（软链是目录级，新建子目录应立刻可见）；
7. Unlock；返回摘要。

任一步失败：若已 mkdir，尝试 `RemoveAll` 回滚；索引未写成功则不留半截。

### 7.3 删除流程（F05）

1. 校验 name；`confirm==true`；
2. `indexMu.Lock()`；
3. 先在内存生成「删除后索引」全文并校验仍含标题与表头；
4. `RemoveAll(SkillRoot/name)`；
5. 写回索引；
6. Unlock。

若第 5 步失败：返回 500，并在 `error_msg` 提示「目录可能已删，请手动检查索引」（运维兜底）。

### 7.4 评分：`validate_skill.sh --json`

在现有脚本增加可选参数：

```bash
./scripts/validate_skill.sh <name|all> [--json]
```

`--json` 时 stdout **最后一行**（或独占 stdout）为 JSON，人类彩色日志走 stderr。后端只解析 JSON：

```json
{
  "skills": [
    {
      "name": "local-deployer",
      "l0_pass": 12,
      "l0_total": 12,
      "l1_pass": 8,
      "l1_total": 8,
      "checks": [{"id":"L0-1","status":"pass","message":"..."}],
      "exit_code": 0
    }
  ]
}
```

等级在 Go 侧按 PRD §5.4 计算，便于单测。

执行：`exec.CommandContext(ctx, "bash", script, name, "--json")`，`Dir=projectRoot`，超时 30s。

### 7.5 优化建议引擎

`map[string]HintTemplate`，key=`check_id` 或 `status+message` 归一化后的规则。未知 FAIL → 通用建议：「对照 skill-build-and-validate.md §5.0 逐项修复」。

### 7.6 技术风险

| # | 风险 | 应对 |
|---|------|------|
| 1 | 索引 Markdown 被人工改乱 | 解析失败直接 500，不做猜测写入；提供 `POST /snow/skill/reindex` 可作 P2 |
| 2 | 脚本输出不稳 | 锁定 `--json` 契约 + 单测用 fixture |
| 3 | 并发增删同一 name | per-name + index 锁 |
| 4 | XSS（详情渲染 Markdown） | MVP 纯文本预览；P1 用消毒渲染 |
| 5 | 路径穿越 | kebab 白名单 + Abs 前缀校验 |

---

## 8. 测试方案

| 层 | 内容 |
|----|------|
| Go 单测 | name 校验；路径前缀；等级计算；索引追加/删除用临时目录 fixture |
| 脚本 | `validate_skill.sh local-deployer --json` 可被 `jq` 解析 |
| 接口 | 登录态 create→list→validate→delete 冒烟 |
| 前端 | 表单非法 name 拦截；删除二次确认；评分结果与 hints 渲染 |
| 回归 | AC-REG-01～03；未改动的 Skill 仍 A 档 |

---

## 9. 部署发布回滚

1. 合并 PR；后端二进制与前端同发。
2. 确认运行用户对 `doc/.agent/skills` 有写权限（本地开发默认有）。
3. 回滚：回退代码即可；若已误删 Skill，从 git 恢复 `doc/.agent/skills/`。
4. 配置：可增加 `skill.root`（默认相对项目根），写入 `conf`/`global.GConfig`（可选，MVP 硬编码相对路径也可）。

无需新 Docker 服务、无新端口。

---

## 10. 监控与日志

- `logger.Notice` 记录：create/delete/validate 的 name、耗时、exit_code。
- validate 超时打 Warning。
- 不打 SKILL.md 全文（防日志膨胀）；可打 hash 或行数。

---

## 11. 任务拆解（人日）

| 任务 | 人日 | 说明 |
|------|------|------|
| validate_skill.sh `--json` + 契约单测 | 0.5 | |
| service/skill.go 列表/详情/路径安全 | 0.5 | |
| create/delete + 索引读写 | 1.0 | |
| validate + hints 映射 | 0.5 | |
| handler + router | 0.5 | |
| 前端列表/详情/表单/建议面板 | 2.0 | |
| 入口与联调 AC | 1.0 | |
| **合计** | **6.0** | MVP |

P1（F08～F10）另估 3 人日，不计入本表。

---

## 12. 链接索引 + 变更记录

| 类型 | 链接 |
|------|------|
| PRD | [requirement.md](./requirement.md) |
| 规范 | [skill-build-and-validate.md](../../knowledge/base/skill-build-and-validate.md) |
| 脚本 | [validate_skill.sh](../../../scripts/validate_skill.sh) |
| 工厂 Skill | [skill-factory/SKILL.md](../../.agent/skills/skill-factory/SKILL.md) |
| HTTP 约定 | [http-api.md](../../knowledge/base/http-api.md) |

| 日期 | 版本 | 修改人 | 变更说明 |
|------|------|--------|----------|
| 2026-09-26 | v0.1 | 待定 | 初始完整 Tech Design：文件真相源 + 脚本 JSON + 管理 API + 前端面板 |
