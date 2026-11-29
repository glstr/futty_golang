# RD022 A/B 实验平台 - 技术设计文档

> 文档类型：**技术设计 (Tech Design)**  
> 对应 PRD：[requirement.md](./requirement.md)  
> 状态：`草稿`

---

## 1. 技术卡片（TL;DR）

| 字段 | 内容 |
|------|------|
| 对应 RD | RD022 |
| 文档名 | A/B 实验平台技术设计 |
| 技术负责人 | 待定 |
| 日期 | 2026-10-18 |
| 版本 | v0.1 |
| 一句话方案 | MySQL 存层/实验/白名单/事件；Go service 做层内互斥哈希分流；`/snow/ab/*` HTTP + snow_world `/ab` 管理页 |
| 主要技术栈 | Go + Gin + MySQL；React + TS |

---

## 2. 需求映射（WHAT → HOW）

| PRD F | 功能名称 | 技术方案章节 | 前后端落点 |
|-------|----------|--------------|------------|
| F01 | 实验层管理 | §4.1 §5 | `repo/abtest` + `service/abtest` + `handler/abtest` + `/ab` 页「层」Tab |
| F02 | 编程实验配置 | §4.2 §5 | 同上，实验 CRUD；versions JSON 列 |
| F03 | 白名单 | §4.3 §5 | `ab_whitelist` 表 + API |
| F04 | 分流接口 | §4.4 §7 | `POST /snow/ab/assign` |
| F05 | 互斥与正交 | §7 | `service/abtest/assign.go` 哈希与层内切段 |
| F06 | 生命周期 | §4.2 | `status` 字段状态机 |
| F07 | 曝光与指标 | §4.5 | `ab_event` 表 + track API |
| F08 | 实验报告 | §4.6 | `GET /snow/ab/report` 聚合 |
| F09 | 管理 UI | §6 | `front_end/snow_world/src/pages/ABTest/` |
| F10 | 简易受众 | §4.2 §7 | `audience_json` 键值匹配 |
| F11 | 实验 SDK | §6.1 §4.4 §4.5 | Go：`back_end/repo/rpc/abtestsdk/`；TS：`front_end/snow_world/src/sdk/abtest/`；封装 assign/track |

---

## 3. 整体架构

```text
浏览器 /ab 管理页
    │ HTTPS
    ▼
handler/abtest  ──► service/abtest ──► repo/abtest ──► MySQL
                         │
                         ├─ Assign（哈希 + 白名单 + 受众）
                         └─ Track / Report
业务方（推荐/收银台等，后续接入）
    └── POST /snow/ab/assign + track
```

依赖方向遵守 backend-layering：handler → service → repo。

---

## 4. 接口设计（HTTP API）

前缀：`/snow/ab`，挂 `open` 组（与广告页一致）。统一响应：`error_code` / `error_msg` / `request_id`。

### 4.1 实验层 F01

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/snow/ab/layer/list` | 列表 |
| POST | `/snow/ab/layer/save` | 创建/更新（更新不可改 salt） |
| POST | `/snow/ab/layer/delete` | 软删，层下有实验则失败 |

`save` body：`{ id?, key, name, salt, description }`。创建时 `key`/`salt` 必填。

### 4.2 实验 F02 / F06 / F10

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/snow/ab/experiment/list` | 可选 `layer_key` |
| GET | `/snow/ab/experiment/detail?key=` | 详情含 versions、audience |
| POST | `/snow/ab/experiment/save` | 草稿/调试可改全量；运行中仅允许改白名单相关走单独接口 |
| POST | `/snow/ab/experiment/status` | `{ key, status }` |

`versions`：`[{ key, name, is_control, weight, params }]`  
`audience`：`{ "country": "US" }` 空对象或省略表示全量。  
`status`：`draft` | `debug` | `running` | `paused` | `ended`。

允许迁移：

```text
draft → debug | running
debug → running | draft | ended
running → paused | ended
paused → running | ended
ended → （终态）
```

