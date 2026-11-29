# RD020 简易推荐系统 - 技术设计文档（Tech Design）

> 文档类型：**技术设计文档 (Tech Design)**  
> 前置阅读：[requirement.md](./requirement.md)。范围不超过 PRD §2.3。  
> 关键词：**JSON 文件 · 四路召回 · 过滤 · 融合打分 · 重排**  
> 状态标签：`草稿`

规则以 PRD §5 为准。本文件只说明落点和接口。

---

## 1. 技术卡片（TL;DR）

| 字段 | 内容 |
|------|------|
| 对应 RD | RD020 |
| 设计文档名称 | 简易推荐系统 技术设计 |
| 技术负责人 | 待定 |
| 创建日期 | 2026-10-18 |
| 版本号 | v0.2 |
| 当前状态 | `草稿` |
| **涉及端** | 后端 Go，前端 React |
| **涉及存储** | `data/recommend/store.json`。不建 MySQL 表，不改其他业务数据 |
| **新增外部依赖** | 无 |
| **预估工期** | 已按本文件落地一版可运行闭环 |
| 相关 PR / MR 链接 | 开发完再补 |

演示数据、行为、权重、置顶、黑名单都在同一个 JSON 文件里。推荐计算是纯函数，方便单测，不依赖在线模型。

---

## 2. 需求映射（WHAT → HOW 对照表）

| PRD F 编号 | 功能名称 | 对应技术方案章节 | 前后端落点（精确到文件） |
|-----------|---------|----------------|--------------------------|
| F01 | 物品库 | §4 物品接口；§5 文档中的 items | `repo/recommend/store.go`；`service/recommend/service.go` SaveItem/SetStatus；`pages/Recommend/Recommend.tsx` 物品页 |
| F02 | 演示用户 | §4 `/recommend/users`、`/recommend/reset` | `service/recommend/seed.go`；前端本地 `recommend_user` |
| F03 | 行为日志 | §4 `/recommend/event`、`/recommend/activity` | `service/recommend/service.go` Record；前端曝光与不感兴趣 |
| F04 | 兴趣画像 | §7.2 `buildProfile` | `service/recommend/engine.go`；前端画像页 |
| F05 | 多路召回 | §7.1 | `engine.go` hotScores / topLatest / contentScores / cfScores |
| F06 | 过滤 | §7.1 过滤顺序 | `engine.go` Recommend 循环 |
| F07 | 融合排序 | §7.1 权重与主路 | `engine.go` mainChannel；默认权重在 seed |
| F08 | 重排 | §7.1 打散、探索、置顶 | `engine.go` diversify / applyExplore / applyPins |
| F09 | 首页猜你喜欢 | §4 `/recommend/feed` scene=home | `handler/recommend/handler.go` Feed；前端首页 |
| F10 | 详情相似推荐 | §4 scene=similar | `engine.go` similarMain；前端 `/recommend/item/:id` |
| F11 | 推荐理由 | §7.1 reasonText | `engine.go`；卡片上的 reason |
| F12 | 冷启动 | §7.1 无画像时空路；探索资格 | `engine.go` profileSeeds、exploreEligible |
| F13 | 演示数据 | §5 seed | `service/recommend/seed.go` |
| F14 | 类目频道 | §4 scene=category | 前端 `/recommend/c/:类目` |
| F15 | 运营干预 | §4 权重、置顶、黑名单 | `service.go` SetWeights/SetPin/SetBlack；前端运营页 |
| F16 | 效果看板 | §4 `/recommend/metrics` | `service.go` Metrics；前端看板 |
| F17 | 单条解释 | §4 feed 返回 scores | 卡片 scores；详情页解释行 |
| F18 | 离线回放 | §4 `/recommend/replay` | `service.go` Replay；只读，不改事件 |

---

## 3. 整体架构

### 3.1 系统分层图

```
前端 pages/Recommend
  → POST/GET /snow/recommend/*
handler/recommend     只做参数和响应
service/recommend     种子、校验、调用引擎
engine.go             纯函数：画像、召回、过滤、打分、重排
repo/recommend        读写 data/recommend/store.json
```

### 3.2 技术选型说明

| 选型点 | 选择 | 理由 |
|--------|------|------|
| 存储 | JSON 文件 | 演示闭环与手账、GlstrWorld 隔离；单测不用 MySQL |
| 排序 | 规则打分 | PRD 排除深度模型和向量检索 |
| 主路 | 分数 × 权重 最大的一路 | 把某路权重调成 0 后，理由不再落在那一路 |

---

## 4. 接口设计（HTTP API）

统一响应带 `error_code`、`error_msg`、`request_id`。成功时 `error_code = 0`。

| 方法 | 路径 | 作用 |
|------|------|------|
| GET | `/snow/recommend/users` | 可切换用户：小满、小禾、新朋友 |
| POST | `/snow/recommend/reset` | body `user_id`，清空该用户行为 |
| GET | `/snow/recommend/items` | 物品列表 |
| POST | `/snow/recommend/item/save` | 新建或修改。标题 1～40 字，类目 1～12 字，标签 1～5 个 |
| POST | `/snow/recommend/item/status` | `id` + `online`。重新上架会更新上架时间 |
| POST | `/snow/recommend/feed` | `user_id`、`scene`（home/category/similar）、`category`、`anchor_id`、`exclude`。首页和频道 10 条，相似 6 条 |
| POST | `/snow/recommend/event` | `type`：expose/click/like/dislike/cancel_like |
| GET | `/snow/recommend/profile?user_id=` | 正向类目、标签和负向 |
| GET | `/snow/recommend/activity?user_id=` | 最近 50 条行为 |
| GET/POST | `/snow/recommend/weights` | 四路权重，每个 0～1 |
| GET/POST | `/snow/recommend/pin` | 置顶位置 1～10。`clear=true` 取消 |
| GET/POST | `/snow/recommend/blacklist` | `on=true` 拉黑 |
| GET | `/snow/recommend/metrics?day=` | 当天曝光、点击、点击率、覆盖率、分路曝光。无曝光时 `ctr` 为 null |
| GET | `/snow/recommend/replay?user_id=` | 留出最后一次点击或喜欢。新朋友没有行为时返回「没有可留出的点击或喜欢」 |

