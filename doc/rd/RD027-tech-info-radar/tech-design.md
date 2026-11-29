# RD027 技术信息雷达 - 技术设计

| 字段 | 内容 |
|------|------|
| 对应 RD | RD027 |
| 技术负责人 | 待定 |
| 创建日期 | 2026-11-15 |
| 状态 | 草稿 |
| 一句话 | 作品墙技术信息：渠道最小集抓取 + JSON 存储 + Cursor Agent 五维摘要 + 科技感前端 |

## 2. 需求映射

| PRD F | 功能名称 | 方案 | 落点 |
|-------|----------|------|------|
| F01 | 作品墙入口 | 卡片 → `/tech-info` | `Profile.tsx`、`App.tsx` |
| F02 | 四块切换 | category query | `TechInfo.tsx` |
| F03 | 列表五维 | `GET /snow/tech_info/list` | handler/service |
| F04 | 立即获取 | `POST /snow/tech_info/run`，每类 ≤5 新 key | service + rpc |
| F05 | 定期 | `PUT /snow/tech_info/schedule` + StartScheduler | service |
| F06 | Agent 摘要 | `GET pending` + `PATCH .../summary` | handler + Skill |
| F07 | 持久化 | `data/tech_info/state.json` | repo FileStore |
| F08 | UI | 深色科技风 + SVG/CSS 图标 | `TechInfo.css` |

## 3. 架构

```
Profile → /tech-info
  → handler/techinfo → service/techinfo → repo/techinfo → state.json
                           └→ infra/rpc/techinfo（Atom/HTML 最近条目）
                               └ channels.json
Cursor Agent Skill → GET pending_summary → 读原文 → PATCH summary
```

选型：与 RD019 相同，进程内 JSON + 分钟 ticker；摘要不进 Go LLM。

## 4. 接口

| 方法 | 路径 | 作用 |
|------|------|------|
| GET | `/snow/tech_info/list?category=` | 列表、schedule、run |
| POST | `/snow/tech_info/run` | body `{category}`；空 category 则四块各跑 |
| PUT | `/snow/tech_info/schedule` | `{category, mode}` mode=off\|24h\|7d |
| GET | `/snow/tech_info/pending_summary` | 待摘要条目 |
| PATCH | `/snow/tech_info/item/:id/summary` | application/principle/metrics/limits |

条目字段：`id,title,category,side,source_name,source_url,source_key,fetched_at,application,principle,metrics,limits,summary_status`。

## 5. 数据

`channels.json`：渠道目录（category、side、name、url、fetch_kind=atom|seed）。

`state.json`：`next_id`、`records[]`、`schedules`、`runs`。

每类 schedule 默认 `mode=off`；UI 可改 7d。

抓取：按类取少量渠道，凑满 5 条**本轮新增**即停；已存在 `source_key` 跳过。

## 6. 任务拆解（§11）

| 任务 | 交付物 |
|------|--------|
| T1 | RD 四件套 |
| T2 | repo + channels + rpc + service + handler + router/scheduler |
| T3 | tech-info-summarize Skill + 索引 |
| T4 | 前端页 + API + 作品墙入口 |
| T5 | 自测与 progress/test-cases 勾选 |

## 7. 参考

- 飞书调研文档 wiki token `QLhjwL78Oi04fGk25MqcAxjFnCb`
- RD019 datacollect 调度形态

## 8. 变更记录

| 日期 | 版本 | 说明 |
|------|------|------|
| 2026-11-15 | v0.1 | 初始 |