### 4.3 白名单 F03

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/snow/ab/whitelist/list?experiment_key=` | 列表 |
| POST | `/snow/ab/whitelist/save` | `{ experiment_key, decision_id, variant_key }` |
| POST | `/snow/ab/whitelist/delete` | `{ experiment_key, decision_id }` |

### 4.4 分流 F04

`POST /snow/ab/assign`

```json
{
  "decision_id": "user_123",
  "attrs": { "country": "US" },
  "experiment_keys": ["demo_cta"],
  "auto_expose": true
}
```

- `experiment_keys` 空：评估所有 running（及白名单命中的 debug）。  
- `auto_expose=true`：命中时写 exposure。

响应：

```json
{
  "error_code": 0,
  "decision_id": "user_123",
  "assignments": [
    {
      "experiment_key": "demo_cta",
      "variant_key": "treatment",
      "params": { "text": "立即体验" },
      "from_whitelist": false,
      "layer_key": "default"
    }
  ]
}
```

未命中任何实验时 `assignments` 为空数组。

### 4.5 事件 F07

`POST /snow/ab/track`

```json
{
  "decision_id": "user_123",
  "experiment_key": "demo_cta",
  "variant_key": "treatment",
  "event_type": "exposure",
  "metric_key": "",
  "value": 1
}
```

`event_type`：`exposure` | `metric`。metric 时 `metric_key` 必填。

### 4.6 报告 F08

`GET /snow/ab/report?experiment_key=demo_cta`

```json
{
  "experiment_key": "demo_cta",
  "variants": [
    {
      "variant_key": "control",
      "exposures": 100,
      "metrics": { "click_cta": 12 },
      "conversion": { "click_cta": 0.12 }
    }
  ],
  "note": "本报告仅汇总计数与转化率，未做显著性检验"
}
```

### 4.7 种子

`POST /snow/ab/seed`：幂等创建 `default` 层与 `demo_cta` 实验（debug）。

---

## 5. 数据模型

字符集 utf8mb3；时间 BIGINT ms；软删 status + deleted_at。

### 5.1 `ab_layer`

| 列 | 类型 | 说明 |
|----|------|------|
| id | BIGINT UNSIGNED AI | PK |
| layer_key | VARCHAR(64) | 唯一（未删） |
| name | VARCHAR(80) | |
| salt | VARCHAR(64) | 分流盐 |
| description | VARCHAR(255) | |
| status / deleted_at / created_at / updated_at | | 惯例 |

### 5.2 `ab_experiment`

| 列 | 类型 | 说明 |
|----|------|------|
| id | BIGINT UNSIGNED AI | |
| experiment_key | VARCHAR(64) | 唯一 |
| name | VARCHAR(80) | |
| layer_key | VARCHAR(64) | |
| traffic_percent | INT UNSIGNED | 1–100 |
| status | VARCHAR(16) | |
| versions_json | TEXT | 版本数组 |
| audience_json | TEXT | 受众，默认 `{}` |
| status/deleted_at/created_at/updated_at | | |

### 5.3 `ab_whitelist`

| 列 | 说明 |
|----|------|
| experiment_key + decision_id | 唯一（未删） |
| variant_key | |

### 5.4 `ab_event`

| 列 | 说明 |
|----|------|
| decision_id / experiment_key / variant_key | |
| event_type | exposure / metric |
| metric_key | exposure 时为空串 |
| value | 默认 1 |
| created_at | 索引 (experiment_key, event_type, created_at) |

---

## 6. 前后端模块落点

| 模块 | 路径 |
|------|------|
| repo | `back_end/repo/abtest/` |
| service | `back_end/service/abtest/`（`service.go` `assign.go` `seed.go`） |
| handler | `back_end/application/httpserver/controller/handler/abtest/` |
| router | `back_end/application/httpserver/router.go` |
| schema | `application/initschema/app.go` + `actions/httpserver.go` InitSchema |
| 前端页 | `front_end/snow_world/src/pages/ABTest/ABTest.tsx` + css |
| 路由入口 | `App.tsx` `/ab`；`Navbar` 「实验」 |
| 单测 | `back_end/service/abtest/assign_test.go` |
| Go SDK | `back_end/repo/rpc/abtestsdk/`（HTTP 客户端，不依赖 service 层） |
| TS SDK | `front_end/snow_world/src/sdk/abtest/` |

### 6.1 实验 SDK（F11）

Go：

```go
cli := abtestsdk.New(abtestsdk.Config{BaseURL: "http://127.0.0.1:8882"})
res, err := cli.Assign(ctx, abtestsdk.AssignInput{
  DecisionID: "u1", ExperimentKeys: []string{"demo_cta"}, AutoExpose: true,
})
v, ok, err := cli.GetVariant(ctx, "u1", "demo_cta", nil)
err = cli.TrackExposure(ctx, "u1", "demo_cta", "treatment")
err = cli.TrackMetric(ctx, "u1", "demo_cta", "treatment", "click_cta", 1)
```

TS：

```ts
const ab = createAbClient({ baseURL: apiConfig.baseURL })
const { assignments } = await ab.assign({ decisionId, experimentKeys: ['demo_cta'], autoExpose: true })
const hit = await ab.getVariant(decisionId, 'demo_cta')
await ab.trackExposure({ decisionId, experimentKey, variantKey })
await ab.trackMetric({ decisionId, experimentKey, variantKey, metricKey: 'click_cta' })
```

错误：服务端 `error_code != 0` 时 SDK 返回含 `error_msg` 的错误，不抛裸 HTTP 状态（与现有统一响应一致）。  
单测：Go 用 `httptest` mock `/snow/ab/assign`、`/snow/ab/track`。

---

## 7. 关键技术细节与风险

### 7.1 哈希

```text
h = FNV-1a-64( decision_id + "|" + layer.salt )
bucket = h % 10000   // [0, 9999]
```

同层实验按 `id` 升序排列，累计占用：

```text
cursor = 0
for exp in layer.running:
  width = traffic_percent * 100   // 百分数 → 万分桶
  if bucket ∈ [cursor, cursor+width): 进入该实验
    再按 versions weight 在 width 内二次切分
  cursor += width
  if cursor >= 10000: break