feed 的 `cards` 是展示顺序，`trace` 是打散前按最终分从高到低的候选。

---

## 5. 数据模型设计

文件：`data/recommend/store.json`。

| 字段 | 含义 |
|------|------|
| users | 三个可见用户 + 两个隐藏辅助用户（只为凑协同） |
| items | id、title、category、tags、online、listed_at（毫秒） |
| events | 行为。类型、场景、位置、主路 channel、时间 |
| weights | hot/latest/content/cf |
| pins | item_id + position |
| blacklist | 物品 id 列表 |
| seeded | 已写入种子后为 true，再次初始化不插重复标题 |

不新增 MySQL 表。

---

## 6. 前后端模块落点（精确到文件）

### 6.1 后端

| 文件 | 职责 |
|------|------|
| `back_end/repo/recommend/store.go` | 加锁读写 JSON |
| `back_end/service/recommend/engine.go` | 推荐纯函数 |
| `back_end/service/recommend/seed.go` | 30+ 物品、四类、两个新品、小满/小禾行为、协同样本 |
| `back_end/service/recommend/service.go` | 用例与校验 |
| `back_end/service/recommend/service_test.go` | 对照 PRD 验收的规则测试 |
| `back_end/application/httpserver/controller/handler/recommend/handler.go` | HTTP |
| `back_end/application/httpserver/router.go` | 挂在 OptionalLogin 组，路径前缀 `/snow/recommend` |

### 6.2 前端

| 文件 | 职责 |
|------|------|
| `front_end/snow_world/src/pages/Recommend/Recommend.tsx` | 首页、类目、详情、画像、行为、物品、运营、看板、回放 |
| `front_end/snow_world/src/pages/Recommend/api.ts` | 调 `/snow/recommend` |
| `front_end/snow_world/src/pages/Recommend/Recommend.css` | 单列布局 |
| `front_end/snow_world/src/App.tsx` | 路由 `/recommend/*` |
| `front_end/snow_world/src/components/Navbar.tsx` | 入口「推荐」 |

---

## 7. 关键技术细节与风险

### 7.1 计算顺序

与 PRD §5.1 相同：画像 → 四路召回（每路最多 50）→ 过滤 → 融合分保留两位小数 → 打散前写入 trace → 类目打散 → 最多 2 个探索位放到第 3、第 7 位 → 置顶 → 截断。

详情相似不算热门和最新。主路只在内容相似和看了又看之间选。

探索资格：上架不超过 7 天，且全站曝光少于 20。

疲劳：未点击且未喜欢的曝光达到 3 次后，首页和频道不再出现。

### 7.2 风险

| 风险 | 应对 |
|------|------|
| 打散后顺序不等于分数顺序 | 前端提供「推荐明细」，展示打散前的 trace |
| 协同样本不足 | 种子里两个隐藏用户共同喜欢「科幻协同样本」 |
| 文件并发写 | Store 互斥锁，先写临时文件再改名 |
| 和现有首页混淆 | 单独路由，不改 GlstrWorld 与手账数据 |

---

## 8. 测试方案（技术视角）

`go test ./service/recommend/` 覆盖：两人首页不同、新朋友没有内容路和协同路、探索位、下架、不感兴趣、曝光疲劳、权重只留热门、相似不含自己、类目频道、置顶后拉黑、点击率、空日期 ctr 为 null、回放不改行为、新朋友不能回放、种子重复初始化不产生重复标题。

---

## 9. 部署 & 发布方案

随现有 snow HTTP 服务启动，不单独进程。前端走现有 snow_world。第一次访问推荐接口时写入 `data/recommend/store.json`。

---

## 10. 监控 & 报警（运维视角）

效果数字来自 `/snow/recommend/metrics`，不接第三方统计。下架和黑名单物品出现在 cards 里视为失败，由测试和手测检查。

---

## 11. 任务拆解 & 工期估算

| 任务 | 对应进度 | 交付物 | 状态 |
|------|----------|--------|------|
| D1～D2 | D1 D2 | 需求文档与目录 | 已完成 |
| D3 | D3 | 本技术设计 | 已完成 |
| A1～R1 | progress 同名条目 | 引擎、接口、页面与 `service_test.go` | 已完成 |

---

## 12. 参考 & 链接

### 12.1 本项目内链

| 文档 | 说明 |
|------|------|
| [requirement.md](./requirement.md) | 产品规则 |
| [progress.md](./progress.md) | 进度 |

### 12.2 外部链接

无。

---

## 变更记录

| 日期 | 版本 | 修改人 | 变更说明 |
|------|------|--------|----------|
| 2026-10-18 | v0.1 | 待定 | 只做 F 映射，方案待评审 |
| 2026-10-18 | v0.2 | 待定 | 补齐存储、接口、落点和计算顺序，并按此实现 |