```

跨层：每层独立 salt，互不共享 cursor → 正交。

### 7.2 风险

| 风险 | 处理 |
|------|------|
| traffic 之和超过 100% | 超出部分截断，靠后实验分不到流量；save 时校验同层 running+本实验合计 ≤ 100 |
| versions_json 损坏 | 读失败返回参数错误，不进组 |
| 报告无显著性 | UI 固定文案 |

---

## 8. 测试方案

| 类型 | 内容 |
|------|------|
| 单测 | 白名单优先；同层互斥；跨层可双命中；稳态；受众过滤 |
| 接口 | seed → assign → track → report |
| UI | `/ab` 建层、试分流 |

---

## 9. 部署 & 发布

- 表随 `snow` 启动 InitSchema 与 `init-mysql-schema --only ab`。  
- 前端随 Vite 发布，无独立服务。

---

## 10. 监控 & 报警

本期：接口错误打 Notice 日志。无独立报警。

---

## 11. 任务拆解

| 任务 | 交付物 | 对应 progress |
|------|--------|---------------|
| T1 表与 repo | DDL + CRUD | A1–A4 |
| T2 分流与单测 | assign + test | B1–B4 |
| T3 HTTP | handler + router | C1–C7 |
| T4 种子与 schema 挂载 | seed + InitSchema | D1 |
| T5 前端 | `/ab` 页 | E1–E3 |
| T6 自测勾选 | curl + progress | F1 |
| T7 实验 SDK | Go + TS 客户端 + 单测；试分流改走 TS SDK | G1–G4 |

---

## 12. 参考 & 链接

- PRD §11 火山对照  
- backend-layering Skill  
- mysql-schema-applier（utf8mb3 / 软删 / ms）

---

## 变更记录

| 日期 | 版本 | 修改人 | 变更说明 |
|------|------|--------|----------|
| 2026-10-18 | v0.1 | 待定 | 初始技术方案 |
| 2026-10-18 | v0.2 | 待定 | F11：Go/TS 实验 SDK 落点与 API 约定 |
